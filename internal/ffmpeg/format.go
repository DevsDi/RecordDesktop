package ffmpeg

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"syscall"
)

// OutputFormat 输出格式类型
type OutputFormat string

const (
	FormatMP4 OutputFormat = "mp4"  // MP4格式
	FormatMKV OutputFormat = "mkv"  // MKV格式
)

// FormatConfig 格式配置
type FormatConfig struct {
	Format      OutputFormat // 输出格式
	OutputPath  string       // 输出文件路径
	VideoCodec  string       // 视频编码器
	AudioCodec  string       // 音频编码器
	VideoBitrate string      // 视频码率
	AudioBitrate string      // 音频码率
	FPS         int          // 帧率
	Resolution  string       // 分辨率 (如 "1920x1080")
	Preset      string       // 编码预设 (ultrafast, superfast, veryfast, faster, fast, medium, slow, slower, veryslow)
	CRF         int          // CRF质量值 (0-51, 越小质量越高)

	// 设备和捕获模式参数
	AudioDevice  string // 音频设备名称（dshow设备名，为空时不添加音频输入）
	CaptureMode  string // 捕获模式：fullscreen/region/window
	WindowTitle  string // 窗口标题（窗口模式使用）
	RegionX      int    // 区域左上角X坐标
	RegionY      int    // 区域左上角Y坐标
	RegionWidth  int    // 区域宽度
	RegionHeight int    // 区域高度

	// 音频参数（CQ-11：从AudioSettings读取，不再硬编码）
	AudioSampleRate int // 音频采样率（默认44100）
	AudioChannels   int // 音频声道数（默认2）
}

// NewDefaultFormatConfig 创建默认格式配置
func NewDefaultFormatConfig(format OutputFormat, outputPath string) *FormatConfig {
	return &FormatConfig{
		Format:          format,
		OutputPath:      outputPath,
		VideoCodec:      "libx264",
		AudioCodec:      "aac",
		VideoBitrate:    "3000k",
		AudioBitrate:    "128k",
		FPS:             30,
		Resolution:      "1920x1080",
		Preset:          "veryfast",
		CRF:             23,
		AudioSampleRate: 44100,
		AudioChannels:   2,
	}
}

// BuildFFmpegArgs 构建FFmpeg命令行参数
func (c *FormatConfig) BuildFFmpegArgs() []string {
	args := []string{
		"-y", // 覆盖输出文件
	}

	// 视频输入参数 - 根据捕获模式构建
	args = c.buildVideoInputArgs(args)

	// SE-02/CQ-12修复：音频输入参数 - 使用用户选择的设备，清理设备名称防止注入
	// 不再硬编码默认设备"virtual-audio-capturer"，由调用方确保AudioDevice已设置
	// 忽略无效的设备名（如"default"、"enabled"等非实际设备名）
	if c.AudioDevice != "" && c.AudioDevice != "default" && c.AudioDevice != "enabled" {
		sanitizedDevice := sanitizeDeviceName(c.AudioDevice)
		args = append(args,
			"-f", "dshow", // DirectShow音频捕获
			"-i", fmt.Sprintf("audio=%s", sanitizedDevice),
		)
	}

	// 视频编码参数
	args = append(args,
		"-c:v", c.VideoCodec,
		"-b:v", c.VideoBitrate,
		"-preset", c.Preset,
		"-crf", fmt.Sprintf("%d", c.CRF),
		"-pix_fmt", "yuv420p", // 像素格式，确保兼容性
	)

	// 分辨率缩放（如果需要）
	if c.Resolution != "" {
		args = append(args, "-s", c.Resolution)
	}

	// CQ-11修复：音频编码参数 - 从配置读取采样率和声道数，不再硬编码44100/2
	sampleRate := c.AudioSampleRate
	if sampleRate <= 0 {
		sampleRate = 44100
	}
	channels := c.AudioChannels
	if channels <= 0 {
		channels = 2
	}
	args = append(args,
		"-c:a", c.AudioCodec,
		"-b:a", c.AudioBitrate,
		"-ar", fmt.Sprintf("%d", sampleRate),
		"-ac", fmt.Sprintf("%d", channels),
	)

	// 格式特定参数
	switch c.Format {
	case FormatMP4:
		// MP4格式参数
		args = append(args,
			"-movflags", "+faststart", // 快速播放优化
			"-f", "mp4", // 使用mp4 muxer
		)
	case FormatMKV:
		// MKV格式参数
		args = append(args,
			"-f", "matroska", // 使用matroska muxer
		)
	}

	// 输出文件
	args = append(args, c.OutputPath)

	return args
}

// buildVideoInputArgs 根据捕获模式构建视频输入参数
func (c *FormatConfig) buildVideoInputArgs(args []string) []string {
	switch c.CaptureMode {
	case "window":
		// 窗口捕获模式
		args = append(args,
			"-f", "gdigrab",
			"-framerate", fmt.Sprintf("%d", c.FPS),
		)
		if c.WindowTitle != "" {
			// SE-01修复：清理窗口标题，防止FFmpeg命令注入
			sanitizedTitle := sanitizeWindowTitle(c.WindowTitle)
			args = append(args, "-i", fmt.Sprintf("title=%s", sanitizedTitle))
		} else {
			args = append(args, "-i", "desktop")
		}
	case "region":
		// 区域捕获模式
		args = append(args,
			"-f", "gdigrab",
			"-framerate", fmt.Sprintf("%d", c.FPS),
		)
		if c.RegionWidth > 0 && c.RegionHeight > 0 {
			args = append(args,
				"-offset_x", fmt.Sprintf("%d", c.RegionX),
				"-offset_y", fmt.Sprintf("%d", c.RegionY),
				"-video_size", fmt.Sprintf("%dx%d", c.RegionWidth, c.RegionHeight),
			)
		}
		args = append(args, "-i", "desktop")
	default:
		// 全屏捕获模式（默认）
		// 检查分辨率是否超出屏幕范围
		actualResolution := c.Resolution
		if c.Resolution != "" {
			// 解析设置的分辨率
			var reqWidth, reqHeight int
			fmt.Sscanf(c.Resolution, "%dx%d", &reqWidth, &reqHeight)

			// 获取实际屏幕分辨率
			screenWidth, screenHeight := getScreenResolution()

			// 如果设置的分辨率大于实际屏幕，使用实际屏幕分辨率
			if reqWidth > screenWidth || reqHeight > screenHeight {
				actualResolution = fmt.Sprintf("%dx%d", screenWidth, screenHeight)
				log.Printf("[FFmpeg] 设置的分辨率 %s 超出屏幕范围，自动调整为 %s", c.Resolution, actualResolution)
			}
		}

		args = append(args,
			"-f", "gdigrab",
			"-framerate", fmt.Sprintf("%d", c.FPS),
			"-video_size", actualResolution,
			"-i", "desktop",
		)
	}
	return args
}

// GetFileExtension 获取文件扩展名
func (f OutputFormat) GetFileExtension() string {
	return "." + string(f)
}

// GetMimeType 获取MIME类型
func (f OutputFormat) GetMimeType() string {
	switch f {
	case FormatMP4:
		return "video/mp4"
	case FormatMKV:
		return "video/x-matroska"
	default:
		return "application/octet-stream"
	}
}

// GetMuxerName 获取muxer名称
func (f OutputFormat) GetMuxerName() string {
	switch f {
	case FormatMP4:
		return "mp4"
	case FormatMKV:
		return "matroska"
	default:
		return ""
	}
}

// Validate 验证格式配置
func (c *FormatConfig) Validate() error {
	// 检查输出路径
	if c.OutputPath == "" {
		return fmt.Errorf("输出路径不能为空")
	}

	// 检查文件扩展名
	ext := filepath.Ext(c.OutputPath)
	expectedExt := c.Format.GetFileExtension()
	if !strings.EqualFold(ext, expectedExt) {
		return fmt.Errorf("文件扩展名不匹配: 期望 %s, 实际 %s", expectedExt, ext)
	}

	// 检查帧率
	if c.FPS <= 0 || c.FPS > 120 {
		return fmt.Errorf("帧率必须在 1-120 之间")
	}

	// 检查CRF
	if c.CRF < 0 || c.CRF > 51 {
		return fmt.Errorf("CRF值必须在 0-51 之间")
	}

	// 检查分辨率格式
	if c.Resolution != "" {
		parts := strings.Split(c.Resolution, "x")
		if len(parts) != 2 {
			return fmt.Errorf("分辨率格式错误，应为 '宽x高'")
		}
	}

	return nil
}

// GetSupportedFormats 获取支持的格式列表
func GetSupportedFormats() []OutputFormat {
	return []OutputFormat{
		FormatMP4,
		FormatMKV,
	}
}

// IsSupportedFormat 检查是否是支持的格式
func IsSupportedFormat(format string) bool {
	for _, f := range GetSupportedFormats() {
		if strings.EqualFold(string(f), format) {
			return true
		}
	}
	return false
}

// getScreenResolution 获取屏幕分辨率（Windows API）
func getScreenResolution() (int, int) {
	user32 := syscall.NewLazyDLL("user32.dll")
	getSystemMetrics := user32.NewProc("GetSystemMetrics")

	// SM_CXSCREEN = 0, SM_CYSCREEN = 1
	width, _, _ := getSystemMetrics.Call(0)
	height, _, _ := getSystemMetrics.Call(1)

	return int(width), int(height)
}
