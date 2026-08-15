package ffmpeg

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
)

// EncoderInfo 编码器信息
type EncoderInfo struct {
	Name        string `json:"name"`        // 编码器名称
	DisplayName string `json:"displayName"` // 显示名称
	Type        string `json:"type"`        // 类型：video/audio
	Codec       string `json:"codec"`       // 编码格式
	Available   bool   `json:"available"`   // 是否可用
	Hardware    bool   `json:"hardware"`    // 是否为硬件编码器
	Description string `json:"description"` // 描述信息
}

// Detector 编码器检测服务
type Detector struct {
	mu              sync.RWMutex
	cachedEncoders  []EncoderInfo  // 缓存的编码器列表
	cacheValid      bool           // 缓存是否有效
	ffmpegPath      string         // ffmpeg可执行文件路径
}

// NewDetector 创建编码器检测服务实例
func NewDetector() *Detector {
	return &Detector{
		ffmpegPath: "ffmpeg",
	}
}

// SetFFmpegPath 设置ffmpeg可执行文件路径
// 对路径进行安全验证：清理路径、检查文件存在性
// SE-04修复：验证失败时返回明确的error，不再静默忽略
func (d *Detector) SetFFmpegPath(path string) error {
	// 清理路径，防止路径遍历攻击
	cleanPath := filepath.Clean(path)

	// 如果是绝对路径或包含路径分隔符，验证文件存在性
	// 纯命令名（如 "ffmpeg"）依赖 PATH 查找，不做文件存在性检查
	if filepath.IsAbs(cleanPath) || strings.ContainsAny(cleanPath, `\/`) {
		info, err := os.Stat(cleanPath)
		if err != nil {
			return fmt.Errorf("FFmpeg路径无效或无法访问: %s, 错误: %w", cleanPath, err)
		}
		// 确保是文件而非目录
		if info.IsDir() {
			return fmt.Errorf("FFmpeg路径指向目录而非文件: %s", cleanPath)
		}
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	d.ffmpegPath = cleanPath
	d.cacheValid = false // 路径变更，清除缓存
	return nil
}

// GetAvailableEncoders 获取所有可用的编码器列表
func (d *Detector) GetAvailableEncoders() ([]EncoderInfo, error) {
	d.mu.RLock()
	if d.cacheValid {
		encoders := d.cachedEncoders
		d.mu.RUnlock()
		return encoders, nil
	}
	d.mu.RUnlock()

	// 缓存无效，重新检测
	d.mu.Lock()
	defer d.mu.Unlock()

	// 双重检查，防止并发重复检测
	if d.cacheValid {
		return d.cachedEncoders, nil
	}

	encoders, err := d.detectEncoders()
	if err != nil {
		return nil, fmt.Errorf("检测编码器失败: %w", err)
	}

	d.cachedEncoders = encoders
	d.cacheValid = true
	return encoders, nil
}

// detectEncoders 执行实际的编码器检测
func (d *Detector) detectEncoders() ([]EncoderInfo, error) {
	// 运行 ffmpeg -encoders 获取编码器列表
	cmd := exec.Command(d.ffmpegPath, "-encoders")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("执行ffmpeg失败: %s, 错误: %s", err.Error(), stderr.String())
	}

	output := stdout.String()
	encoders := d.parseEncoderOutput(output)

	// 添加Windows平台特定的硬件编码器检测
	if runtime.GOOS == "windows" {
		detectWindowsHardwareEncoders(&encoders)
	}

	return encoders, nil
}

// parseEncoderOutput 解析ffmpeg -encoders的输出
func (d *Detector) parseEncoderOutput(output string) []EncoderInfo {
	var encoders []EncoderInfo
	lines := strings.Split(output, "\n")

	// 定义我们关心的编码器
	targetVideoEncoders := map[string]EncoderInfo{
		"libx264":    {Name: "libx264", DisplayName: "H.264 (软件)", Type: "video", Codec: "h264", Hardware: false, Description: "通用H.264软件编码器，兼容性最好"},
		"libx265":    {Name: "libx265", DisplayName: "H.265/HEVC (软件)", Type: "video", Codec: "h265", Hardware: false, Description: "H.265软件编码器，压缩率更高"},
		"h264_nvenc": {Name: "h264_nvenc", DisplayName: "H.264 (NVIDIA)", Type: "video", Codec: "h264", Hardware: true, Description: "NVIDIA GPU硬件编码，速度快"},
		"hevc_nvenc": {Name: "hevc_nvenc", DisplayName: "H.265 (NVIDIA)", Type: "video", Codec: "h265", Hardware: true, Description: "NVIDIA GPU H.265硬件编码"},
		"h264_qsv":   {Name: "h264_qsv", DisplayName: "H.264 (Intel QSV)", Type: "video", Codec: "h264", Hardware: true, Description: "Intel核显硬件编码"},
		"hevc_qsv":   {Name: "hevc_qsv", DisplayName: "H.265 (Intel QSV)", Type: "video", Codec: "h265", Hardware: true, Description: "Intel核显H.265硬件编码"},
		"h264_amf":   {Name: "h264_amf", DisplayName: "H.264 (AMD)", Type: "video", Codec: "h264", Hardware: true, Description: "AMD GPU硬件编码"},
		"hevc_amf":   {Name: "hevc_amf", DisplayName: "H.265 (AMD)", Type: "video", Codec: "h265", Hardware: true, Description: "AMD GPU H.265硬件编码"},
		"vp8":        {Name: "vp8", DisplayName: "VP8", Type: "video", Codec: "vp8", Hardware: false, Description: "VP8视频编码"},
		"vp9":        {Name: "vp9", DisplayName: "VP9", Type: "video", Codec: "vp9", Hardware: false, Description: "VP9视频编码"},
		"libvpx":     {Name: "libvpx", DisplayName: "VP8 (libvpx)", Type: "video", Codec: "vp8", Hardware: false, Description: "VP8 libvpx编码器"},
		"libvpx-vp9": {Name: "libvpx-vp9", DisplayName: "VP9 (libvpx)", Type: "video", Codec: "vp9", Hardware: false, Description: "VP9 libvpx编码器"},
		"png":        {Name: "png", DisplayName: "PNG (无损)", Type: "video", Codec: "png", Hardware: false, Description: "PNG无损图像编码，用于截图"},
		"mjpeg":      {Name: "mjpeg", DisplayName: "MJPEG", Type: "video", Codec: "mjpeg", Hardware: false, Description: "MJPEG图像编码"},
	}

	targetAudioEncoders := map[string]EncoderInfo{
		"aac":       {Name: "aac", DisplayName: "AAC", Type: "audio", Codec: "aac", Hardware: false, Description: "AAC音频编码，通用性好"},
		"libmp3lame": {Name: "libmp3lame", DisplayName: "MP3", Type: "audio", Codec: "mp3", Hardware: false, Description: "MP3音频编码"},
		"libopus":    {Name: "libopus", DisplayName: "Opus", Type: "audio", Codec: "opus", Hardware: false, Description: "Opus音频编码，低延迟"},
		"libvorbis":  {Name: "libvorbis", DisplayName: "Vorbis", Type: "audio", Codec: "vorbis", Hardware: false, Description: "Vorbis音频编码"},
		"flac":       {Name: "flac", DisplayName: "FLAC (无损)", Type: "audio", Codec: "flac", Hardware: false, Description: "FLAC无损音频编码"},
		"pcm_s16le":  {Name: "pcm_s16le", DisplayName: "PCM 16bit", Type: "audio", Codec: "pcm", Hardware: false, Description: "PCM无压缩音频"},
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 跳过标题行和空行
		if line == "" || strings.HasPrefix(line, "----") || strings.HasPrefix(line, "File") || strings.HasPrefix(line, "V.....") || strings.HasPrefix(line, "A.....") {
			continue
		}

		// 解析编码器行：格式为 " V..... libx264 ..."
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		encoderName := parts[1]

		// 检查是否为我们关注的视频编码器
		if info, ok := targetVideoEncoders[encoderName]; ok {
			info.Available = true
			encoders = append(encoders, info)
			delete(targetVideoEncoders, encoderName)
		}

		// 检查是否为我们关注的音频编码器
		if info, ok := targetAudioEncoders[encoderName]; ok {
			info.Available = true
			encoders = append(encoders, info)
			delete(targetAudioEncoders, encoderName)
		}
	}

	// 将未检测到的编码器标记为不可用
	for _, info := range targetVideoEncoders {
		info.Available = false
		encoders = append(encoders, info)
	}
	for _, info := range targetAudioEncoders {
		info.Available = false
		encoders = append(encoders, info)
	}

	return encoders
}

// detectWindowsHardwareEncoders 检测Windows平台特定的硬件编码器
// 修复 BUG-03：正确处理仅NVIDIA系统（无Intel/AMD GPU）
// 硬件编码器默认标记为不可用，只有检测到对应GPU时才标记为可用
func detectWindowsHardwareEncoders(encoders *[]EncoderInfo) {
	// 检测GPU信息，用于判断硬件编码器可用性
	gpuInfo := strings.ToLower(detectGPUInfo())

	// 先将所有硬件编码器默认标记为不可用
	// 硬件编码器在 ffmpeg -encoders 输出中总会显示，但不代表当前系统有对应GPU
	for i, enc := range *encoders {
		if enc.Hardware {
			(*encoders)[i].Available = false
		}
	}

	// 根据实际GPU检测结果标记编码器可用性
	for i, enc := range *encoders {
		if enc.Hardware {
			switch {
			case strings.Contains(enc.Name, "nvenc") && strings.Contains(gpuInfo, "nvidia"):
				// 检测到NVIDIA GPU，启用nvenc编码器
				(*encoders)[i].Available = true
				(*encoders)[i].Description += " [已检测到NVIDIA GPU]"
			case strings.Contains(enc.Name, "qsv") && strings.Contains(gpuInfo, "intel"):
				// 检测到Intel GPU，启用QSV编码器
				(*encoders)[i].Available = true
				(*encoders)[i].Description += " [已检测到Intel GPU]"
			case strings.Contains(enc.Name, "amf") && strings.Contains(gpuInfo, "amd"):
				// 检测到AMD GPU，启用AMF编码器
				(*encoders)[i].Available = true
				(*encoders)[i].Description += " [已检测到AMD GPU]"
			default:
				// 未检测到对应GPU，标记为不可用并提示
				(*encoders)[i].Description += " [未检测到对应GPU]"
			}
		}
	}
}

// detectGPUInfo 检测GPU信息
func detectGPUInfo() string {
	if runtime.GOOS != "windows" {
		return ""
	}

	// 使用wmic检测GPU
	cmd := exec.Command("wmic", "path", "win32_videocontroller", "get", "name")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return ""
	}
	return stdout.String()
}

// TestEncoder 测试指定编码器是否可用
// 返回 true 表示可用，error 包含错误信息
func (d *Detector) TestEncoder(encoderName string) (bool, error) {
	d.mu.RLock()
	ffmpegPath := d.ffmpegPath
	d.mu.RUnlock()

	// 构造测试命令：使用编码器编码一段空白内容
	var cmd *exec.Cmd
	switch {
	case strings.Contains(encoderName, "nvenc"):
		// NVIDIA编码器测试需要GPU支持
		cmd = exec.Command(ffmpegPath, "-f", "lavfi", "-i", "color=c=black:s=320x240:d=0.1",
			"-c:v", encoderName, "-f", "null", "-")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	case strings.Contains(encoderName, "qsv"):
		// Intel QSV测试
		cmd = exec.Command(ffmpegPath, "-f", "lavfi", "-i", "color=c=black:s=320x240:d=0.1",
			"-c:v", encoderName, "-f", "null", "-")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	case strings.Contains(encoderName, "amf"):
		// AMD AMF测试
		cmd = exec.Command(ffmpegPath, "-f", "lavfi", "-i", "color=c=black:s=320x240:d=0.1",
			"-c:v", encoderName, "-f", "null", "-")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	case strings.HasPrefix(encoderName, "lib") || encoderName == "aac" || encoderName == "flac":
		// 软件编码器测试
		cmd = exec.Command(ffmpegPath, "-f", "lavfi", "-i", "color=c=black:s=320x240:d=0.1",
			"-c:v", encoderName, "-f", "null", "-")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	default:
		// 通用音频编码器测试
		cmd = exec.Command(ffmpegPath, "-f", "lavfi", "-i", "anullsrc=r=44100:cl=stereo:d=0.1",
			"-c:a", encoderName, "-f", "null", "-")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return false, fmt.Errorf("编码器 %s 测试失败: %s", encoderName, stderr.String())
	}

	return true, nil
}

// GetRecommendedEncoder 获取推荐的编码器
// 根据系统环境自动推荐最佳编码器
func (d *Detector) GetRecommendedEncoder() (*EncoderInfo, error) {
	encoders, err := d.GetAvailableEncoders()
	if err != nil {
		return nil, err
	}

	// 推荐优先级：
	// 1. NVIDIA NVENC (硬件加速，性能最好)
	// 2. Intel QSV (核显加速)
	// 3. AMD AMF
	// 4. libx264 (软件编码，兼容性最好)

	priorityOrder := []string{"h264_nvenc", "hevc_nvenc", "h264_qsv", "hevc_qsv", "h264_amf", "hevc_amf", "libx264", "libx265"}

	for _, preferred := range priorityOrder {
		for _, enc := range encoders {
			if enc.Name == preferred && enc.Available && enc.Type == "video" {
				encoder := enc
				return &encoder, nil
			}
		}
	}

	// 如果没有找到推荐编码器，返回第一个可用的视频编码器
	for _, enc := range encoders {
		if enc.Available && enc.Type == "video" {
			encoder := enc
			return &encoder, nil
		}
	}

	return nil, fmt.Errorf("未找到可用的视频编码器，请确认ffmpeg已正确安装")
}

// IsVirtualMachine 检测是否运行在虚拟机中
// 通过GPU信息判断：VMware/VirtualBox/Hyper-V等虚拟化平台的GPU驱动通常包含特定关键字
func (d *Detector) IsVirtualMachine() bool {
	gpuInfo := detectGPUInfo()
	gpuLower := strings.ToLower(gpuInfo)

	vmKeywords := []string{
		"vmware", "virtualbox", "vbox", "hyper-v", "virtual",
		"microsoft basic display", "microsoft remote display",
	}

	for _, keyword := range vmKeywords {
		if strings.Contains(gpuLower, keyword) {
			return true
		}
	}
	return false
}

// ClearCache 清除编码器缓存，强制重新检测
func (d *Detector) ClearCache() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cacheValid = false
	d.cachedEncoders = nil
}
