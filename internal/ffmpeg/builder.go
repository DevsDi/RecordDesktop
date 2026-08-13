package ffmpeg

import (
	"fmt"
	"os/exec"
)

// FFmpegInfo FFmpeg版本信息
type FFmpegInfo struct {
	Path    string // FFmpeg路径
	Version string // 版本号
}

// CheckFFmpeg 检查FFmpeg是否可用
func CheckFFmpeg() (*FFmpegInfo, error) {
	// 检查FFmpeg是否在PATH中
	path, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, fmt.Errorf("FFmpeg未找到，请确保已安装并添加到PATH: %w", err)
	}

	// 获取版本信息
	cmd := exec.Command(path, "-version")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("获取FFmpeg版本失败: %w", err)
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
	CaptureMode      string // 捕获模式：fullscreen/region/window
	ScreenDevice     string // 屏幕设备标识
	AudioInputDevice string // 音频输入设备名称（麦克风）
	AudioOutputDevice string // 音频输出设备名称（系统音频/loopback）
	WindowTitle      string // 窗口标题（窗口模式使用）
	RegionX          int    // 区域左上角X坐标
	RegionY          int    // 区域左上角Y坐标
	RegionWidth      int    // 区域宽度
	RegionHeight     int    // 区域高度

	// CQ-11修复：音频参数（从AudioSettings读取，不再硬编码）
	AudioSampleRate int // 音频采样率（默认44100）
	AudioChannels   int // 音频声道数（默认2）
}

// NewRecordingConfig 创建默认录制配置
func NewRecordingConfig(outputPath string, format OutputFormat) *RecordingConfig {
	return &RecordingConfig{
		ScreenWidth:      1920,
		ScreenHeight:     1080,
		FPS:              30,
		Format:           format,
		OutputPath:       outputPath,
		VideoBitrate:     "3000k",
		AudioBitrate:     "128k",
		Preset:           "veryfast",
		CRF:              23,
		RecordAudio:      true,
		VideoEncoder:     "libx264",
		AudioEncoder:     "aac",
		AudioSampleRate:  44100,
		AudioChannels:    2,
	}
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
		AudioDevice:     c.AudioOutputDevice,
		CaptureMode:     c.CaptureMode,
		WindowTitle:     c.WindowTitle,
		RegionX:         c.RegionX,
		RegionY:         c.RegionY,
		RegionWidth:     c.RegionWidth,
		RegionHeight:    c.RegionHeight,
		AudioSampleRate: c.AudioSampleRate,
		AudioChannels:   c.AudioChannels,
	}
}

// BuildArgs 构建FFmpeg参数
func (c *RecordingConfig) BuildArgs() []string {
	config := c.ToFormatConfig()
	return config.BuildFFmpegArgs()
}
