package ffmpeg

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"syscall"

	"RecordDesktop/internal/constants"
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
	AudioDevice      string // 系统音频设备名称（dshow设备名，为空时不添加音频输入）
	MicrophoneDevice string // 麦克风设备名称（dshow设备名，为空时不添加麦克风输入）
	CaptureMode      string // 捕获模式：fullscreen/window
	WindowTitle      string // 窗口标题（窗口模式使用）

	// 音频参数（CQ-11：从AudioSettings读取，不再硬编码）
	AudioSampleRate int // 音频采样率（默认44100）
	AudioChannels   int // 音频声道数（默认2）

	// WASAPI 参数
	UseWASAPI bool // 是否使用 WASAPI loopback 捕获系统音频（默认 true）

	// Core Audio API 参数
	UseCoreAudio bool // 是否使用 Core Audio API 捕获音频（由外部 pipe 输入，不使用 FFmpeg 内置音频捕获）

	// 虚拟机环境标记
	IsVirtualMachine bool // 是否运行在虚拟机中（虚拟机中WASAPI不工作，降级为dshow）
}

// BuildFFmpegArgs 构建FFmpeg命令行参数
func (c *FormatConfig) BuildFFmpegArgs() []string {
	args := []string{
		"-y", // 覆盖输出文件
	}

	// 视频输入参数 - 根据捕获模式构建
	args = c.buildVideoInputArgs(args)

	// SE-02/CQ-12修复：音频输入参数 - 支持系统音频和麦克风双路输入
	// 系统音频优先使用 WASAPI loopback，回退到 dshow
	// 忽略无效的设备名（如"default"、"enabled"等非实际设备名）
	hasSystemAudio := false
	hasMicrophone := false

	// Core Audio API 模式下，音频由外部 pipe 输入，FFmpeg 不添加内置音频捕获参数
	if !c.UseCoreAudio {
		// 系统音频输入（loopback）
		if c.AudioDevice != "" && c.AudioDevice != "enabled" {
			// 使用 WASAPI loopback 或 dshow
			// 虚拟机环境中WASAPI不工作，强制降级为dshow
			if c.UseWASAPI && !c.IsVirtualMachine {
				// WASAPI loopback 捕获系统音频输出
				args = append(args,
					"-f", "wasapi",
					"-i", "audio=loopback",
				)
				hasSystemAudio = true
			} else {
				// 回退到 dshow
				sanitizedDevice := SanitizeDeviceName(c.AudioDevice)
				// 跳过无效的设备名（如 "default"），虚拟机中没有该设备
				if sanitizedDevice != "" && sanitizedDevice != "default" {
					args = append(args,
						"-f", "dshow", // DirectShow音频捕获
						"-i", fmt.Sprintf("audio=%s", sanitizedDevice),
					)
					hasSystemAudio = true
				}
			}
		}

		// 麦克风输入
		if c.MicrophoneDevice != "" && c.MicrophoneDevice != "default" && c.MicrophoneDevice != "enabled" {
			sanitizedDevice := SanitizeDeviceName(c.MicrophoneDevice)
			args = append(args,
				"-f", "dshow", // DirectShow音频捕获
				"-i", fmt.Sprintf("audio=%s", sanitizedDevice),
			)
			hasMicrophone = true
		}

		// 如果同时有系统音频和麦克风，使用 amix 滤镜混合
		if hasSystemAudio && hasMicrophone {
			args = append(args, "-filter_complex", "[0:a][1:a]amix=inputs=2:duration=longest")
		}
	}

	// 视频编码参数 - 根据编码器类型设置正确的 preset 和 质量参数
	// 修复：NVENC/AMF/QSV 等硬件编码器不支持 libx264 的 preset 值（如 faster）和 crf 参数
	args = append(args, "-c:v", c.VideoCodec)

	switch {
	case isNVENCEncoder(c.VideoCodec):
		// NVIDIA NVENC：preset 映射为 p1-p7，质量参数使用 cq（不支持 crf）
		args = append(args,
			"-preset", mapNVIDIApreset(c.Preset),
			"-rc", "vbr",
			"-cq", fmt.Sprintf("%d", c.CRF),
		)
		if c.VideoBitrate != "" {
			args = append(args,
				"-b:v", c.VideoBitrate,
				"-maxrate", c.VideoBitrate,
				"-bufsize", c.VideoBitrate,
			)
		}

	case isAMFEncoder(c.VideoCodec):
		// AMD AMF：质量参数使用 speed/balanced/quality，量化参数使用 qp_i/qp_p
		args = append(args,
			"-quality", mapAMFQuality(c.Preset),
			"-rc", "vbr_latency",
			"-qp_i", fmt.Sprintf("%d", c.CRF),
			"-qp_p", fmt.Sprintf("%d", c.CRF),
		)
		if c.VideoBitrate != "" {
			args = append(args, "-b:v", c.VideoBitrate)
		}

	case isQSVEncoder(c.VideoCodec):
		// Intel QuickSync：preset 保留原名，质量参数使用 global_quality
		args = append(args,
			"-preset", c.Preset,
			"-global_quality", fmt.Sprintf("%d", c.CRF),
			"-look_ahead", "1",
		)
		if c.VideoBitrate != "" {
			args = append(args, "-b:v", c.VideoBitrate)
		}

	default:
		// 软件编码器（libx264/libx265 等）：preset 和 crf 保持原行为不变
		args = append(args,
			"-b:v", c.VideoBitrate,
			"-preset", c.Preset,
			"-crf", fmt.Sprintf("%d", c.CRF),
		)
	}

	// 像素格式，确保兼容性
	args = append(args, "-pix_fmt", "yuv420p")

	// 分辨率缩放（如果需要）
	if c.Resolution != "" {
		args = append(args, "-s", c.Resolution)
	}

	// 音频编码参数
	if c.UseCoreAudio {
		// Core Audio 模式下，FFmpeg 不录制音频（由 Core Audio API 独立捕获），明确禁用音频输出
		args = append(args, "-an")
	} else {
		// CQ-11修复：音频编码参数 - 从配置读取采样率和声道数，不再硬编码44100/2
		sampleRate := c.AudioSampleRate
		if sampleRate <= 0 {
			sampleRate = constants.DefaultAudioSampleRate
		}
		channels := c.AudioChannels
		if channels <= 0 {
			channels = constants.DefaultAudioChannels
		}
		args = append(args,
			"-c:a", c.AudioCodec,
			"-b:a", c.AudioBitrate,
			"-ar", fmt.Sprintf("%d", sampleRate),
			"-ac", fmt.Sprintf("%d", channels),
		)
	}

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
			"-rtbufsize", "200M", // 增大实时捕获缓冲（从100M增到200M），减少高帧率掉帧
			"-probesize", "32M",  // 增大探测缓冲，提升高帧率捕获稳定性
			"-analyzeduration", "10000000", // 增大分析时长，减少高帧率丢帧
		)
		if c.WindowTitle != "" {
			// SE-01修复：清理窗口标题，防止FFmpeg命令注入
			sanitizedTitle := sanitizeWindowTitle(c.WindowTitle)
			args = append(args, "-i", fmt.Sprintf("title=%s", sanitizedTitle))
		} else {
			args = append(args, "-i", "desktop")
		}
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
			"-rtbufsize", "200M", // 增大实时捕获缓冲（从100M增到200M），减少高帧率掉帧
			"-probesize", "32M",  // 增大探测缓冲，提升高帧率捕获稳定性
			"-analyzeduration", "10000000", // 增大分析时长，减少高帧率丢帧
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
// 注意：capture/screen.go 中的 GetScreenInfo() 有相同功能，
// 但因 capture 包已导入 ffmpeg 包，此处不能导入 capture 包（会循环依赖），
// 故保留此函数作为 ffmpeg 包内部使用。
func getScreenResolution() (int, int) {
	user32 := syscall.NewLazyDLL("user32.dll")
	getSystemMetrics := user32.NewProc("GetSystemMetrics")

	// SM_CXSCREEN = 0, SM_CYSCREEN = 1
	width, _, _ := getSystemMetrics.Call(0)
	height, _, _ := getSystemMetrics.Call(1)

	return int(width), int(height)
}

// isNVENCEncoder 判断是否为 NVIDIA NVENC 硬件编码器
func isNVENCEncoder(encoder string) bool {
	switch strings.ToLower(encoder) {
	case string(EncoderNVENC), string(EncoderNVENCHEVC):
		return true
	}
	return false
}

// isAMFEncoder 判断是否为 AMD AMF 硬件编码器
func isAMFEncoder(encoder string) bool {
	switch strings.ToLower(encoder) {
	case string(EncoderAMF), string(EncoderAMFHEVC):
		return true
	}
	return false
}

// isQSVEncoder 判断是否为 Intel QuickSync 硬件编码器
func isQSVEncoder(encoder string) bool {
	switch strings.ToLower(encoder) {
	case string(EncoderQSV), string(EncoderQSVHEVC):
		return true
	}
	return false
}
