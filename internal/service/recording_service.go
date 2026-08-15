package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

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

	// 编码预设
	preset := videoSettings.Preset
	if preset == "" {
		preset = "veryfast"
	}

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
	return s.eventSvc.StopRecording()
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

	// 默认返回用户视频目录
	videoDir, err := os.UserHomeDir()
	if err != nil {
		log.Printf("[应用] 获取用户主目录失败: %v", err)
		return ""
	}
	return filepath.Join(videoDir, "Videos", "RecordDesktop")
}
