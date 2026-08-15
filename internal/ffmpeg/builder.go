package ffmpeg

import (
	"fmt"
	"os/exec"
	"syscall"
)

// FFmpegInfo FFmpeg版本信息
type FFmpegInfo struct {
	Path    string // FFmpeg路径
	Version string // 版本号
}

// CheckFFmpeg 检查FFmpeg是否可用
func CheckFFmpeg() (*FFmpegInfo, error) {
	// 获取FFmpeg路径（优先本地目录，回退PATH）
	path := GetFFmpegPath()

	// 验证FFmpeg是否可执行
	cmd := exec.Command(path, "-version")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("FFmpeg不可用（路径: %s），请确保已安装: %w", path, err)
	}

	info := &FFmpegInfo{
		Path: path,
	}

	// 解析版本号（第一行格式：ffmpeg version X.X.X）
	versionStr := string(output)
	if len(versionStr) > 0 {
		// 简单提取版本信息
		for i, line := range splitLines(versionStr) {
			if i == 0 {
				info.Version = line
				break
			}
		}
	}

	return info, nil
}

// splitLines 按行分割字符串
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' || s[i] == '\r' {
			if start < i {
				lines = append(lines, s[start:i])
			}
			start = i + 1
			// 跳过 \r\n
			if i+1 < len(s) && s[i] == '\r' && s[i+1] == '\n' {
				i++
				start++
			}
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// RecordingConfig 录制配置
type RecordingConfig struct {
	ScreenWidth  int          // 屏幕宽度
	ScreenHeight int          // 屏幕高度
	FPS          int          // 帧率
	Format       OutputFormat // 输出格式
	OutputPath   string       // 输出路径
	VideoBitrate string       // 视频码率
	AudioBitrate string       // 音频码率
	Preset       string       // 编码预设
	CRF          int          // CRF质量值
	RecordAudio  bool         // 是否录制音频

	// 编码器设置（从用户设置读取，不再硬编码）
	VideoEncoder string       // 视频编码器（如 libx264, h264_nvenc 等）
	AudioEncoder string       // 音频编码器（如 aac, libmp3lame 等）

	// 设备选择参数（从前端传入）
	CaptureMode      string // 捕获模式：fullscreen/window
	ScreenDevice     string // 屏幕设备标识
	AudioInputDevice string // 音频输入设备名称（麦克风）
	AudioOutputDevice string // 音频输出设备名称（系统音频/loopback）
	WindowTitle      string // 窗口标题（窗口模式使用）

	// CQ-11修复：音频参数（从AudioSettings读取，不再硬编码）
	AudioSampleRate int // 音频采样率（默认44100）
	AudioChannels   int // 音频声道数（默认2）

	// WASAPI 参数
	UseWASAPI bool // 是否使用 WASAPI loopback 捕获系统音频（默认 true）

	// Core Audio API 参数
	UseCoreAudio bool // 是否使用 Core Audio API 捕获音频

	// 虚拟机环境标记
	IsVirtualMachine bool // 是否运行在虚拟机中（虚拟机中WASAPI不工作，降级为dshow）
}

// ToFormatConfig 转换为FormatConfig
// P13修复：从RecordingConfig读取编码器设置，不再硬编码libx264
func (c *RecordingConfig) ToFormatConfig() *FormatConfig {
	// 视频编码器：优先使用用户选择的编码器，默认libx264
	videoCodec := "libx264"
	if c.VideoEncoder != "" {
		videoCodec = c.VideoEncoder
	}

	// 音频编码器：优先使用用户选择的编码器，默认aac
	audioCodec := "aac"
	if c.AudioEncoder != "" {
		audioCodec = c.AudioEncoder
	}

	return &FormatConfig{
		Format:          c.Format,
		OutputPath:      c.OutputPath,
		VideoCodec:      videoCodec,
		AudioCodec:      audioCodec,
		VideoBitrate:    c.VideoBitrate,
		AudioBitrate:    c.AudioBitrate,
		FPS:             c.FPS,
		Resolution:      fmt.Sprintf("%dx%d", c.ScreenWidth, c.ScreenHeight),
		Preset:          c.Preset,
		CRF:             c.CRF,
		AudioDevice:     c.AudioOutputDevice,  // 系统音频设备（loopback）
		MicrophoneDevice: c.AudioInputDevice,  // 麦克风设备
		CaptureMode:     c.CaptureMode,
		WindowTitle:     c.WindowTitle,
		AudioSampleRate: c.AudioSampleRate,
		AudioChannels:   c.AudioChannels,
		UseWASAPI:       true, // 默认使用 WASAPI loopback 捕获系统音频
		UseCoreAudio:    c.UseCoreAudio,
		IsVirtualMachine: c.IsVirtualMachine,
	}
}

// BuildArgs 构建FFmpeg参数
func (c *RecordingConfig) BuildArgs() []string {
	config := c.ToFormatConfig()
	return config.BuildFFmpegArgs()
}
