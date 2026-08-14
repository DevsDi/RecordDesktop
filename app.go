package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"

	"RecordDesktop/internal/capture"
	"RecordDesktop/internal/constants"
	"RecordDesktop/internal/ffmpeg"
	"RecordDesktop/internal/hotkey"
	"RecordDesktop/internal/recording"
	"RecordDesktop/internal/settings"

	"github.com/getlantern/systray"
	"github.com/lxn/win"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// HotkeyErrorInfo 热键注册错误信息（E-05修复：支持前端查询启动时热键注册失败状态）
type HotkeyErrorInfo struct {
	Action string `json:"action"` // 热键动作名称（如 "startStop"）
	Hotkey string `json:"hotkey"` // 热键字符串（如 "F9"）
	Error  string `json:"error"`  // 错误描述信息
}

// RecordingRequest 录制请求参数（前端传递设备选择和录制参数）
type RecordingRequest struct {
	FPS            int    `json:"fps"`            // 帧率
	Format         string `json:"format"`         // 输出格式 (mp4, mkv)
	ScreenDevice   string `json:"screenDevice"`   // 屏幕设备标识
	AudioInput     string `json:"audioInput"`     // 音频输入设备名称（麦克风）
	AudioOutput    string `json:"audioOutput"`    // 音频输出设备名称（系统音频/loopback）
	CaptureMode    string `json:"captureMode"`    // 捕获模式：fullscreen/window
	WindowTitle    string `json:"windowTitle"`    // 窗口标题（窗口模式）
}

// HealthCheckResponse 健康检查响应
type HealthCheckResponse struct {
	Status       string `json:"status"`       // 状态：healthy/degraded/unhealthy
	FFmpegOK     bool   `json:"ffmpegOk"`     // FFmpeg是否可用
	DiskSpaceMB  uint64 `json:"diskSpaceMb"`  // 磁盘可用空间(MB)
	RecordingState string `json:"recordingState"` // 录制状态
	Error        string `json:"error,omitempty"` // 错误信息
}

// App 应用主结构体，包含所有服务
type App struct {
	ctx              context.Context
	settingsManager  *settings.Manager              // 设置管理器
	hotkeyManager    *hotkey.Manager                // 热键管理器
	ffmpegDetector   *ffmpeg.Detector               // 编码器检测服务
	recordingSvc     *recording.RecordingEventService // 录制服务
	deviceEnumerator *capture.DeviceEnumerator      // 设备枚举器（P6）
	hotkeyErrors     []HotkeyErrorInfo              // E-05: 热键注册失败记录（启动时暂存，前端查询后清除）
	trayIcon         []byte                         // 系统托盘图标数据
}

// NewApp 创建应用实例，初始化所有服务
// 参数 trayIcon 为嵌入的系统托盘图标数据
func NewApp(trayIcon []byte) (*App, error) {
	// 初始化设置管理器
	settingsManager, err := settings.NewManager("RecordDesktop")
	if err != nil {
		return nil, fmt.Errorf("初始化设置管理器失败: %w", err)
	}

	// 初始化热键管理器
	hotkeyManager := hotkey.NewManager()

	// 初始化编码器检测服务
	ffmpegDetector := ffmpeg.NewDetector()

	// 初始化设备枚举器（P6）
	deviceEnumerator := capture.NewDeviceEnumerator()

	// 初始化录制服务（默认输出到用户视频目录下的RecordDesktop子目录）
	// M7修复：处理 filepath.Abs 错误，使用 os.UserHomeDir 作为备选
	homeDir, err := filepath.Abs(".")
	if err != nil {
		log.Printf("[应用] 获取当前目录失败: %v，使用用户主目录作为备选", err)
		homeDir, err = os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("获取用户主目录失败: %w", err)
		}
	}
	outputDir := filepath.Join(homeDir, "recordings")
	recordingSvc := recording.NewRecordingEventService(outputDir)

	app := &App{
		settingsManager:  settingsManager,
		hotkeyManager:    hotkeyManager,
		ffmpegDetector:   ffmpegDetector,
		recordingSvc:     recordingSvc,
		deviceEnumerator: deviceEnumerator,
		trayIcon:         trayIcon,
	}

	return app, nil
}

// startup 应用启动时调用，初始化热键等
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 设置录制服务的Wails上下文（用于事件推送）
	a.recordingSvc.SetContext(ctx)

	// 设置热键处理函数
	a.hotkeyManager.SetHandler(a.handleHotkeyAction)

	// 从设置中加载热键配置并注册
	a.loadAndRegisterHotkeys()

	// 启动热键管理器
	if err := a.hotkeyManager.Start(); err != nil {
		log.Printf("[应用] 启动热键管理器失败: %v", err)
	} else {
		log.Println("[应用] 热键管理器已启动")
	}

	// 禁用最大化按钮
	a.disableMaximizeButton()

	log.Println("[应用] 应用已启动")

	// 设置系统托盘
	a.setupSystemTray()
}

// disableMaximizeButton 禁用窗口最大化按钮
// 通过 Windows API 移除窗口的 WS_MAXIMIZEBOX 样式
func (a *App) disableMaximizeButton() {
	// 获取窗口句柄（通过窗口标题查找）
	hwnd := win.FindWindow(nil, syscall.StringToUTF16Ptr("RecordDesktop"))
	if hwnd == 0 {
		log.Println("[窗口] 未找到窗口，跳过禁用最大化按钮")
		return
	}

	// 获取当前窗口样式
	GWL_STYLE := -16
	WS_MAXIMIZEBOX := 0x00010000
	currentStyle := win.GetWindowLong(hwnd, int32(GWL_STYLE))

	// 移除最大化按钮样式
	newStyle := currentStyle &^ int32(WS_MAXIMIZEBOX)
	win.SetWindowLong(hwnd, int32(GWL_STYLE), newStyle)

	log.Println("[窗口] 已禁用最大化按钮")
}

// shutdown 应用关闭时调用，清理资源
func (a *App) shutdown(ctx context.Context) {
	// 检查是否有正在进行的录制，如果有则先停止，避免FFmpeg成为僵尸进程
	state := a.recordingSvc.GetState()
	if state == recording.StateRecording || state == recording.StatePaused {
		log.Println("[应用] 检测到录制进行中，正在停止录制...")
		if _, err := a.recordingSvc.StopRecording(); err != nil {
			log.Printf("[应用] 关闭时停止录制失败: %v", err)
		} else {
			log.Println("[应用] 录制已停止")
		}
	}

	// 停止热键管理器
	a.hotkeyManager.Stop()
	log.Println("[应用] 应用已关闭")
}

// beforeClose 窗口关闭按钮回调，最小化到系统托盘而非退出程序
// 返回 true 阻止默认关闭行为（不退出），返回 false 允许关闭
func (a *App) beforeClose(ctx context.Context) bool {
	// 隐藏窗口而不是关闭
	wailsRuntime.WindowHide(ctx)
	log.Println("[应用] 窗口已最小化到系统托盘")
	return true // 返回 true 阻止应用退出
}

// setupSystemTray 设置系统托盘图标和菜单
// 使用 getlantern/systray 库实现系统托盘功能
func (a *App) setupSystemTray() {
	if len(a.trayIcon) == 0 {
		log.Println("[系统托盘] 未找到图标数据，跳过系统托盘设置")
		return
	}

	// 在新 goroutine 中运行 systray（因为 systray.Run 会阻塞）
	go func() {
		systray.Run(func() {
			// onReady - 初始化托盘图标和菜单
			systray.SetIcon(a.trayIcon)
			systray.SetTitle("RecordDesktop")
			systray.SetTooltip("RecordDesktop 录屏工具")

			// 添加菜单项
			mShow := systray.AddMenuItem("显示窗口", "显示主窗口")
			systray.AddSeparator()
			mQuit := systray.AddMenuItem("退出程序", "退出 RecordDesktop")

			// 处理菜单事件
			go func() {
				for {
					select {
					case <-mShow.ClickedCh:
						// 显示窗口
						wailsRuntime.WindowShow(a.ctx)
					case <-mQuit.ClickedCh:
						// 退出前停止录制
						state := a.recordingSvc.GetState()
						if state == recording.StateRecording || state == recording.StatePaused {
							log.Println("[系统托盘] 检测到录制进行中，正在停止录制...")
							if _, err := a.recordingSvc.StopRecording(); err != nil {
								log.Printf("[系统托盘] 停止录制失败: %v", err)
							}
						}
						// 退出应用
						systray.Quit()
						wailsRuntime.Quit(a.ctx)
						return
					}
				}
			}()
		}, func() {
			// onExit - 清理资源
			log.Println("[系统托盘] 托盘已退出")
		})
	}()

	log.Println("[系统托盘] 系统托盘已设置")
}

// unregisterAllHotkeys 注销所有已注册的热键
func (a *App) unregisterAllHotkeys() {
	a.hotkeyManager.UnregisterHotkey(hotkey.ActionStartStop)
	a.hotkeyManager.UnregisterHotkey(hotkey.ActionPauseResume)
	a.hotkeyManager.UnregisterHotkey(hotkey.ActionScreenshot)
	a.hotkeyManager.UnregisterHotkey(hotkey.ActionTogglePanel)
}

// loadAndRegisterHotkeys 从设置中加载热键配置并注册
// P20: 热键注册失败时，通过事件通知前端显示友好提示
// E-05: 同时存储错误到 hotkeyErrors，供前端启动后查询（解决事件丢失问题）
func (a *App) loadAndRegisterHotkeys() {
	hotkeySettings := a.settingsManager.GetHotkeySettings()

	// 清空之前的错误记录
	a.hotkeyErrors = nil

	// 注册开始/停止录制热键
	if hotkeySettings.StartStop != "" {
		if err := a.hotkeyManager.RegisterHotkey(hotkeySettings.StartStop, hotkey.ActionStartStop, nil); err != nil {
			log.Printf("[热键] 注册开始/停止热键失败: %v", err)
			// E-05: 存储错误记录，供前端查询
			a.hotkeyErrors = append(a.hotkeyErrors, HotkeyErrorInfo{
				Action: string(hotkey.ActionStartStop),
				Hotkey: hotkeySettings.StartStop,
				Error:  fmt.Sprintf("注册热键 %s 失败: %v", hotkeySettings.StartStop, err),
			})
			// P20: 通过事件通知前端热键注册失败
			a.recordingSvc.EmitHotkeyError(
				string(hotkey.ActionStartStop),
				hotkeySettings.StartStop,
				fmt.Sprintf("注册热键 %s 失败: %v", hotkeySettings.StartStop, err),
			)
		}
	}

	// 注册暂停/恢复录制热键
	if hotkeySettings.PauseResume != "" {
		if err := a.hotkeyManager.RegisterHotkey(hotkeySettings.PauseResume, hotkey.ActionPauseResume, nil); err != nil {
			log.Printf("[热键] 注册暂停/恢复热键失败: %v", err)
			a.hotkeyErrors = append(a.hotkeyErrors, HotkeyErrorInfo{
				Action: string(hotkey.ActionPauseResume),
				Hotkey: hotkeySettings.PauseResume,
				Error:  fmt.Sprintf("注册热键 %s 失败: %v", hotkeySettings.PauseResume, err),
			})
			a.recordingSvc.EmitHotkeyError(
				string(hotkey.ActionPauseResume),
				hotkeySettings.PauseResume,
				fmt.Sprintf("注册热键 %s 失败: %v", hotkeySettings.PauseResume, err),
			)
		}
	}

	// 注册截图热键
	if hotkeySettings.Screenshot != "" {
		if err := a.hotkeyManager.RegisterHotkey(hotkeySettings.Screenshot, hotkey.ActionScreenshot, nil); err != nil {
			log.Printf("[热键] 注册截图热键失败: %v", err)
			a.hotkeyErrors = append(a.hotkeyErrors, HotkeyErrorInfo{
				Action: string(hotkey.ActionScreenshot),
				Hotkey: hotkeySettings.Screenshot,
				Error:  fmt.Sprintf("注册热键 %s 失败: %v", hotkeySettings.Screenshot, err),
			})
			a.recordingSvc.EmitHotkeyError(
				string(hotkey.ActionScreenshot),
				hotkeySettings.Screenshot,
				fmt.Sprintf("注册热键 %s 失败: %v", hotkeySettings.Screenshot, err),
			)
		}
	}

	// 注册显示/隐藏面板热键
	if hotkeySettings.TogglePanel != "" {
		if err := a.hotkeyManager.RegisterHotkey(hotkeySettings.TogglePanel, hotkey.ActionTogglePanel, nil); err != nil {
			log.Printf("[热键] 注册面板热键失败: %v", err)
			a.hotkeyErrors = append(a.hotkeyErrors, HotkeyErrorInfo{
				Action: string(hotkey.ActionTogglePanel),
				Hotkey: hotkeySettings.TogglePanel,
				Error:  fmt.Sprintf("注册热键 %s 失败: %v", hotkeySettings.TogglePanel, err),
			})
			a.recordingSvc.EmitHotkeyError(
				string(hotkey.ActionTogglePanel),
				hotkeySettings.TogglePanel,
				fmt.Sprintf("注册热键 %s 失败: %v", hotkeySettings.TogglePanel, err),
			)
		}
	}
}

// handleHotkeyAction 处理热键动作
func (a *App) handleHotkeyAction(action hotkey.HotkeyAction) {
	log.Printf("[热键] 触发热键动作: %s", action)

	switch action {
	case hotkey.ActionStartStop:
		log.Println("[热键] 执行: 开始/停止录制")
		// 根据当前状态决定是开始还是停止录制
		state := a.recordingSvc.GetState()
		if state == recording.StateIdle {
			// 开始录制（使用设置中的默认配置，不指定设备使用默认设备）
			recordingSettings := a.settingsManager.GetRecordingSettings()
			outputSettings := a.settingsManager.GetOutputSettings()
			format := constants.DefaultFormat
			if outputSettings.Format != "" {
				format = outputSettings.Format
			}
			fps := recordingSettings.FrameRate
			if fps <= 0 {
				fps = constants.DefaultFPS
			}
			req := RecordingRequest{
				FPS:         fps,
				Format:      format,
				CaptureMode: recordingSettings.Mode,
			}
			if err := a.StartRecording(req); err != nil {
				log.Printf("[录制] 开始录制失败: %v", err)
			}
		} else {
			// 停止录制
			if _, err := a.StopRecording(); err != nil {
				log.Printf("[录制] 停止录制失败: %v", err)
			}
		}
	case hotkey.ActionPauseResume:
		log.Println("[热键] 执行: 暂停/恢复录制")
		// 根据当前状态决定是暂停还是恢复录制
		state := a.recordingSvc.GetState()
		if state == recording.StateRecording {
			if err := a.PauseRecording(); err != nil {
				log.Printf("[录制] 暂停录制失败: %v", err)
			}
		} else if state == recording.StatePaused {
			if err := a.ResumeRecording(); err != nil {
				log.Printf("[录制] 恢复录制失败: %v", err)
			}
		}
	case hotkey.ActionScreenshot:
		log.Println("[热键] 执行: 截图")
		// TODO: 调用截图服务
	case hotkey.ActionTogglePanel:
		log.Println("[热键] 执行: 显示/隐藏面板")
		// TODO: 通知前端切换面板显示
	}
}

// ============================================================
// 设置管理相关API - 供前端调用
// ============================================================

// GetSettings 获取所有设置
func (a *App) GetSettings() (*settings.AppSettings, error) {
	return a.settingsManager.GetSettings()
}

// UpdateSettings 更新所有设置
func (a *App) UpdateSettings(newSettings *settings.AppSettings) error {
	return a.settingsManager.UpdateSettings(newSettings)
}

// GetRecordingSettings 获取录制设置
func (a *App) GetRecordingSettings() settings.RecordingSettings {
	return a.settingsManager.GetRecordingSettings()
}

// UpdateRecordingSettings 更新录制设置
func (a *App) UpdateRecordingSettings(recording settings.RecordingSettings) error {
	return a.settingsManager.UpdateRecordingSettings(recording)
}

// GetAudioSettings 获取音频设置
func (a *App) GetAudioSettings() settings.AudioSettings {
	return a.settingsManager.GetAudioSettings()
}

// UpdateAudioSettings 更新音频设置
func (a *App) UpdateAudioSettings(audio settings.AudioSettings) error {
	return a.settingsManager.UpdateAudioSettings(audio)
}

// GetVideoSettings 获取视频设置
func (a *App) GetVideoSettings() settings.VideoSettings {
	return a.settingsManager.GetVideoSettings()
}

// UpdateVideoSettings 更新视频设置
func (a *App) UpdateVideoSettings(video settings.VideoSettings) error {
	return a.settingsManager.UpdateVideoSettings(video)
}

// GetHotkeySettings 获取热键设置
func (a *App) GetHotkeySettings() settings.HotkeySettings {
	return a.settingsManager.GetHotkeySettings()
}

// UpdateHotkeySettings 更新热键设置（会自动重新注册热键）
func (a *App) UpdateHotkeySettings(hotkeySettings settings.HotkeySettings) error {
	// 先注销所有热键
	a.unregisterAllHotkeys()

	// 更新设置
	if err := a.settingsManager.UpdateHotkeySettings(hotkeySettings); err != nil {
		return err
	}

	// 重新注册热键
	a.loadAndRegisterHotkeys()

	return nil
}

// GetGeneralSettings 获取通用设置
func (a *App) GetGeneralSettings() settings.GeneralSettings {
	return a.settingsManager.GetGeneralSettings()
}

// UpdateGeneralSettings 更新通用设置
func (a *App) UpdateGeneralSettings(general settings.GeneralSettings) error {
	return a.settingsManager.UpdateGeneralSettings(general)
}

// GetOutputSettings 获取输出设置
func (a *App) GetOutputSettings() settings.OutputSettings {
	return a.settingsManager.GetOutputSettings()
}

// UpdateOutputSettings 更新输出设置
func (a *App) UpdateOutputSettings(output settings.OutputSettings) error {
	return a.settingsManager.UpdateOutputSettings(output)
}

// ResetSettingsToDefault 恢复默认设置
func (a *App) ResetSettingsToDefault() error {
	// 先注销所有热键
	a.unregisterAllHotkeys()

	// 恢复默认设置
	if err := a.settingsManager.ResetToDefault(); err != nil {
		return err
	}

	// 重新注册热键
	a.loadAndRegisterHotkeys()

	return nil
}

// GetSettingsJSON 获取设置的JSON字符串
func (a *App) GetSettingsJSON() (string, error) {
	return a.settingsManager.GetSettingsJSON()
}

// UpdateSettingsFromJSON 从JSON字符串更新设置
func (a *App) UpdateSettingsFromJSON(jsonStr string) error {
	// 先注销所有热键
	a.unregisterAllHotkeys()

	// 更新设置
	if err := a.settingsManager.UpdateSettingsFromJSON(jsonStr); err != nil {
		return err
	}

	// 重新注册热键
	a.loadAndRegisterHotkeys()

	return nil
}

// ============================================================
// 编码器检测相关API - 供前端调用
// ============================================================

// GetAvailableEncoders 获取所有可用的编码器
func (a *App) GetAvailableEncoders() ([]ffmpeg.EncoderInfo, error) {
	return a.ffmpegDetector.GetAvailableEncoders()
}

// TestEncoder 测试指定编码器是否可用
func (a *App) TestEncoder(encoderName string) (bool, error) {
	return a.ffmpegDetector.TestEncoder(encoderName)
}

// GetRecommendedEncoder 获取推荐的编码器
func (a *App) GetRecommendedEncoder() (*ffmpeg.EncoderInfo, error) {
	return a.ffmpegDetector.GetRecommendedEncoder()
}

// ClearEncoderCache 清除编码器缓存
func (a *App) ClearEncoderCache() {
	a.ffmpegDetector.ClearCache()
}

// MapFrontendEncoder 将前端编码器名称映射为后端 FFmpeg 编码器名称（P14）
// 前端使用简短名称（如 h264），后端使用 FFmpeg 实际编码器名称（如 libx264）
// 参数:
//   - frontendName: 前端编码器名称
//
// 返回: 后端 FFmpeg 编码器名称
func (a *App) MapFrontendEncoder(frontendName string) (string, error) {
	return ffmpeg.MapFrontendEncoder(frontendName)
}

// ResolveEncoderWithFallback 解析编码器并处理GPU降级（P16）
// 当用户选择硬件编码器但不可用时，自动降级到软件编码器，并通过事件通知前端
// 参数:
//   - encoderName: 用户选择的编码器名称（前端名称或后端名称）
//
// 返回: 最终可用的编码器名称
func (a *App) ResolveEncoderWithFallback(encoderName string) (string, error) {
	// 先映射前端名称到后端名称
	resolvedName, err := ffmpeg.MapFrontendEncoder(encoderName)
	if err != nil {
		return "", err
	}

	// 检查是否为硬件编码器
	if !ffmpeg.IsHardwareEncoder(resolvedName) {
		// 软件编码器直接返回
		return resolvedName, nil
	}

	// 硬件编码器：检测是否可用
	encoders, err := a.ffmpegDetector.GetAvailableEncoders()
	if err != nil {
		// 检测失败时降级到软件编码器
		fallback, fbErr := ffmpeg.GetSoftwareFallback(resolvedName)
		if fbErr != nil {
			return resolvedName, nil // 无法降级，返回原编码器
		}
		a.recordingSvc.EmitEncoderFallback(resolvedName, fallback, "编码器检测失败，已自动降级")
		return fallback, nil
	}

	// 在已检测的编码器列表中查找
	for _, enc := range encoders {
		if enc.Name == resolvedName && enc.Available {
			// 硬件编码器可用，直接返回
			return resolvedName, nil
		}
	}

	// 硬件编码器不可用，降级到软件编码器
	fallback, fbErr := ffmpeg.GetSoftwareFallback(resolvedName)
	if fbErr != nil {
		return resolvedName, fmt.Errorf("编码器 %s 不可用且无软件降级方案", resolvedName)
	}

	// P16: 通过事件通知前端发生了降级
	a.recordingSvc.EmitEncoderFallback(
		resolvedName,
		fallback,
		fmt.Sprintf("硬件编码器 %s 不可用（未检测到对应GPU），已自动降级到软件编码器 %s", resolvedName, fallback),
	)

	log.Printf("[编码器] GPU降级: %s → %s（硬件编码器不可用）", resolvedName, fallback)
	return fallback, nil
}

// SetFFmpegPath 设置ffmpeg可执行文件路径
// SE-04修复：SetFFmpegPath现在返回error，验证失败时不再静默忽略
func (a *App) SetFFmpegPath(path string) error {
	return a.ffmpegDetector.SetFFmpegPath(path)
}

// ============================================================
// 热键管理相关API - 供前端调用
// ============================================================

// GetRegisteredHotkeys 获取所有已注册的热键
func (a *App) GetRegisteredHotkeys() map[string]string {
	return a.hotkeyManager.GetRegisteredHotkeys()
}

// IsHotkeyManagerRunning 检查热键管理器是否正在运行
func (a *App) IsHotkeyManagerRunning() bool {
	return a.hotkeyManager.IsRunning()
}

// UpdateSingleHotkey 更新单个热键
func (a *App) UpdateSingleHotkey(action string, hotkeyStr string) error {
	return a.hotkeyManager.UpdateHotkey(hotkey.HotkeyAction(action), hotkeyStr)
}

// GetHotkeyRegistrationErrors 获取热键注册失败列表（E-05修复）
// 解决启动时热键注册失败事件可能丢失的问题：
// startup() 中调用 loadAndRegisterHotkeys() 时前端尚未挂载，
// 事件可能丢失，因此将错误暂存供前端挂载后主动查询。
// 返回: 热键注册错误列表，无错误时返回空数组
func (a *App) GetHotkeyRegistrationErrors() []HotkeyErrorInfo {
	if a.hotkeyErrors == nil {
		return []HotkeyErrorInfo{}
	}
	return a.hotkeyErrors
}

// ClearHotkeyRegistrationErrors 清除热键注册失败记录（E-05修复）
// 前端查询并展示后调用，避免重复提示
func (a *App) ClearHotkeyRegistrationErrors() {
	a.hotkeyErrors = nil
}

// ============================================================
// 录制服务相关API - 供前端调用
// ============================================================

// CheckFFmpeg 检查FFmpeg是否可用
func (a *App) CheckFFmpeg() (*ffmpeg.FFmpegInfo, error) {
	return ffmpeg.CheckFFmpeg()
}

// CheckHealth 健康检查API
// 检查FFmpeg是否可用、磁盘空间、录制状态
// 返回: 健康检查响应和错误信息
func (a *App) CheckHealth() (*HealthCheckResponse, error) {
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
	outputDir := a.GetCurrentOutputDir()
	if outputDir != "" {
		diskSpace, err := recording.GetDiskFreeSpace(outputDir)
		if err != nil {
			log.Printf("[健康检查] 获取磁盘空间失败: %v", err)
			// 磁盘空间检查失败不影响整体状态，只记录日志
		} else {
			response.DiskSpaceMB = diskSpace / 1024 / 1024
			// 磁盘空间低于1GB时标记为degraded
			if response.DiskSpaceMB < 1024 {
				response.Status = "degraded"
				if response.Error == "" {
					response.Error = fmt.Sprintf("磁盘空间不足: 剩余%dMB", response.DiskSpaceMB)
				}
			}
		}
	}

	// 3. 检查录制状态
	recordingState := a.recordingSvc.GetState()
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

// GetRecordingState 获取录制状态
func (a *App) GetRecordingState() recording.RecordingState {
	return a.recordingSvc.GetState()
}

// GetRecordingInfo 获取录制信息
func (a *App) GetRecordingInfo() recording.RecordingInfo {
	return a.recordingSvc.GetRecordingInfo()
}

// StartRecording 开始录制
// P4修复：从SettingsManager读取用户设置（分辨率、码率、编码器等），不再硬编码
// P8修复：接收设备参数，将用户选择的设备传递给RecordingConfig
// req: 录制请求参数，包含帧率、格式和设备选择信息
func (a *App) StartRecording(req RecordingRequest) error {
	// 验证格式
	format := req.Format
	if format == "" {
		// 从设置中获取默认格式
		outputSettings := a.settingsManager.GetOutputSettings()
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
	outputSettings := a.settingsManager.GetOutputSettings()
	if outputSettings.OutputDir != "" {
		a.recordingSvc.SetOutputDir(outputSettings.OutputDir)
		log.Printf("[录制] 使用用户配置的输出目录: %s", outputSettings.OutputDir)
	}

	// BUG-02修复：设置文件名模板
	if outputSettings.FileNameTemplate != "" {
		a.recordingSvc.SetFileNameTemplate(outputSettings.FileNameTemplate)
		log.Printf("[录制] 使用文件名模板: %s", outputSettings.FileNameTemplate)
	}

	// P4修复：从SettingsManager读取视频设置（分辨率、码率、编码器等）
	videoSettings := a.settingsManager.GetVideoSettings()
	audioSettings := a.settingsManager.GetAudioSettings()
	recordingSettings := a.settingsManager.GetRecordingSettings()

	// 帧率：优先使用请求参数，其次使用设置中的值
	fps := req.FPS
	if fps <= 0 {
		fps = recordingSettings.FrameRate
	}
	if fps <= 0 {
		fps = constants.DefaultFPS // 最终默认值
	}

	// P13修复：从设置中读取编码器，不再硬编码libx264
	videoEncoder := videoSettings.Encoder
	if videoEncoder == "" {
		videoEncoder = constants.DefaultVideoEncoder
	}

	// 尝试解析编码器并处理GPU降级（P16）
	resolvedEncoder, err := a.ResolveEncoderWithFallback(videoEncoder)
	if err != nil {
		log.Printf("[录制] 编码器解析失败: %v，使用默认编码器%s", err, constants.DefaultVideoEncoder)
		resolvedEncoder = constants.DefaultVideoEncoder
	}

	// 捕获模式：优先使用请求参数，其次使用设置中的值
	captureMode := req.CaptureMode
	if captureMode == "" {
		captureMode = recordingSettings.Mode
	}
	if captureMode == "" {
		captureMode = "fullscreen"
	}

	// P4修复：从设置中读取分辨率，不再硬编码1920x1080
	screenWidth := videoSettings.Width
	if screenWidth <= 0 {
		screenWidth = constants.DefaultWidth
	}
	screenHeight := videoSettings.Height
	if screenHeight <= 0 {
		screenHeight = constants.DefaultHeight
	}

	// P4修复：从设置中读取视频码率
	videoBitrate := videoSettings.Bitrate
	if videoBitrate == "" {
		videoBitrate = constants.DefaultBitrate
	}

	// P4修复：从设置中读取编码预设
	preset := videoSettings.Preset
	if preset == "" {
		preset = "veryfast"
	}

	// P4修复：从设置中读取CRF值
	crf := videoSettings.CRF
	if crf <= 0 {
		crf = 23
	}

	// P4修复：从设置中读取音频码率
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
		// CQ-11修复：从AudioSettings传递音频采样率和声道数
		AudioSampleRate:  audioSettings.SampleRate,
		AudioChannels:    audioSettings.Channels,
	}

	log.Printf("[录制] 开始录制: %dx%d, %dfps, 编码器=%s, 格式=%s, 模式=%s",
		config.ScreenWidth, config.ScreenHeight, config.FPS,
		config.VideoEncoder, config.Format, config.CaptureMode)

	return a.recordingSvc.StartRecording(config)
}

// PauseRecording 暂停录制
func (a *App) PauseRecording() error {
	return a.recordingSvc.PauseRecording()
}

// ResumeRecording 恢复录制
func (a *App) ResumeRecording() error {
	return a.recordingSvc.ResumeRecording()
}

// StopRecording 停止录制
func (a *App) StopRecording() (*recording.OutputFileInfo, error) {
	return a.recordingSvc.StopRecording()
}

// ListRecordings 列出录制文件
func (a *App) ListRecordings() ([]*recording.OutputFileInfo, error) {
	return a.recordingSvc.ListRecordings()
}

// DeleteRecording 删除录制文件
func (a *App) DeleteRecording(filePath string) error {
	return a.recordingSvc.DeleteRecording(filePath)
}

// ============================================================
// 设备枚举相关API - 供前端调用 (P6)
// ============================================================

// GetScreenList 获取屏幕/显示器列表
func (a *App) GetScreenList() ([]capture.Device, error) {
	screens, err := a.deviceEnumerator.GetScreenList()
	if err != nil {
		// P19: 设备枚举失败时通知前端
		a.recordingSvc.EmitDeviceError("screen", fmt.Sprintf("枚举屏幕失败: %v", err), nil)
		return nil, fmt.Errorf("获取屏幕列表失败: %w", err)
	}
	return screens, nil
}

// GetWindowList 获取当前可见窗口列表
func (a *App) GetWindowList() ([]capture.Device, error) {
	windows, err := a.deviceEnumerator.GetWindowList()
	if err != nil {
		// P19: 设备枚举失败时通知前端
		a.recordingSvc.EmitDeviceError("window", fmt.Sprintf("枚举窗口失败: %v", err), nil)
		return nil, fmt.Errorf("获取窗口列表失败: %w", err)
	}
	return windows, nil
}

// GetAudioInputDevices 获取音频输入设备列表（麦克风）
func (a *App) GetAudioInputDevices() ([]capture.Device, error) {
	inputs, err := a.deviceEnumerator.GetAudioInputList()
	if err != nil {
		// P19: 设备枚举失败时通知前端
		a.recordingSvc.EmitDeviceError("audio_input", fmt.Sprintf("枚举音频输入设备失败: %v", err), nil)
		return nil, fmt.Errorf("获取音频输入设备失败: %w", err)
	}
	return inputs, nil
}

// GetAudioOutputDevices 获取音频输出设备列表（系统音频/loopback）
func (a *App) GetAudioOutputDevices() ([]capture.Device, error) {
	outputs, err := a.deviceEnumerator.GetAudioOutputList()
	if err != nil {
		// P19: 设备枚举失败时通知前端
		a.recordingSvc.EmitDeviceError("audio_output", fmt.Sprintf("枚举音频输出设备失败: %v", err), nil)
		return nil, fmt.Errorf("获取音频输出设备失败: %w", err)
	}
	return outputs, nil
}

// EnumerateAllDevices 枚举所有设备（屏幕、窗口、音频输入、音频输出）
// P19: 部分设备枚举失败时，通过事件通知前端，同时返回已成功获取的设备
func (a *App) EnumerateAllDevices() (*capture.DeviceList, error) {
	deviceList, err := a.deviceEnumerator.EnumerateAll()
	if err != nil {
		log.Printf("[设备枚举] 枚举所有设备失败: %v", err)
		return nil, fmt.Errorf("枚举设备失败: %w", err)
	}

	// P19: 检查各类型设备是否为空，如果为空可能表示枚举失败
	if len(deviceList.Screens) == 0 {
		a.recordingSvc.EmitDeviceError("screen", "未检测到屏幕设备", deviceList)
	}
	if len(deviceList.Windows) == 0 {
		a.recordingSvc.EmitDeviceError("window", "未检测到可见窗口", deviceList)
	}
	if len(deviceList.AudioInputs) == 0 && len(deviceList.AudioOutputs) == 0 {
		a.recordingSvc.EmitDeviceError("audio", "未检测到音频设备", deviceList)
	}

	return deviceList, nil
}

// OpenFile 使用系统默认程序打开文件
func (a *App) OpenFile(filePath string) error {
	log.Printf("[应用] 打开文件: %s", filePath)

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("文件不存在: %s", filePath)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", filePath)
	case "darwin":
		cmd = exec.Command("open", filePath)
	default:
		cmd = exec.Command("xdg-open", filePath)
	}

	return cmd.Start()
}

// OpenFolder 打开文件所在文件夹
func (a *App) OpenFolder(filePath string) error {
	log.Printf("[应用] 打开文件夹: %s", filePath)

	// 判断传入的是文件路径还是目录路径
	dir := filePath
	info, err := os.Stat(filePath)
	if err == nil && !info.IsDir() {
		// 是文件路径，取父目录
		dir = filepath.Dir(filePath)
	}
	// 如果是目录路径或路径不存在，直接使用传入的路径

	// 检查目录是否存在
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("目录不存在: %s", dir)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}

	return cmd.Start()
}

// SelectFolder 打开文件夹选择对话框，返回选择的路径
func (a *App) SelectFolder() (string, error) {
	log.Printf("[应用] 打开文件夹选择对话框")

	folder, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择录制文件保存路径",
	})
	if err != nil {
		return "", fmt.Errorf("选择文件夹失败: %w", err)
	}

	if folder != "" {
		log.Printf("[应用] 用户选择保存路径: %s", folder)
	}

	return folder, nil
}

// GetCurrentOutputDir 获取当前输出目录
// E-02修复：为错误添加日志记录，不再静默忽略
func (a *App) GetCurrentOutputDir() string {
	settings, err := a.settingsManager.GetSettings()
	if err != nil {
		log.Printf("[应用] 获取设置失败: %v，使用默认输出目录", err)
	} else if settings.Output.OutputDir != "" {
		return settings.Output.OutputDir
	}

	// 默认返回用户视频目录
	videoDir, err := os.UserHomeDir()
	if err != nil {
		log.Printf("[应用] 获取用户主目录失败: %v", err)
		return ""
	}
	return filepath.Join(videoDir, "Videos", "RecordDesktop")
}
