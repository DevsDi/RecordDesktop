package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"RecordDesktop/internal/capture"
	"RecordDesktop/internal/constants"
	"RecordDesktop/internal/ffmpeg"
	"RecordDesktop/internal/recording"
	"RecordDesktop/internal/settings"
)

// RecordingService 录制控制服务
// 封装录制配置构建、录制控制、健康检查等逻辑
type RecordingService struct {
	eventSvc        *recording.RecordingEventService
	settingsManager *settings.Manager
	encoderSvc      *EncoderService

	// Core Audio API 相关字段（独立捕获系统音频，与 FFmpeg 视频录制并行）
	coreAudioMu      sync.Mutex   // Core Audio 字段锁
	coreAudioStopFn  func()       // Core Audio 停止函数（停止捕获并关闭资源）
	coreAudioWavPath string       // Core Audio WAV 临时文件路径
	useCoreAudio     bool         // 当前录制是否使用 Core Audio 模式
}

// NewRecordingService 创建录制服务实例
func NewRecordingService(
	eventSvc *recording.RecordingEventService,
	sm *settings.Manager,
	encSvc *EncoderService,
) *RecordingService {
	return &RecordingService{
		eventSvc:        eventSvc,
		settingsManager: sm,
		encoderSvc:      encSvc,
	}
}

// AutoVideoConfig 自动检测的录制配置
// 根据硬件能力和屏幕分辨率自动生成最高质量录制参数
type AutoVideoConfig struct {
	Width        int    `json:"width"`        // 屏幕宽度
	Height       int    `json:"height"`       // 屏幕高度
	FPS          int    `json:"fps"`          // 帧率（60fps硬件编码，配合增大捕获缓冲保证音画同步）
	Encoder      string `json:"encoder"`      // 编码器名称
	Bitrate      string `json:"bitrate"`      // 视频码率
	AudioBitrate string `json:"audioBitrate"` // 音频码率
}

// GetAutoRecordingConfig 自动检测硬件配置
// 根据屏幕分辨率和GPU能力自动选择最高质量录制参数
// 返回的配置可直接用于 StartRecording，覆盖用户设置
func (s *RecordingService) GetAutoRecordingConfig() (*AutoVideoConfig, error) {
	// 1. 获取屏幕分辨率（获取失败时使用默认值 1920x1080）
	screenW, screenH := constants.DefaultWidth, constants.DefaultHeight
	screenInfo, screenErr := capture.GetScreenInfo()
	if screenErr != nil {
		log.Printf("[自动配置] 获取屏幕信息失败: %v，使用默认分辨率 %dx%d", screenErr, screenW, screenH)
	} else if screenInfo != nil && screenInfo.Width > 0 && screenInfo.Height > 0 {
		screenW = screenInfo.Width
		screenH = screenInfo.Height
	}

	// 2. 获取推荐编码器（优先硬件：NVENC/QSV/AMF，否则软件 libx264）
	encoderName := constants.DefaultVideoEncoder
	recommended, encoderErr := s.encoderSvc.GetRecommendedEncoder()
	if encoderErr != nil {
		log.Printf("[自动配置] 获取推荐编码器失败: %v，使用默认编码器 %s", encoderErr, encoderName)
	} else if recommended != nil && recommended.Name != "" {
		encoderName = recommended.Name
	}

	// 3. 帧率设为 60fps
	// 原因：60fps 硬件编码性能充足，配合增大的实时捕获缓冲（rtbufsize 200M）
	// 与探测缓冲（probesize 32M），保证帧率稳定、音画同步。
	// 若硬件编码跟不上导致掉帧，可回退到 30fps。
	fps := 60

	// 4. 根据分辨率决定视频码率（最高质量）：
	//    4K(>=2160p) 30Mbps，2K(>=1440p) 20Mbps，1080p 15Mbps，以下 8Mbps
	bitrate := "8000k"
	switch {
	case screenH >= 2160:
		bitrate = "30000k"
	case screenH >= 1440:
		bitrate = "20000k"
	case screenH >= 1080:
		bitrate = "15000k"
	}

	// 5. 音频使用最高质量 320kbps
	audioBitrate := "320k"

	log.Printf("[自动配置] 自动检测完成: %dx%d, %dfps, 编码器=%s, 视频码率=%s, 音频码率=%s",
		screenW, screenH, fps, encoderName, bitrate, audioBitrate)

	return &AutoVideoConfig{
		Width:        screenW,
		Height:       screenH,
		FPS:          fps,
		Encoder:      encoderName,
		Bitrate:      bitrate,
		AudioBitrate: audioBitrate,
	}, nil
}

// SetContext 设置Wails上下文（用于事件推送）
func (s *RecordingService) SetContext(ctx context.Context) {
	s.eventSvc.SetContext(ctx)
}

// StartRecording 开始录制
// P4修复：从SettingsManager读取用户设置（分辨率、码率、编码器等），不再硬编码
// P8修复：接收设备参数，将用户选择的设备传递给RecordingConfig
func (s *RecordingService) StartRecording(req RecordingRequest) error {
	// 验证格式
	format := req.Format
	if format == "" {
		outputSettings := s.settingsManager.GetOutputSettings()
		if outputSettings.Format != "" {
			format = outputSettings.Format
		} else {
			format = constants.DefaultFormat
		}
	}
	if !ffmpeg.IsSupportedFormat(format) {
		return fmt.Errorf("不支持的格式: %s", format)
	}

	// 读取用户配置的输出目录
	outputSettings := s.settingsManager.GetOutputSettings()
	if outputSettings.OutputDir != "" {
		s.eventSvc.SetOutputDir(outputSettings.OutputDir)
		log.Printf("[录制] 使用用户配置的输出目录: %s", outputSettings.OutputDir)
	}

	// BUG-02修复：设置文件名模板
	if outputSettings.FileNameTemplate != "" {
		s.eventSvc.SetFileNameTemplate(outputSettings.FileNameTemplate)
		log.Printf("[录制] 使用文件名模板: %s", outputSettings.FileNameTemplate)
	}

	// F-04: 设置自动分割参数
	if outputSettings.SplitByTime > 0 || outputSettings.SplitBySize > 0 {
		s.eventSvc.SetSplitSettings(outputSettings.SplitByTime, outputSettings.SplitBySize)
		log.Printf("[录制] 自动分割: 按时间=%d分钟, 按大小=%dMB", outputSettings.SplitByTime, outputSettings.SplitBySize)
	}

	// P4修复：从SettingsManager读取视频/音频/录制设置
	videoSettings := s.settingsManager.GetVideoSettings()
	audioSettings := s.settingsManager.GetAudioSettings()
	recordingSettings := s.settingsManager.GetRecordingSettings()

	// 帧率：优先使用请求参数，其次使用设置中的值
	fps := req.FPS
	if fps <= 0 {
		fps = recordingSettings.FrameRate
	}
	if fps <= 0 {
		fps = constants.DefaultFPS
	}

	// P13修复：从设置中读取编码器
	videoEncoder := videoSettings.Encoder
	if videoEncoder == "" {
		videoEncoder = constants.DefaultVideoEncoder
	}

	// 尝试解析编码器并处理GPU降级（P16）
	resolvedEncoder, err := s.encoderSvc.ResolveEncoderWithFallback(videoEncoder)
	if err != nil {
		log.Printf("[录制] 编码器解析失败: %v，使用默认编码器%s", err, constants.DefaultVideoEncoder)
		resolvedEncoder = constants.DefaultVideoEncoder
	}

	// 捕获模式
	captureMode := req.CaptureMode
	if captureMode == "" {
		captureMode = recordingSettings.Mode
	}
	if captureMode == "" {
		captureMode = "fullscreen"
	}

	// 分辨率
	screenWidth := videoSettings.Width
	if screenWidth <= 0 {
		screenWidth = constants.DefaultWidth
	}
	screenHeight := videoSettings.Height
	if screenHeight <= 0 {
		screenHeight = constants.DefaultHeight
	}

	// 视频码率
	videoBitrate := videoSettings.Bitrate
	if videoBitrate == "" {
		videoBitrate = constants.DefaultBitrate
	}

	// 自动检测最高质量配置（覆盖用户设置）
	// 需求：移除用户音视频设置，自动检测硬件，按最高质量录制
	// 自动配置优先级：自动检测 > 用户设置
	autoConfig, autoConfigErr := s.GetAutoRecordingConfig()

	// 虚拟机环境检测（独立于自动配置，始终执行）
	isVM := s.encoderSvc.IsVirtualMachine()

	if autoConfigErr != nil {
		log.Printf("[录制] 自动配置检测失败: %v，使用用户设置", autoConfigErr)
	} else if autoConfig != nil {
		// 虚拟机环境：强制使用软件编码器libx264，避免硬件编码器在虚拟机中不可用
		if isVM {
			log.Printf("[录制] 检测到虚拟机环境，强制使用软件编码器 libx264")
			autoConfig.Encoder = "libx264"
		}
		// 覆盖分辨率
		if autoConfig.Width > 0 {
			screenWidth = autoConfig.Width
		}
		if autoConfig.Height > 0 {
			screenHeight = autoConfig.Height
		}
		// 覆盖帧率（60fps硬件编码，保证音画同步）
		if autoConfig.FPS > 0 {
			fps = autoConfig.FPS
		}
		// 覆盖编码器（带验证降级）
		if autoConfig.Encoder != "" {
			fallbackEncoder, fbErr := s.encoderSvc.ResolveEncoderWithFallback(autoConfig.Encoder)
			if fbErr == nil {
				resolvedEncoder = fallbackEncoder
			}
		}
		// 覆盖视频码率
		if autoConfig.Bitrate != "" {
			videoBitrate = autoConfig.Bitrate
		}
		log.Printf("[录制] 使用自动检测配置: %dx%d, %dfps, 编码器=%s, 视频码率=%s, 音频码率=%s",
			screenWidth, screenHeight, fps, resolvedEncoder, videoBitrate, autoConfig.AudioBitrate)
	}

	// 编码预设
	preset := videoSettings.Preset
	if preset == "" {
		preset = "veryfast"
	}

	// 卡顿修复：高分辨率 + 软件编码时，自动将过慢的预设调整为 faster，防止编码速度不足导致掉帧
	preset = adjustPresetForHighResolution(preset, resolvedEncoder, screenWidth, screenHeight)

	// CRF值
	crf := videoSettings.CRF
	if crf <= 0 {
		crf = 23
	}

	// 音频码率
	audioBitrate := audioSettings.Bitrate
	if audioBitrate == "" {
		audioBitrate = constants.DefaultAudioBitrate
	}

	// 音频码率：自动配置覆盖为最高质量（320k）
	if autoConfig != nil && autoConfig.AudioBitrate != "" {
		audioBitrate = autoConfig.AudioBitrate
	}

	// 音频编码器
	audioEncoder := audioSettings.Encoder
	if audioEncoder == "" {
		audioEncoder = constants.DefaultAudioEncoder
	}

	// 是否录制音频
	recordAudio := recordingSettings.CaptureSystemAudio || recordingSettings.CaptureMicrophone

	// P8修复：构建RecordingConfig，包含用户选择的设备参数
	config := &ffmpeg.RecordingConfig{
		ScreenWidth:       screenWidth,
		ScreenHeight:      screenHeight,
		FPS:               fps,
		Format:            ffmpeg.OutputFormat(format),
		VideoBitrate:      videoBitrate,
		AudioBitrate:      audioBitrate,
		Preset:            preset,
		CRF:               crf,
		RecordAudio:       recordAudio,
		VideoEncoder:      resolvedEncoder,
		AudioEncoder:      audioEncoder,
		CaptureMode:       captureMode,
		ScreenDevice:      req.ScreenDevice,
		AudioInputDevice:  req.AudioInput,
		AudioOutputDevice: req.AudioOutput,
		WindowTitle:       req.WindowTitle,
		AudioSampleRate:   audioSettings.SampleRate,
		AudioChannels:     audioSettings.Channels,
		IsVirtualMachine:  isVM,
	}

	// Core Audio API 检测：当系统音频设备为 "core_audio" 时，使用 Core Audio API 独立捕获系统音频
	// FFmpeg 不录制音频（添加 -an 参数），避免 FFmpeg 尝试 WASAPI 导致错误
	if audioSettings.SystemAudioDevice == "core_audio" {
		config.UseCoreAudio = true
		log.Printf("[录制] 检测到 Core Audio API 模式，FFmpeg 将仅录制视频")
	}

	// 如果 Core Audio 模式且需要录制系统音频，启动独立的 Core Audio 捕获
	if config.UseCoreAudio && recordingSettings.CaptureSystemAudio {
		// 生成 Core Audio WAV 临时文件路径（与视频文件同目录，带 .coreaudio.wav 后缀）
		coreAudioWavPath := config.OutputPath + ".coreaudio.wav"

		// 构建 Core Audio 捕获配置
		coreAudioConfig := capture.AudioCaptureConfig{
			Type:         capture.AudioTypeSystem,
			OutputPath:   coreAudioWavPath,
			OutputFormat: "wav",
			SampleRate:   config.AudioSampleRate,
			Channels:     config.AudioChannels,
		}

		// 启动 Core Audio 捕获（写入 WAV 文件）
		audioCapture := capture.NewAudioCapture()
		stopFn, err := audioCapture.WriteCoreAudioToWAV(coreAudioConfig)
		if err != nil {
			// Core Audio 启动失败，记录警告但不阻止视频录制
			log.Printf("[录制] Core Audio 启动失败: %v，视频将无音频录制", err)
		} else {
			// Core Audio 启动成功，保存停止函数和文件路径
			s.coreAudioMu.Lock()
			s.coreAudioStopFn = stopFn
			s.coreAudioWavPath = coreAudioWavPath
			s.useCoreAudio = true
			s.coreAudioMu.Unlock()
			log.Printf("[录制] Core Audio 系统音频捕获已启动: %s", coreAudioWavPath)
		}
	}

	log.Printf("[录制] 开始录制: %dx%d, %dfps, 编码器=%s, 格式=%s, 模式=%s",
		config.ScreenWidth, config.ScreenHeight, config.FPS,
		config.VideoEncoder, config.Format, config.CaptureMode)

	return s.eventSvc.StartRecording(config)
}

// PauseRecording 暂停录制
func (s *RecordingService) PauseRecording() error {
	return s.eventSvc.PauseRecording()
}

// ResumeRecording 恢复录制
func (s *RecordingService) ResumeRecording() error {
	return s.eventSvc.ResumeRecording()
}

// StopRecording 停止录制
func (s *RecordingService) StopRecording() (*recording.OutputFileInfo, error) {
	// 先停止 FFmpeg 录制
	fileInfo, err := s.eventSvc.StopRecording()
	if err != nil {
		return nil, err
	}

	// 停止 Core Audio 捕获并合并音视频
	s.coreAudioMu.Lock()
	useCoreAudio := s.useCoreAudio
	coreAudioStopFn := s.coreAudioStopFn
	coreAudioWavPath := s.coreAudioWavPath
	// 重置 Core Audio 状态
	s.useCoreAudio = false
	s.coreAudioStopFn = nil
	s.coreAudioWavPath = ""
	s.coreAudioMu.Unlock()

	if useCoreAudio && coreAudioStopFn != nil {
		// 停止 Core Audio 捕获
		coreAudioStopFn()
		log.Printf("[录制] Core Audio 捕获已停止")

		// 检查 WAV 文件是否存在且有数据
		wavInfo, wavErr := os.Stat(coreAudioWavPath)
		if wavErr != nil || wavInfo.Size() == 0 {
			log.Printf("[录制] Core Audio WAV 文件无效或为空，跳过音视频合并")
			// 清理可能存在的空文件
			os.Remove(coreAudioWavPath)
		} else {
			// 合并音视频：将 Core Audio WAV 合并到 FFmpeg 视频中
			videoPath := fileInfo.FilePath
			if mergeErr := s.mergeAudioVideo(videoPath, coreAudioWavPath); mergeErr != nil {
				log.Printf("[录制] 合并音视频失败: %v，视频文件无音频", mergeErr)
			} else {
				log.Printf("[录制] 音视频合并成功")
				// 重新获取文件信息（合并后文件大小变化）
				if newInfo, statErr := os.Stat(videoPath); statErr == nil {
					fileInfo.FileSize = newInfo.Size()
				}
			}
			// 清理临时 WAV 文件
			os.Remove(coreAudioWavPath)
		}
	}

	return fileInfo, nil
}

// GetState 获取录制状态
func (s *RecordingService) GetState() recording.RecordingState {
	return s.eventSvc.GetState()
}

// GetRecordingInfo 获取录制信息
func (s *RecordingService) GetRecordingInfo() recording.RecordingInfo {
	return s.eventSvc.GetRecordingInfo()
}

// ListRecordings 列出录制文件
func (s *RecordingService) ListRecordings() ([]*recording.OutputFileInfo, error) {
	return s.eventSvc.ListRecordings()
}

// DeleteRecording 删除录制文件
func (s *RecordingService) DeleteRecording(filePath string) error {
	return s.eventSvc.DeleteRecording(filePath)
}

// CheckHealth 健康检查API
// 检查FFmpeg是否可用、磁盘空间、录制状态
func (s *RecordingService) CheckHealth() (*HealthCheckResponse, error) {
	response := &HealthCheckResponse{
		Status: "healthy",
	}

	// 1. 检查FFmpeg是否可用
	ffmpegInfo, err := ffmpeg.CheckFFmpeg()
	if err != nil {
		response.FFmpegOK = false
		response.Status = "degraded"
		response.Error = fmt.Sprintf("FFmpeg不可用: %v", err)
		log.Printf("[健康检查] FFmpeg检查失败: %v", err)
	} else {
		response.FFmpegOK = ffmpegInfo != nil
		if !response.FFmpegOK {
			response.Status = "degraded"
			if response.Error == "" {
				response.Error = "FFmpeg未检测到"
			}
		}
	}

	// 2. 检查磁盘空间
	outputDir := s.GetCurrentOutputDir()
	if outputDir != "" {
		diskSpace, err := recording.GetDiskFreeSpace(outputDir)
		if err != nil {
			log.Printf("[健康检查] 获取磁盘空间失败: %v", err)
		} else {
			response.DiskSpaceMB = diskSpace / 1024 / 1024
			if response.DiskSpaceMB < 1024 {
				response.Status = "degraded"
				if response.Error == "" {
					response.Error = fmt.Sprintf("磁盘空间不足: 剩余%dMB", response.DiskSpaceMB)
				}
			}
		}
	}

	// 3. 检查录制状态
	recordingState := s.eventSvc.GetState()
	response.RecordingState = string(recordingState)

	// 如果FFmpeg不可用且正在录制，标记为unhealthy
	if !response.FFmpegOK && (recordingState == recording.StateRecording || recordingState == recording.StatePaused) {
		response.Status = "unhealthy"
		response.Error = "FFmpeg不可用但正在录制，状态异常"
	}

	log.Printf("[健康检查] 状态: %s, FFmpeg: %v, 磁盘: %dMB, 录制: %s",
		response.Status, response.FFmpegOK, response.DiskSpaceMB, response.RecordingState)

	return response, nil
}

// GetCurrentOutputDir 获取当前输出目录
// E-02修复：为错误添加日志记录，不再静默忽略
func (s *RecordingService) GetCurrentOutputDir() string {
	settingsData, err := s.settingsManager.GetSettings()
	if err != nil {
		log.Printf("[应用] 获取设置失败: %v，使用默认输出目录", err)
	} else if settingsData.Output.OutputDir != "" {
		return settingsData.Output.OutputDir
	}

	// 默认返回 exe 当前目录下的 recordings 文件夹
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		return filepath.Join(exeDir, "recordings")
	}
	// 兜底：当前工作目录
	return filepath.Join(".", "recordings")
}

// adjustPresetForHighResolution 高分辨率软件编码时调整过慢的编码预设
// 背景：软件编码器（libx264 等）在高分辨率（>= 2560x1440）下使用过慢的预设（medium 及更慢）
// 会导致编码速度不足，实际编码帧率低于设定帧率（如 30fps 实际只有 ~20fps，speed 0.8x），
// 出现掉帧卡顿。本函数将慢于 faster 的预设自动调整为 faster。
// 注意：CRF 控制画质，preset 只影响编码速度与压缩效率，调整后画质目标不变，仅文件稍大。
// 参数:
//   - preset: 用户配置的编码预设（如 "slow"）
//   - encoder: 解析后的视频编码器名称（如 "libx264"、"h264_nvenc"）
//   - width/height: 录制分辨率
//
// 返回: 调整后的预设值
func adjustPresetForHighResolution(preset, encoder string, width, height int) string {
	// 硬件编码器性能充足，无需调整（预设语义也与软件编码不同）
	if ffmpeg.IsHardwareEncoder(encoder) {
		return preset
	}

	// 仅对高分辨率（>= 2560x1440，即 1440p 及以上）生效
	if width < 2560 || height < 1440 {
		return preset
	}

	// 慢于 faster 的预设档位（由快到慢）：
	// ultrafast < superfast < veryfast < faster < fast < medium < slow < slower < veryslow
	tooSlowPresets := map[string]bool{
		"fast":     true,
		"medium":   true,
		"slow":     true,
		"slower":   true,
		"veryslow": true,
	}
	if tooSlowPresets[strings.ToLower(preset)] {
		log.Printf("[录制] 高分辨率(%dx%d) + 软件编码器%s 预设 %s 过慢，自动调整为 faster 防止掉帧卡顿",
			width, height, encoder, preset)
		return "faster"
	}
	return preset
}

// mergeAudioVideo 合并 FFmpeg 视频和 Core Audio WAV 音频
// 使用 FFmpeg 将视频流复制、音频从 WAV 编码为 AAC，输出到临时文件后替换原文件
// videoPath: FFmpeg 录制的视频文件路径（无音频或音频为空）
// audioPath: Core Audio 捕获的 WAV 音频文件路径
func (s *RecordingService) mergeAudioVideo(videoPath, audioPath string) error {
	// 读取音频编码设置
	audioSettings := s.settingsManager.GetAudioSettings()
	audioBitrate := audioSettings.Bitrate
	if audioBitrate == "" {
		audioBitrate = constants.DefaultAudioBitrate
	}

	// 生成临时输出文件路径
	// 例如: video.mp4 -> video.mp4.merge.mp4
	tempOutputPath := videoPath + ".merge" + filepath.Ext(videoPath)

	// 构建 FFmpeg 合并命令
	// -y: 覆盖输出文件
	// -i video: 视频输入（复制视频流，不重新编码）
	// -i audio: WAV 音频输入
	// -c:v copy: 复制视频流
	// -af "volume=4.0": 音频增益滤镜，将音量提高4倍（约12dB），补偿 Core Audio 捕获音量偏低的问题
	// -c:a aac: 将 WAV 编码为 AAC
	// -b:a: 音频码率
	// -movflags +faststart: MP4 快速播放优化
	args := []string{
		"-y",
		"-i", videoPath,
		"-i", audioPath,
		"-c:v", "copy",
		"-af", "volume=4.0",
		"-c:a", "aac",
		"-b:a", audioBitrate,
		"-movflags", "+faststart",
		tempOutputPath,
	}

	log.Printf("[录制] 合并音视频: ffmpeg %s", strings.Join(args, " "))

	// 执行 FFmpeg 合并命令
	cmd := exec.Command(ffmpeg.GetFFmpegPath(), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.CombinedOutput()
	if err != nil {
		// 合并失败，清理临时文件
		os.Remove(tempOutputPath)
		return fmt.Errorf("FFmpeg 合并失败: %w, 输出: %s", err, string(output))
	}

	// 合并成功，替换原视频文件
	// 先删除原文件
	if err := os.Remove(videoPath); err != nil {
		// 删除原文件失败，清理临时文件
		os.Remove(tempOutputPath)
		return fmt.Errorf("删除原视频文件失败: %w", err)
	}

	// 重命名临时文件为原文件名
	if err := os.Rename(tempOutputPath, videoPath); err != nil {
		return fmt.Errorf("重命名合并文件失败: %w", err)
	}

	return nil
}
