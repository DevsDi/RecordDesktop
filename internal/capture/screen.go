package capture

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"RecordDesktop/internal/ffmpeg"
)

// ScreenInfo 屏幕信息
type ScreenInfo struct {
	Width  int    // 屏幕宽度
	Height int    // 屏幕高度
	Name   string // 屏幕名称
}

// WindowInfo 窗口信息
type WindowInfo struct {
	Handle  uintptr // 窗口句柄
	Title   string  // 窗口标题
	Visible bool    // 是否可见
	X       int     // 窗口X坐标
	Y       int     // 窗口Y坐标
	Width   int     // 窗口宽度
	Height  int     // 窗口高度
}

// CaptureConfig 捕获配置
type CaptureConfig struct {
	Mode       ffmpeg.CaptureMode // 捕获模式
	Region     *Region            // 区域配置（仅区域模式）
	WindowTitle string            // 窗口标题（仅窗口模式）
	Encoder    ffmpeg.EncoderType // 编码器
	FrameRate  int                // 帧率
	BitRate    string             // 码率
	OutputPath string             // 输出路径
	Format     ffmpeg.OutputFormat // 输出格式
	Preset     string             // 编码预设
	CRF        int                // CRF质量值
	Duration   int                // 录制时长
}

// Region 捕获区域
type Region struct {
	X      int // 左上角X坐标
	Y      int // 左上角Y坐标
	Width  int // 宽度
	Height int // 高度
}

// ScreenCapture 屏幕捕获器
type ScreenCapture struct {
	command *ffmpeg.FFmpegCommand
	cmd     *exec.Cmd
}

// NewScreenCapture 创建新的屏幕捕获器
func NewScreenCapture() *ScreenCapture {
	return &ScreenCapture{
		command: ffmpeg.NewFFmpegCommand(),
	}
}

// GetScreenInfo 获取屏幕信息
func GetScreenInfo() (*ScreenInfo, error) {
	// AR-02修复：使用包级别的user32，不再重复加载DLL
	getSystemMetrics := user32.NewProc("GetSystemMetrics")

	// SM_CXSCREEN = 0, SM_CYSCREEN = 1
	width, _, _ := getSystemMetrics.Call(0)
	height, _, _ := getSystemMetrics.Call(1)

	return &ScreenInfo{
		Width:  int(width),
		Height: int(height),
		Name:   "Primary Display",
	}, nil
}

// CaptureFullScreen 全屏捕获
func (sc *ScreenCapture) CaptureFullScreen(outputPath string, config *CaptureConfig) (*ffmpeg.FFmpegCommand, error) {
	// 设置全屏捕获模式
	sc.command.SetCaptureMode(ffmpeg.CaptureFullScreen)

	// 应用配置
	sc.applyConfig(config)

	// 设置输出路径
	sc.command.SetOutputPath(outputPath)

	// 验证参数
	if err := sc.command.Validate(); err != nil {
		return nil, fmt.Errorf("参数验证失败: %w", err)
	}

	return sc.command, nil
}

// CaptureRegion 区域捕获
func (sc *ScreenCapture) CaptureRegion(region *Region, outputPath string, config *CaptureConfig) (*ffmpeg.FFmpegCommand, error) {
	if region == nil {
		return nil, fmt.Errorf("区域配置不能为空")
	}

	if region.Width <= 0 || region.Height <= 0 {
		return nil, fmt.Errorf("区域宽度和高度必须大于0")
	}

	// 验证区域是否在屏幕范围内
	screenInfo, err := GetScreenInfo()
	if err != nil {
		return nil, fmt.Errorf("获取屏幕信息失败: %w", err)
	}

	if region.X < 0 || region.Y < 0 {
		return nil, fmt.Errorf("区域坐标不能为负数")
	}

	if region.X+region.Width > screenInfo.Width || region.Y+region.Height > screenInfo.Height {
		return nil, fmt.Errorf("区域超出屏幕范围")
	}

	// 设置区域捕获参数
	sc.command.SetRegion(region.X, region.Y, region.Width, region.Height)

	// 应用配置
	sc.applyConfig(config)

	// 设置输出路径
	sc.command.SetOutputPath(outputPath)

	// 验证参数
	if err := sc.command.Validate(); err != nil {
		return nil, fmt.Errorf("参数验证失败: %w", err)
	}

	return sc.command, nil
}

// applyConfig 应用捕获配置
func (sc *ScreenCapture) applyConfig(config *CaptureConfig) {
	if config == nil {
		return
	}

	if config.Encoder != "" {
		sc.command.SetVideoEncoder(config.Encoder)
	}

	if config.FrameRate > 0 {
		sc.command.SetFrameRate(config.FrameRate)
	}

	if config.BitRate != "" {
		sc.command.SetBitRate(config.BitRate)
	}

	if config.Format != "" {
		sc.command.SetFormat(config.Format)
	}

	if config.Preset != "" {
		sc.command.SetPreset(config.Preset)
	}

	if config.CRF >= 0 {
		sc.command.SetCRF(config.CRF)
	}

	if config.Duration > 0 {
		sc.command.SetDuration(config.Duration)
	}
}

// GetCommand 获取构建的命令
func (sc *ScreenCapture) GetCommand() *ffmpeg.FFmpegCommand {
	return sc.command
}

// GetCommandLine 获取命令行字符串
func (sc *ScreenCapture) GetCommandLine() string {
	return sc.command.BuildString()
}

// Windows API 相关常量和函数

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	enumWindowsProc      = user32.NewProc("EnumWindows")
	getWindowTextW       = user32.NewProc("GetWindowTextW")
	getWindowTextLengthW = user32.NewProc("GetWindowTextLengthW")
	isWindowVisible      = user32.NewProc("IsWindowVisible")
	getWindowRect        = user32.NewProc("GetWindowRect")
)

// RECT 矩形结构
type RECT struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

// enumWindowsCallback 枚举窗口回调函数类型
type enumWindowsCallback func(hwnd uintptr, lParam uintptr) uintptr

// EnumWindows 枚举所有窗口
func EnumWindows(callback enumWindowsCallback, lParam uintptr) bool {
	ret, _, _ := enumWindowsProc.Call(
		syscall.NewCallback(callback),
		lParam,
	)
	return ret != 0
}

// GetWindowTitle 获取窗口标题
func GetWindowTitle(hwnd uintptr) string {
	length, _, _ := getWindowTextLengthW.Call(hwnd)
	if length == 0 {
		return ""
	}

	buf := make([]uint16, length+1)
	getWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), length+1)

	return syscall.UTF16ToString(buf)
}

// IsWindowVisible 检查窗口是否可见
func IsWindowVisible(hwnd uintptr) bool {
	ret, _, _ := isWindowVisible.Call(hwnd)
	return ret != 0
}

// GetWindowRect 获取窗口矩形
func GetWindowRect(hwnd uintptr) (*RECT, error) {
	var rect RECT
	ret, _, _ := getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	if ret == 0 {
		return nil, fmt.Errorf("获取窗口矩形失败")
	}
	return &rect, nil
}

// GetWindowList 获取当前可见窗口列表
func GetWindowList() ([]WindowInfo, error) {
	var windows []WindowInfo

	EnumWindows(func(hwnd uintptr, lParam uintptr) uintptr {
		// 只获取可见窗口
		if !IsWindowVisible(hwnd) {
			return 1 // 继续枚举
		}

		title := GetWindowTitle(hwnd)
		if title == "" {
			return 1 // 跳过无标题窗口
		}

		// 获取窗口位置和大小
		rect, err := GetWindowRect(hwnd)
		if err != nil {
			return 1
		}

		windowInfo := WindowInfo{
			Handle:  hwnd,
			Title:   title,
			Visible: true,
			X:       int(rect.Left),
			Y:       int(rect.Top),
			Width:   int(rect.Right - rect.Left),
			Height:  int(rect.Bottom - rect.Top),
		}

		windows = append(windows, windowInfo)
		return 1 // 继续枚举
	}, 0)

	if len(windows) == 0 {
		return nil, fmt.Errorf("未找到可见窗口")
	}

	return windows, nil
}

// FindWindowByTitle 根据标题查找窗口
func FindWindowByTitle(title string) (*WindowInfo, error) {
	windows, err := GetWindowList()
	if err != nil {
		return nil, err
	}

	// 精确匹配
	for _, w := range windows {
		if w.Title == title {
			return &w, nil
		}
	}

	// 模糊匹配
	for _, w := range windows {
		if contains(w.Title, title) {
			return &w, nil
		}
	}

	return nil, fmt.Errorf("未找到标题包含 '%s' 的窗口", title)
}

// contains 检查字符串是否包含子串（不区分大小写）
// 使用标准库实现，避免原自定义函数的以下缺陷：
// 1. 只检查首字母大小写变体，对中文等非 ASCII 字符不正确
// 2. 递归实现会导致长字符串栈溢出
func contains(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// CaptureWindow 捕获指定窗口
func (sc *ScreenCapture) CaptureWindow(windowTitle string, outputPath string, config *CaptureConfig) (*ffmpeg.FFmpegCommand, error) {
	if windowTitle == "" {
		return nil, fmt.Errorf("窗口标题不能为空")
	}

	// 查找窗口是否存在
	window, err := FindWindowByTitle(windowTitle)
	if err != nil {
		return nil, fmt.Errorf("查找窗口失败: %w", err)
	}

	// 设置窗口捕获参数
	sc.command.SetWindowTitle(window.Title)

	// 应用配置
	sc.applyConfig(config)

	// 设置输出路径
	sc.command.SetOutputPath(outputPath)

	// 验证参数
	if err := sc.command.Validate(); err != nil {
		return nil, fmt.Errorf("参数验证失败: %w", err)
	}

	return sc.command, nil
}

// CQ-04修复：GetDisplayInfo 和 parseDisplayInfo 已删除（未被调用的死代码）
// 屏幕枚举由 device.go 的 DeviceEnumerator.EnumerateAll() 处理

// DefaultConfig 默认捕获配置
func DefaultConfig() *CaptureConfig {
	return &CaptureConfig{
		Mode:      ffmpeg.CaptureFullScreen,
		Encoder:   ffmpeg.EncoderH264,
		FrameRate: 30,
		BitRate:   "3000k",
		Format:    ffmpeg.FormatMP4,
		Preset:    "medium",
		CRF:       23,
	}
}

// HighQualityConfig 高质量配置
func HighQualityConfig() *CaptureConfig {
	return &CaptureConfig{
		Mode:      ffmpeg.CaptureFullScreen,
		Encoder:   ffmpeg.EncoderH264,
		FrameRate: 60,
		BitRate:   "8000k",
		Format:    ffmpeg.FormatMP4,
		Preset:    "slow",
		CRF:       18,
	}
}

// LowLatencyConfig 低延迟配置
func LowLatencyConfig() *CaptureConfig {
	return &CaptureConfig{
		Mode:      ffmpeg.CaptureFullScreen,
		Encoder:   ffmpeg.EncoderH264,
		FrameRate: 30,
		BitRate:   "2000k",
		Format:    ffmpeg.FormatMP4,
		Preset:    "ultrafast",
		CRF:       28,
	}
}
