package capture

import (
	"context"
	"fmt"
	"io"
	"log"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"RecordDesktop/internal/ffmpeg"
)

// AudioCaptureType 音频捕获类型
type AudioCaptureType string

const (
	// AudioTypeSystem 系统音频（loopback）
	AudioTypeSystem AudioCaptureType = "system"
	// AudioTypeMicrophone 麦克风输入
	AudioTypeMicrophone AudioCaptureType = "microphone"
	// AudioTypeMixed 混合音频（系统+麦克风）
	AudioTypeMixed AudioCaptureType = "mixed"
)

// AudioDevice 音频设备信息
type AudioDevice struct {
	Name          string `json:"name"`           // 设备名称
	AlternateName string `json:"alternate_name"`  // 备用名称（FFmpeg内部使用）
	DeviceType    string `json:"device_type"`      // 设备类型：audio_input / audio_output
	IsLoopback    bool   `json:"is_loopback"`      // 是否为loopback设备（系统音频输出）
}

// AudioCaptureConfig 音频捕获配置
type AudioCaptureConfig struct {
	Type             AudioCaptureType `json:"type"`               // 捕获类型
	SystemDevice     string           `json:"system_device"`      // 系统音频设备名称
	MicrophoneDevice string           `json:"microphone_device"`  // 麦克风设备名称
	SystemVolume     float64          `json:"system_volume"`      // 系统音频音量 (0.0-1.0)
	MicrophoneVolume float64          `json:"microphone_volume"`  // 麦克风音量 (0.0-1.0)
	SampleRate       int              `json:"sample_rate"`        // 采样率（默认48000）
	Channels         int              `json:"channels"`           // 声道数（默认2）
	OutputPath       string           `json:"output_path"`        // 输出文件路径
	OutputFormat     string           `json:"output_format"`      // 输出格式：wav, aac, mp3
}

// AudioCaptureSession 音频捕获会话
type AudioCaptureSession struct {
	config    AudioCaptureConfig
	cmd       *exec.Cmd
	cancel    context.CancelFunc
	mu        sync.Mutex
	running   bool
	errChan   chan error
	stdinPipe io.WriteCloser // stdin管道，用于发送'q'命令停止FFmpeg
	waitDone  chan struct{}   // cmd.Wait() 完成信号
	waitErr   error          // cmd.Wait() 返回的错误
}

// AudioCapture 音频捕获管理器
type AudioCapture struct {
	mu       sync.Mutex
	sessions map[string]*AudioCaptureSession
}

// NewAudioCapture 创建音频捕获管理器
func NewAudioCapture() *AudioCapture {
	return &AudioCapture{
		sessions: make(map[string]*AudioCaptureSession),
	}
}

// ListAudioDevices 列出所有可用的DirectShow音频设备
// 通过 FFmpeg 的 dshow 设备列表功能获取系统中所有音频输入和输出设备
func (ac *AudioCapture) ListAudioDevices() ([]AudioDevice, error) {
	// 运行 ffmpeg -list_devices true -f dshow -i dummy 获取设备列表
	cmd := exec.Command("ffmpeg", "-list_devices", "true", "-f", "dshow", "-i", "dummy")
	output, err := cmd.CombinedOutput()
	// dshow 列出设备时会返回非零退出码，这是正常行为
	if err != nil && len(output) == 0 {
		return nil, fmt.Errorf("执行 FFmpeg 设备列表命令失败: %w", err)
	}

	devices := parseAudioDevices(string(output))
	return devices, nil
}

// parseAudioDevices 解析 FFmpeg dshow 设备列表输出
// 输出格式示例:
//   "设备名称" (audio)
//   Alternative name "@device_cm_xxx"
// 注意：此函数是唯一的音频设备解析实现，device.go 也调用此函数
func parseAudioDevices(output string) []AudioDevice {
	var devices []AudioDevice
	lines := strings.Split(output, "\n")

	// 匹配设备行的正则表达式
	// 格式: [in#0 @ 0x...] "设备名称" (audio)
	deviceRegex := regexp.MustCompile(`"([^"]+)"\s+\(audio\)`)
	// 备用名称正则：只匹配 @device 前缀的名称（FFmpeg dshow 设备的内部名称格式）
	altNameRegex := regexp.MustCompile(`"(@device[^"]+)"`)

	var currentDevice *AudioDevice

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// 检查是否是设备行
		if matches := deviceRegex.FindStringSubmatch(line); len(matches) > 1 {
			deviceName := matches[1]
			device := AudioDevice{
				Name:       deviceName,
				DeviceType: "audio_input",
			}
			devices = append(devices, device)
			currentDevice = &devices[len(devices)-1]
			continue
		}

		// 检查是否是备用名称行
		if currentDevice != nil && strings.Contains(line, "Alternative name") {
			if altMatches := altNameRegex.FindStringSubmatch(line); len(altMatches) > 1 {
				currentDevice.AlternateName = altMatches[1]
			}
			currentDevice = nil
		}
	}

	// 根据设备名称判断是否为loopback设备（系统音频输出）
	// Windows上常见的loopback设备名称包含"混音"、"Stereo Mix"、"What U Hear"等关键词
	loopbackKeywords := []string{"混音", "Stereo Mix", "What U Hear", "Loopback", "Wave Out", "Speakers", "扬声器"}
	for i := range devices {
		nameLower := strings.ToLower(devices[i].Name)
		for _, keyword := range loopbackKeywords {
			if strings.Contains(nameLower, strings.ToLower(keyword)) {
				devices[i].IsLoopback = true
				devices[i].DeviceType = "audio_output"
				break
			}
		}
	}

	return devices
}

// StartCapture 启动音频捕获
// 根据配置类型启动系统音频、麦克风或混合音频捕获
func (ac *AudioCapture) StartCapture(sessionID string, config AudioCaptureConfig) error {
	// 验证配置（不需要锁保护）
	if err := validateAudioConfig(config); err != nil {
		return fmt.Errorf("音频配置无效: %w", err)
	}

	// 设置默认值
	if config.SampleRate == 0 {
		config.SampleRate = 48000
	}
	if config.Channels == 0 {
		config.Channels = 2
	}
	if config.SystemVolume == 0 {
		config.SystemVolume = 1.0
	}
	if config.MicrophoneVolume == 0 {
		config.MicrophoneVolume = 1.0
	}
	if config.OutputFormat == "" {
		config.OutputFormat = "wav"
	}

	session := &AudioCaptureSession{
		config: config,
		// 使用较大的缓冲区避免多次失败时阻塞发送方
		// 设置为 10 可容纳短暂的突发错误而不会丢失
		errChan: make(chan error, 10),
	}

	// 仅在注册 session 时持有锁，注册完成后立即释放
	// 避免 defer 持锁导致 goroutine 内再次获取锁时死锁
	ac.mu.Lock()
	if _, exists := ac.sessions[sessionID]; exists {
		ac.mu.Unlock()
		return fmt.Errorf("音频捕获会话已存在: %s", sessionID)
	}
	ac.sessions[sessionID] = session
	ac.mu.Unlock()

	// 启动捕获协程（goroutine 内部独立获取锁，不会与外层死锁）
	go func() {
		if err := session.start(); err != nil {
			session.errChan <- err
			ac.mu.Lock()
			delete(ac.sessions, sessionID)
			ac.mu.Unlock()
		}
	}()

	log.Printf("[音频捕获] 启动会话 %s, 类型: %s", sessionID, config.Type)
	return nil
}

// StopCapture 停止音频捕获
func (ac *AudioCapture) StopCapture(sessionID string) error {
	ac.mu.Lock()
	session, exists := ac.sessions[sessionID]
	if !exists {
		ac.mu.Unlock()
		return fmt.Errorf("音频捕获会话不存在: %s", sessionID)
	}
	delete(ac.sessions, sessionID)
	ac.mu.Unlock()

	return session.stop()
}

// GetCaptureStatus 获取捕获状态
func (ac *AudioCapture) GetCaptureStatus(sessionID string) (bool, error) {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	session, exists := ac.sessions[sessionID]
	if !exists {
		return false, fmt.Errorf("音频捕获会话不存在: %s", sessionID)
	}

	session.mu.Lock()
	defer session.mu.Unlock()
	return session.running, nil
}

// validateAudioConfig 验证音频捕获配置
func validateAudioConfig(config AudioCaptureConfig) error {
	if config.Type == "" {
		return fmt.Errorf("音频捕获类型不能为空")
	}

	switch config.Type {
	case AudioTypeSystem:
		if config.SystemDevice == "" {
			return fmt.Errorf("系统音频捕获需要指定系统音频设备")
		}
	case AudioTypeMicrophone:
		if config.MicrophoneDevice == "" {
			return fmt.Errorf("麦克风捕获需要指定麦克风设备")
		}
	case AudioTypeMixed:
		if config.SystemDevice == "" && config.MicrophoneDevice == "" {
			return fmt.Errorf("混合音频捕获至少需要一个音频设备")
		}
	default:
		return fmt.Errorf("不支持的音频捕获类型: %s", config.Type)
	}

	if config.OutputPath == "" {
		return fmt.Errorf("输出文件路径不能为空")
	}

	// 验证音量范围
	if config.SystemVolume < 0 || config.SystemVolume > 1.0 {
		return fmt.Errorf("系统音频音量必须在 0.0-1.0 之间")
	}
	if config.MicrophoneVolume < 0 || config.MicrophoneVolume > 1.0 {
		return fmt.Errorf("麦克风音量必须在 0.0-1.0 之间")
	}

	return nil
}

// start 启动FFmpeg音频捕获进程
func (s *AudioCaptureSession) start() error {
	s.mu.Lock()
	s.running = true
	s.waitDone = make(chan struct{})
	s.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel

	args := s.buildFFmpegArgs()
	s.cmd = exec.CommandContext(ctx, "ffmpeg", args...)

	// 设置日志输出
	log.Printf("[音频捕获] FFmpeg 命令: ffmpeg %s", strings.Join(args, " "))

	// 设置stdin管道，用于发送'q'命令让FFmpeg优雅退出（Windows兼容方案）
	stdinPipe, err := s.cmd.StdinPipe()
	if err != nil {
		log.Printf("[音频捕获] 创建stdin管道失败: %v，将使用Kill方式停止", err)
	} else {
		s.stdinPipe = stdinPipe
	}

	// 启动进程
	if err := s.cmd.Start(); err != nil {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
		return fmt.Errorf("启动 FFmpeg 失败: %w", err)
	}

	// 等待进程结束
	go func() {
		err := s.cmd.Wait()
		s.waitErr = err
		close(s.waitDone) // 通知等待方进程已退出
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
		if err != nil {
			log.Printf("[音频捕获] FFmpeg 进程退出: %v", err)
		}
	}()

	return nil
}

// stop 停止FFmpeg音频捕获进程
// BUG-01修复：Windows下不支持os.Interrupt，使用stdin发送'q'命令让FFmpeg优雅退出
// 修复：发送停止信号后等待进程实际退出，超时则强制Kill
func (s *AudioCaptureSession) stop() error {
	s.mu.Lock()

	if !s.running {
		s.mu.Unlock()
		return nil
	}

	if s.cancel != nil {
		s.cancel()
	}

	// 发送停止信号
	if s.cmd != nil && s.cmd.Process != nil {
		// 优先通过stdin发送'q'命令，让FFmpeg完成当前帧写入后优雅退出
		if s.stdinPipe != nil {
			_, err := s.stdinPipe.Write([]byte("q"))
			if err != nil {
				log.Printf("[音频捕获] 发送'q'命令失败: %v，使用Kill方式停止", err)
				s.cmd.Process.Kill()
			}
			// 关闭stdin管道
			s.stdinPipe.Close()
			s.stdinPipe = nil
		} else {
			// 没有stdin管道，直接终止进程
			log.Printf("[音频捕获] 无stdin管道，使用Kill方式停止")
			s.cmd.Process.Kill()
		}
	}

	s.running = false
	s.mu.Unlock()

	// 等待进程退出，最多等待5秒
	select {
	case <-s.waitDone:
		// 进程已正常退出
		log.Printf("[音频捕获] 已停止捕获会话")
		return nil
	case <-time.After(5 * time.Second):
		// 超时，强制Kill进程
		log.Printf("[音频捕获] 等待进程退出超时，强制Kill")
		if s.cmd != nil && s.cmd.Process != nil {
			s.cmd.Process.Kill()
		}
		<-s.waitDone
		log.Printf("[音频捕获] 已停止捕获会话（强制终止）")
		return nil
	}
}

// buildFFmpegArgs 构建FFmpeg命令行参数
// 根据不同的音频捕获类型构建相应的参数
func (s *AudioCaptureSession) buildFFmpegArgs() []string {
	var args []string
	config := s.config

	// 全局参数
	args = append(args, "-y")            // 覆盖输出文件
	args = append(args, "-loglevel", "info")

	switch config.Type {
	case AudioTypeSystem:
		// 系统音频捕获（loopback）
		args = s.buildSystemAudioArgs(args)

	case AudioTypeMicrophone:
		// 麦克风捕获
		args = s.buildMicrophoneArgs(args)

	case AudioTypeMixed:
		// 混合音频捕获（系统音频 + 麦克风）
		args = s.buildMixedAudioArgs(args)
	}

	// 输出参数
	args = s.buildOutputArgs(args)

	return args
}

// buildSystemAudioArgs 构建系统音频捕获参数
// 使用 dshow 设备捕获系统音频输出（loopback）
// SE-03修复：清理设备名称，防止命令注入
func (s *AudioCaptureSession) buildSystemAudioArgs(args []string) []string {
	config := s.config

	// SE-03修复：清理设备名称
	sanitizedDevice := ffmpeg.SanitizeDeviceName(config.SystemDevice)

	// 输入参数：使用 dshow 捕获系统音频
	args = append(args,
		"-f", "dshow",
		"-audio_buffer_size", "50", // 减小缓冲区降低延迟（毫秒）
		"-i", fmt.Sprintf("audio=%s", sanitizedDevice),
	)

	// 音频编码参数
	args = append(args,
		"-ar", fmt.Sprintf("%d", config.SampleRate),
		"-ac", fmt.Sprintf("%d", config.Channels),
	)

	// 如果需要调节音量，使用volume滤镜
	if config.SystemVolume != 1.0 {
		args = append(args,
			"-af", fmt.Sprintf("volume=%.2f", config.SystemVolume),
		)
	}

	return args
}

// buildMicrophoneArgs 构建麦克风捕获参数
// 使用 dshow 设备捕获麦克风输入
// SE-03修复：清理设备名称，防止命令注入
func (s *AudioCaptureSession) buildMicrophoneArgs(args []string) []string {
	config := s.config

	// SE-03修复：清理设备名称
	sanitizedDevice := ffmpeg.SanitizeDeviceName(config.MicrophoneDevice)

	// 输入参数：使用 dshow 捕获麦克风
	args = append(args,
		"-f", "dshow",
		"-audio_buffer_size", "50",
		"-i", fmt.Sprintf("audio=%s", sanitizedDevice),
	)

	// 音频编码参数
	args = append(args,
		"-ar", fmt.Sprintf("%d", config.SampleRate),
		"-ac", fmt.Sprintf("%d", config.Channels),
	)

	// 如果需要调节音量，使用volume滤镜
	if config.MicrophoneVolume != 1.0 {
		args = append(args,
			"-af", fmt.Sprintf("volume=%.2f", config.MicrophoneVolume),
		)
	}

	return args
}

// buildMixedAudioArgs 构建混合音频捕获参数
// 将系统音频和麦克风输入通过 amix 滤镜混合为单路音频流
// SE-03修复：清理设备名称，防止命令注入
func (s *AudioCaptureSession) buildMixedAudioArgs(args []string) []string {
	config := s.config

	hasSystem := config.SystemDevice != ""
	hasMic := config.MicrophoneDevice != ""

	// 输入1：系统音频（如果配置了）
	if hasSystem {
		sanitizedDevice := ffmpeg.SanitizeDeviceName(config.SystemDevice)
		args = append(args,
			"-f", "dshow",
			"-audio_buffer_size", "50",
			"-i", fmt.Sprintf("audio=%s", sanitizedDevice),
		)
	}

	// 输入2：麦克风（如果配置了）
	if hasMic {
		sanitizedDevice := ffmpeg.SanitizeDeviceName(config.MicrophoneDevice)
		args = append(args,
			"-f", "dshow",
			"-audio_buffer_size", "50",
			"-i", fmt.Sprintf("audio=%s", sanitizedDevice),
		)
	}

	// 音频滤镜链
	var filters []string

	// 系统音频音量调节
	if hasSystem && config.SystemVolume != 1.0 {
		filters = append(filters, fmt.Sprintf("[0:a]volume=%.2f[sys]", config.SystemVolume))
	}

	// 麦克风音量调节
	if hasMic && config.MicrophoneVolume != 1.0 {
		inputIdx := 0
		if hasSystem {
			inputIdx = 1
		}
		filters = append(filters, fmt.Sprintf("[%d:a]volume=%.2f[mic]", inputIdx, config.MicrophoneVolume))
	}

	// 使用 amix 滤镜混合音频
	if hasSystem && hasMic {
		// 两个输入都需要混合
		sysLabel := "[0:a]"
		micLabel := "[1:a]"

		// 如果有音量调节，使用调整后的标签
		if config.SystemVolume != 1.0 {
			sysLabel = "[sys]"
		}
		if config.MicrophoneVolume != 1.0 {
			micLabel = "[mic]"
		}

		// amix 参数：
		// inputs=2: 两个输入流
		// duration=longest: 以较长的流为准
		// dropout_transition=3: 流结束时的过渡时间（秒）
		// normalize=0: 不自动归一化音量（保持独立音量控制）
		filters = append(filters, fmt.Sprintf(
			"%s%samix=inputs=2:duration=longest:dropout_transition=3:normalize=0[out]",
			sysLabel, micLabel,
		))

		args = append(args, "-af", strings.Join(filters, ";"))
	} else if len(filters) > 0 {
		// 只有一个输入但需要音量调节
		args = append(args, "-af", strings.Join(filters, ";"))
	}

	// 音频编码参数
	args = append(args,
		"-ar", fmt.Sprintf("%d", config.SampleRate),
		"-ac", fmt.Sprintf("%d", config.Channels),
	)

	return args
}

// buildOutputArgs 构建输出参数
func (s *AudioCaptureSession) buildOutputArgs(args []string) []string {
	config := s.config

	// 根据输出格式设置编码器
	switch config.OutputFormat {
	case "wav":
		args = append(args, "-c:a", "pcm_s16le") // 16位PCM
	case "aac":
		args = append(args, "-c:a", "aac", "-b:a", "192k")
	case "mp3":
		args = append(args, "-c:a", "libmp3lame", "-b:a", "192k")
	case "flac":
		args = append(args, "-c:a", "flac")
	default:
		args = append(args, "-c:a", "pcm_s16le")
	}

	args = append(args, config.OutputPath)
	return args
}
