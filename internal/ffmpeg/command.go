package ffmpeg

import (
	"fmt"
	"strings"
)

// EncoderType 编码器类型
type EncoderType string

const (
	EncoderH264    EncoderType = "libx264"    // 软件H264编码器
	EncoderH265    EncoderType = "libx265"    // 软件H265编码器
	EncoderNVENC   EncoderType = "h264_nvenc" // NVIDIA硬件编码器
	EncoderAMF     EncoderType = "h264_amf"   // AMD硬件编码器
	EncoderQSV     EncoderType = "h264_qsv"   // Intel QuickSync编码器
	EncoderNVENCHEVC EncoderType = "hevc_nvenc" // NVIDIA HEVC硬件编码器
	EncoderAMFHEVC   EncoderType = "hevc_amf"   // AMD HEVC硬件编码器
	EncoderQSVHEVC   EncoderType = "hevc_qsv"   // Intel HEVC硬件编码器
)

// 额外输出格式常量（在 format.go 中已定义 FormatMP4, FormatMKV）
const (
	FormatAVI  OutputFormat = "avi"
	FormatFLV  OutputFormat = "flv"
	FormatWEBM OutputFormat = "webm"
)

// CaptureMode 捕获模式
type CaptureMode string

const (
	CaptureFullScreen CaptureMode = "fullscreen" // 全屏捕获
	CaptureRegion    CaptureMode = "region"      // 区域捕获
	CaptureWindow    CaptureMode = "window"      // 窗口捕获
)

// FFmpegCommand FFmpeg命令构建器
type FFmpegCommand struct {
	// 输入源配置
	inputSource string      // 输入源（桌面或窗口）
	captureMode CaptureMode // 捕获模式

	// 区域捕获参数
	offsetX  int // 区域左上角X坐标
	offsetY  int // 区域左上角Y坐标
	width    int // 区域宽度
	height   int // 区域高度

	// 窗口捕获参数
	windowTitle string // 窗口标题

	// 编码器配置
	videoEncoder  EncoderType // 视频编码器
	audioEncoder  string      // 音频编码器
	pixelFormat   string      // 像素格式

	// 输出参数
	frameRate  int         // 帧率
	bitRate    string      // 视频码率
	resolution string      // 分辨率（宽x高）
	outputPath string      // 输出文件路径
	format     OutputFormat // 输出格式

	// 高级选项
	preset      string // 编码预设（ultrafast, superfast, veryfast, faster, fast, medium, slow, slower, veryslow）
	crf         int    // CRF质量值（0-51，越小质量越高）
	threads     int    // 编码线程数
	audioSample int    // 音频采样率
	audioBitrate string // 音频码率
	showRegion  bool   // 是否显示捕获区域边框
	duration    int    // 录制时长（秒），0表示不限制
}

// NewFFmpegCommand 创建新的FFmpeg命令构建器
func NewFFmpegCommand() *FFmpegCommand {
	return &FFmpegCommand{
		inputSource:   "desktop",
		captureMode:   CaptureFullScreen,
		videoEncoder:  EncoderH264,
		audioEncoder:  "aac",
		pixelFormat:   "yuv420p",
		frameRate:     30,
		bitRate:       "3000k",
		outputPath:    "output.mp4",
		format:        FormatMP4,
		preset:        "medium",
		crf:           23,
		threads:       0, // 0表示自动
		audioSample:   44100,
		audioBitrate:  "128k",
	}
}

// SetCaptureMode 设置捕获模式
func (c *FFmpegCommand) SetCaptureMode(mode CaptureMode) *FFmpegCommand {
	c.captureMode = mode
	return c
}

// SetRegion 设置区域捕获参数
func (c *FFmpegCommand) SetRegion(x, y, width, height int) *FFmpegCommand {
	c.offsetX = x
	c.offsetY = y
	c.width = width
	c.height = height
	c.captureMode = CaptureRegion
	return c
}

// SetWindowTitle 设置窗口标题
// 在入口处清理特殊字符，防止命令注入
func (c *FFmpegCommand) SetWindowTitle(title string) *FFmpegCommand {
	c.windowTitle = sanitizeWindowTitle(title)
	c.captureMode = CaptureWindow
	return c
}

// SetVideoEncoder 设置视频编码器
func (c *FFmpegCommand) SetVideoEncoder(encoder EncoderType) *FFmpegCommand {
	c.videoEncoder = encoder
	return c
}

// SetFrameRate 设置帧率
func (c *FFmpegCommand) SetFrameRate(fps int) *FFmpegCommand {
	c.frameRate = fps
	return c
}

// SetBitRate 设置视频码率
func (c *FFmpegCommand) SetBitRate(bitrate string) *FFmpegCommand {
	c.bitRate = bitrate
	return c
}

// SetResolution 设置分辨率
func (c *FFmpegCommand) SetResolution(width, height int) *FFmpegCommand {
	c.resolution = fmt.Sprintf("%dx%d", width, height)
	return c
}

// SetOutputPath 设置输出路径
func (c *FFmpegCommand) SetOutputPath(path string) *FFmpegCommand {
	c.outputPath = path
	return c
}

// SetFormat 设置输出格式
func (c *FFmpegCommand) SetFormat(format OutputFormat) *FFmpegCommand {
	c.format = format
	return c
}

// SetPreset 设置编码预设
func (c *FFmpegCommand) SetPreset(preset string) *FFmpegCommand {
	c.preset = preset
	return c
}

// SetCRF 设置CRF质量值
func (c *FFmpegCommand) SetCRF(crf int) *FFmpegCommand {
	if crf < 0 {
		crf = 0
	}
	if crf > 51 {
		crf = 51
	}
	c.crf = crf
	return c
}

// SetThreads 设置编码线程数
func (c *FFmpegCommand) SetThreads(threads int) *FFmpegCommand {
	c.threads = threads
	return c
}

// SetDuration 设置录制时长
func (c *FFmpegCommand) SetDuration(seconds int) *FFmpegCommand {
	c.duration = seconds
	return c
}

// SetShowRegion 设置是否显示捕获区域边框
func (c *FFmpegCommand) SetShowRegion(show bool) *FFmpegCommand {
	c.showRegion = show
	return c
}

// SetPixelFormat 设置像素格式
func (c *FFmpegCommand) SetPixelFormat(format string) *FFmpegCommand {
	c.pixelFormat = format
	return c
}

// SetAudioEncoder 设置音频编码器
func (c *FFmpegCommand) SetAudioEncoder(encoder string) *FFmpegCommand {
	c.audioEncoder = encoder
	return c
}

// SetAudioBitrate 设置音频码率
func (c *FFmpegCommand) SetAudioBitrate(bitrate string) *FFmpegCommand {
	c.audioBitrate = bitrate
	return c
}

// sanitizeWindowTitle 已迁移至 util.go，统一在此包内使用

// BuildInputArgs 构建输入参数
func (c *FFmpegCommand) BuildInputArgs() []string {
	args := []string{}

	switch c.captureMode {
	case CaptureFullScreen, CaptureRegion:
		// 使用gdigrab捕获桌面
		args = append(args, "-f", "gdigrab")
		args = append(args, "-framerate", fmt.Sprintf("%d", c.frameRate))

		if c.captureMode == CaptureRegion && c.width > 0 && c.height > 0 {
			// 区域捕获：设置偏移和大小
			args = append(args, "-offset_x", fmt.Sprintf("%d", c.offsetX))
			args = append(args, "-offset_y", fmt.Sprintf("%d", c.offsetY))
			args = append(args, "-video_size", fmt.Sprintf("%dx%d", c.width, c.height))
		}

		// 显示区域边框（调试用）
		if c.showRegion && c.captureMode == CaptureRegion {
			args = append(args, "-show_region", "1")
		}

		args = append(args, "-i", "desktop")

	case CaptureWindow:
		// 使用gdigrab捕获窗口
		args = append(args, "-f", "gdigrab")
		args = append(args, "-framerate", fmt.Sprintf("%d", c.frameRate))
		args = append(args, "-i", fmt.Sprintf("title=%s", sanitizeWindowTitle(c.windowTitle)))
	}

	return args
}

// BuildVideoArgs 构建视频编码参数
func (c *FFmpegCommand) BuildVideoArgs() []string {
	args := []string{}

	// 设置像素格式
	args = append(args, "-pix_fmt", c.pixelFormat)

	// 设置视频编码器
	args = append(args, "-c:v", string(c.videoEncoder))

	// 根据编码器类型设置参数
	switch c.videoEncoder {
	case EncoderNVENC, EncoderNVENCHEVC:
		// NVIDIA编码器参数
		args = append(args, "-preset", c.mapNVIDIApreset(c.preset))
		args = append(args, "-rc", "vbr")
		args = append(args, "-cq", fmt.Sprintf("%d", c.crf))
		args = append(args, "-b:v", c.bitRate)
		args = append(args, "-maxrate", c.bitRate)
		args = append(args, "-bufsize", c.bitRate)

	case EncoderAMF, EncoderAMFHEVC:
		// AMD编码器参数
		args = append(args, "-quality", c.mapAMFQuality(c.preset))
		args = append(args, "-rc", "vbr_latency")
		args = append(args, "-qp_i", fmt.Sprintf("%d", c.crf))
		args = append(args, "-qp_p", fmt.Sprintf("%d", c.crf))
		args = append(args, "-b:v", c.bitRate)

	case EncoderQSV, EncoderQSVHEVC:
		// Intel QuickSync编码器参数
		args = append(args, "-preset", c.preset)
		args = append(args, "-global_quality", fmt.Sprintf("%d", c.crf))
		args = append(args, "-look_ahead", "1")
		args = append(args, "-b:v", c.bitRate)

	default:
		// 软件编码器参数
		args = append(args, "-preset", c.preset)
		args = append(args, "-crf", fmt.Sprintf("%d", c.crf))
		if c.bitRate != "" {
			args = append(args, "-maxrate", c.bitRate)
			args = append(args, "-bufsize", fmt.Sprintf("%dk", parseBitRate(c.bitRate)*2))
		}
	}

	// 设置分辨率（如果指定）
	if c.resolution != "" {
		args = append(args, "-s", c.resolution)
	}

	// 设置线程数
	if c.threads > 0 {
		args = append(args, "-threads", fmt.Sprintf("%d", c.threads))
	}

	return args
}

// BuildAudioArgs 构建音频参数
func (c *FFmpegCommand) BuildAudioArgs() []string {
	args := []string{}

	// 禁用音频（桌面录制通常不录制系统音频，除非配置了音频设备）
	args = append(args, "-an")

	return args
}

// BuildOutputArgs 构建输出参数
func (c *FFmpegCommand) BuildOutputArgs() []string {
	args := []string{}

	// 设置录制时长
	if c.duration > 0 {
		args = append(args, "-t", fmt.Sprintf("%d", c.duration))
	}

	// 设置输出格式
	if c.format != "" {
		args = append(args, "-f", string(c.format))
	}

	// 输出文件路径
	args = append(args, c.outputPath)

	return args
}

// Build 构建完整的FFmpeg命令行
func (c *FFmpegCommand) Build() []string {
	args := []string{"ffmpeg"}

	// 添加输入参数
	args = append(args, c.BuildInputArgs()...)

	// 添加视频编码参数
	args = append(args, c.BuildVideoArgs()...)

	// 添加音频参数
	args = append(args, c.BuildAudioArgs()...)

	// 添加输出参数
	args = append(args, c.BuildOutputArgs()...)

	return args
}

// BuildString 构建命令行字符串（用于显示和调试）
func (c *FFmpegCommand) BuildString() string {
	args := c.Build()
	return strings.Join(args, " ")
}

// mapNVIDIApreset 映射NVIDIA编码器预设
func (c *FFmpegCommand) mapNVIDIApreset(preset string) string {
	presetMap := map[string]string{
		"ultrafast": "p1",
		"superfast": "p2",
		"veryfast":  "p3",
		"faster":    "p4",
		"fast":      "p5",
		"medium":    "p6",
		"slow":      "p7",
		"slower":    "p7",
		"veryslow":  "p7",
	}
	if nvPreset, ok := presetMap[preset]; ok {
		return nvPreset
	}
	return "p6" // 默认medium
}

// mapAMFQuality 映射AMD编码器质量预设
func (c *FFmpegCommand) mapAMFQuality(preset string) string {
	presetMap := map[string]string{
		"ultrafast": "speed",
		"superfast": "speed",
		"veryfast":  "speed",
		"faster":    "speed",
		"fast":      "balanced",
		"medium":    "balanced",
		"slow":      "quality",
		"slower":    "quality",
		"veryslow":  "quality",
	}
	if amfPreset, ok := presetMap[preset]; ok {
		return amfPreset
	}
	return "balanced"
}

// parseBitRate 解析码率字符串为数值（kbps）
func parseBitRate(bitrate string) int {
	bitrate = strings.TrimSpace(bitrate)
	if strings.HasSuffix(bitrate, "k") || strings.HasSuffix(bitrate, "K") {
		bitrate = strings.TrimSuffix(strings.TrimSuffix(bitrate, "k"), "K")
	}
	var value int
	fmt.Sscanf(bitrate, "%d", &value)
	return value
}

// GetCaptureMode 获取当前捕获模式
func (c *FFmpegCommand) GetCaptureMode() CaptureMode {
	return c.captureMode
}

// GetOutputPath 获取输出路径
func (c *FFmpegCommand) GetOutputPath() string {
	return c.outputPath
}

// Validate 验证命令参数
func (c *FFmpegCommand) Validate() error {
	if c.outputPath == "" {
		return fmt.Errorf("输出路径不能为空")
	}

	if c.frameRate <= 0 || c.frameRate > 120 {
		return fmt.Errorf("帧率必须在1-120之间")
	}

	if c.captureMode == CaptureRegion {
		if c.width <= 0 || c.height <= 0 {
			return fmt.Errorf("区域捕获必须指定有效的宽度和高度")
		}
	}

	if c.captureMode == CaptureWindow && c.windowTitle == "" {
		return fmt.Errorf("窗口捕获必须指定窗口标题")
	}

	return nil
}
