package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"syscall"

	"RecordDesktop/internal/capture"
	"RecordDesktop/internal/ffmpeg"
	"RecordDesktop/internal/hotkey"
	"RecordDesktop/internal/recording"
	"RecordDesktop/internal/service"
	"RecordDesktop/internal/settings"

	"github.com/getlantern/systray"
	"github.com/lxn/win"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 应用主结构体，通过 service 层委托所有业务逻辑
type App struct {
	ctx          context.Context
	settingsSvc  *service.SettingsService
	hotkeySvc    *service.HotkeyService
	recordingSvc *service.RecordingService
	encoderSvc   *service.EncoderService
	deviceSvc    *service.DeviceService
	fileSvc      *service.FileService
	trayIcon     []byte
}

// NewApp 创建应用实例，初始化所有服务
func NewApp(trayIcon []byte) (*App, error) {
	settingsManager, err := settings.NewManager("RecordDesktop")
	if err != nil {
		return nil, fmt.Errorf("初始化设置管理器失败: %w", err)
	}

	hotkeyManager := hotkey.NewManager()
	ffmpegDetector := ffmpeg.NewDetector()
	deviceEnumerator := capture.NewDeviceEnumerator()

	homeDir, err := filepath.Abs(".")
	if err != nil {
		log.Printf("[应用] 获取当前目录失败: %v，使用用户主目录作为备选", err)
		homeDir, err = os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("获取用户主目录失败: %w", err)
		}
	}
	outputDir := filepath.Join(homeDir, "recordings")

	// 创建底层录制事件服务
	recordingEventSvc := recording.NewRecordingEventService(outputDir)

	// 创建 service 层
	encoderSvc := service.NewEncoderService(ffmpegDetector, recordingEventSvc)
	recordingSvc := service.NewRecordingService(recordingEventSvc, settingsManager, encoderSvc)
	settingsSvc := service.NewSettingsService(settingsManager)
	hotkeySvc := service.NewHotkeyService(hotkeyManager, settingsManager, recordingEventSvc, recordingSvc)
	deviceSvc := service.NewDeviceService(deviceEnumerator, recordingEventSvc)
	fileSvc := service.NewFileService()

	return &App{
		settingsSvc:  settingsSvc,
		hotkeySvc:    hotkeySvc,
		recordingSvc: recordingSvc,
		encoderSvc:   encoderSvc,
		deviceSvc:    deviceSvc,
		fileSvc:      fileSvc,
		trayIcon:     trayIcon,
	}, nil
}

// ============================================================
// 生命周期方法
// ============================================================

// startup 应用启动时调用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.recordingSvc.SetContext(ctx)
	a.fileSvc.SetContext(ctx)

	a.hotkeySvc.LoadAndRegisterHotkeys()

	if err := a.hotkeySvc.Start(); err != nil {
		log.Printf("[应用] 启动热键管理器失败: %v", err)
	} else {
		log.Println("[应用] 热键管理器已启动")
	}

	a.disableMaximizeButton()
	log.Println("[应用] 应用已启动")
	a.setupSystemTray()
}

// shutdown 应用关闭时调用，清理资源
func (a *App) shutdown(ctx context.Context) {
	state := a.recordingSvc.GetState()
	if state == recording.StateRecording || state == recording.StatePaused {
		log.Println("[应用] 检测到录制进行中，正在停止录制...")
		if _, err := a.recordingSvc.StopRecording(); err != nil {
			log.Printf("[应用] 关闭时停止录制失败: %v", err)
		} else {
			log.Println("[应用] 录制已停止")
		}
	}
	a.hotkeySvc.Stop()
	log.Println("[应用] 应用已关闭")
}

// beforeClose 窗口关闭按钮回调，最小化到系统托盘而非退出程序
func (a *App) beforeClose(ctx context.Context) bool {
	wailsRuntime.WindowHide(ctx)
	log.Println("[应用] 窗口已最小化到系统托盘")
	return true
}

// disableMaximizeButton 禁用窗口最大化按钮
func (a *App) disableMaximizeButton() {
	hwnd := win.FindWindow(nil, syscall.StringToUTF16Ptr("RecordDesktop"))
	if hwnd == 0 {
		log.Println("[窗口] 未找到窗口，跳过禁用最大化按钮")
		return
	}
	GWL_STYLE := -16
	WS_MAXIMIZEBOX := 0x00010000
	currentStyle := win.GetWindowLong(hwnd, int32(GWL_STYLE))
	newStyle := currentStyle &^ int32(WS_MAXIMIZEBOX)
	win.SetWindowLong(hwnd, int32(GWL_STYLE), newStyle)
	log.Println("[窗口] 已禁用最大化按钮")
}

// setupSystemTray 设置系统托盘图标和菜单
func (a *App) setupSystemTray() {
	if len(a.trayIcon) == 0 {
		log.Println("[系统托盘] 未找到图标数据，跳过系统托盘设置")
		return
	}
	go func() {
		systray.Run(func() {
			systray.SetIcon(a.trayIcon)
			systray.SetTitle("RecordDesktop")
			systray.SetTooltip("RecordDesktop 录屏工具")
			mShow := systray.AddMenuItem("显示窗口", "显示主窗口")
			systray.AddSeparator()
			mQuit := systray.AddMenuItem("退出程序", "退出 RecordDesktop")
			go func() {
				for {
					select {
					case <-mShow.ClickedCh:
						wailsRuntime.WindowShow(a.ctx)
					case <-mQuit.ClickedCh:
						state := a.recordingSvc.GetState()
						if state == recording.StateRecording || state == recording.StatePaused {
							log.Println("[系统托盘] 检测到录制进行中，正在停止录制...")
							if _, err := a.recordingSvc.StopRecording(); err != nil {
								log.Printf("[系统托盘] 停止录制失败: %v", err)
							}
						}
						systray.Quit()
						wailsRuntime.Quit(a.ctx)
						return
					}
				}
			}()
		}, func() {
			log.Println("[系统托盘] 托盘已退出")
		})
	}()
	log.Println("[系统托盘] 系统托盘已设置")
}

// MinimiseWindow 最小化应用窗口（录制时自动隐藏窗口，避免录制到应用自身）
func (a *App) MinimiseWindow() {
	if a.ctx != nil {
		wailsRuntime.WindowMinimise(a.ctx)
	}
}

// ============================================================
// 设置管理相关API - 委托 SettingsService
// ============================================================

func (a *App) GetSettings() (*settings.AppSettings, error)                { return a.settingsSvc.GetSettings() }
func (a *App) UpdateSettings(s *settings.AppSettings) error               { return a.settingsSvc.UpdateSettings(s) }
func (a *App) GetRecordingSettings() settings.RecordingSettings           { return a.settingsSvc.GetRecordingSettings() }
func (a *App) UpdateRecordingSettings(s settings.RecordingSettings) error { return a.settingsSvc.UpdateRecordingSettings(s) }
func (a *App) GetAudioSettings() settings.AudioSettings                   { return a.settingsSvc.GetAudioSettings() }
func (a *App) UpdateAudioSettings(s settings.AudioSettings) error         { return a.settingsSvc.UpdateAudioSettings(s) }
func (a *App) GetVideoSettings() settings.VideoSettings                   { return a.settingsSvc.GetVideoSettings() }
func (a *App) UpdateVideoSettings(s settings.VideoSettings) error         { return a.settingsSvc.UpdateVideoSettings(s) }
func (a *App) GetHotkeySettings() settings.HotkeySettings                 { return a.settingsSvc.GetHotkeySettings() }
func (a *App) GetGeneralSettings() settings.GeneralSettings               { return a.settingsSvc.GetGeneralSettings() }
func (a *App) UpdateGeneralSettings(s settings.GeneralSettings) error     { return a.settingsSvc.UpdateGeneralSettings(s) }
func (a *App) GetOutputSettings() settings.OutputSettings                 { return a.settingsSvc.GetOutputSettings() }
func (a *App) UpdateOutputSettings(s settings.OutputSettings) error       { return a.settingsSvc.UpdateOutputSettings(s) }
func (a *App) GetSettingsJSON() (string, error)                           { return a.settingsSvc.GetSettingsJSON() }

// UpdateHotkeySettings 更新热键设置（会自动重新注册热键）
func (a *App) UpdateHotkeySettings(hotkeySettings settings.HotkeySettings) error {
	a.hotkeySvc.UnregisterAll()
	if err := a.settingsSvc.UpdateHotkeySettings(hotkeySettings); err != nil {
		return err
	}
	a.hotkeySvc.RegisterAll()
	return nil
}

// ResetSettingsToDefault 恢复默认设置
func (a *App) ResetSettingsToDefault() error {
	a.hotkeySvc.UnregisterAll()
	if err := a.settingsSvc.ResetSettingsToDefault(); err != nil {
		return err
	}
	a.hotkeySvc.RegisterAll()
	return nil
}

// UpdateSettingsFromJSON 从JSON字符串更新设置
func (a *App) UpdateSettingsFromJSON(jsonStr string) error {
	a.hotkeySvc.UnregisterAll()
	if err := a.settingsSvc.UpdateSettingsFromJSON(jsonStr); err != nil {
		return err
	}
	a.hotkeySvc.RegisterAll()
	return nil
}

// ============================================================
// 编码器相关API - 委托 EncoderService
// ============================================================

func (a *App) GetAvailableEncoders() ([]ffmpeg.EncoderInfo, error)  { return a.encoderSvc.GetAvailableEncoders() }
func (a *App) TestEncoder(name string) (bool, error)               { return a.encoderSvc.TestEncoder(name) }
func (a *App) GetRecommendedEncoder() (*ffmpeg.EncoderInfo, error)  { return a.encoderSvc.GetRecommendedEncoder() }
func (a *App) ClearEncoderCache()                                  { a.encoderSvc.ClearCache() }
func (a *App) MapFrontendEncoder(name string) (string, error)      { return a.encoderSvc.MapFrontendEncoder(name) }
func (a *App) SetFFmpegPath(path string) error                     { return a.encoderSvc.SetFFmpegPath(path) }
func (a *App) CheckFFmpeg() (*ffmpeg.FFmpegInfo, error)            { return a.encoderSvc.CheckFFmpeg() }

// ResolveEncoderWithFallback 解析编码器并处理GPU降级（P16）
func (a *App) ResolveEncoderWithFallback(encoderName string) (string, error) {
	return a.encoderSvc.ResolveEncoderWithFallback(encoderName)
}

// ============================================================
// 热键管理相关API - 委托 HotkeyService
// ============================================================

func (a *App) GetRegisteredHotkeys() map[string]string                  { return a.hotkeySvc.GetRegisteredHotkeys() }
func (a *App) IsHotkeyManagerRunning() bool                             { return a.hotkeySvc.IsRunning() }
func (a *App) UpdateSingleHotkey(action string, hotkeyStr string) error { return a.hotkeySvc.UpdateSingleHotkey(action, hotkeyStr) }
func (a *App) GetHotkeyRegistrationErrors() []service.HotkeyErrorInfo   { return a.hotkeySvc.GetRegistrationErrors() }
func (a *App) ClearHotkeyRegistrationErrors()                           { a.hotkeySvc.ClearRegistrationErrors() }

// ============================================================
// 录制服务相关API - 委托 RecordingService
// ============================================================

func (a *App) GetRecordingState() recording.RecordingState          { return a.recordingSvc.GetState() }
func (a *App) GetRecordingInfo() recording.RecordingInfo            { return a.recordingSvc.GetRecordingInfo() }
func (a *App) PauseRecording() error                                { return a.recordingSvc.PauseRecording() }
func (a *App) ResumeRecording() error                               { return a.recordingSvc.ResumeRecording() }
func (a *App) ListRecordings() ([]*recording.OutputFileInfo, error) { return a.recordingSvc.ListRecordings() }
func (a *App) DeleteRecording(filePath string) error                { return a.recordingSvc.DeleteRecording(filePath) }

func (a *App) StartRecording(req service.RecordingRequest) error  { return a.recordingSvc.StartRecording(req) }
func (a *App) StopRecording() (*recording.OutputFileInfo, error)  { return a.recordingSvc.StopRecording() }
func (a *App) CheckHealth() (*service.HealthCheckResponse, error) { return a.recordingSvc.CheckHealth() }
func (a *App) GetCurrentOutputDir() string                        { return a.recordingSvc.GetCurrentOutputDir() }

// GetAutoRecordingConfig 获取自动检测的录制配置（自动检测硬件，按最高质量）
func (a *App) GetAutoRecordingConfig() (*service.AutoVideoConfig, error) {
	return a.recordingSvc.GetAutoRecordingConfig()
}

// ============================================================
// 设备枚举相关API - 委托 DeviceService
// ============================================================

func (a *App) GetScreenList() ([]capture.Device, error)          { return a.deviceSvc.GetScreenList() }
func (a *App) GetWindowList() ([]capture.Device, error)          { return a.deviceSvc.GetWindowList() }
func (a *App) GetAudioInputDevices() ([]capture.Device, error)   { return a.deviceSvc.GetAudioInputDevices() }
func (a *App) GetAudioOutputDevices() ([]capture.Device, error)  { return a.deviceSvc.GetAudioOutputDevices() }
func (a *App) EnumerateAllDevices() (*capture.DeviceList, error) { return a.deviceSvc.EnumerateAllDevices() }

// ============================================================
// 文件操作相关API - 委托 FileService
// ============================================================

func (a *App) OpenFile(filePath string) error   { return a.fileSvc.OpenFile(filePath) }
func (a *App) OpenFolder(filePath string) error { return a.fileSvc.OpenFolder(filePath) }
func (a *App) SelectFolder() (string, error)    { return a.fileSvc.SelectFolder() }
