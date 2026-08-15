package service

import (
	"context"
	"fmt"
	"log"

	"RecordDesktop/internal/capture"
	"RecordDesktop/internal/constants"
	"RecordDesktop/internal/hotkey"
	"RecordDesktop/internal/recording"
	"RecordDesktop/internal/settings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// HotkeyService 热键管理服务
// 封装热键注册、注销、错误记录及热键动作处理
type HotkeyService struct {
	hotkeyManager   *hotkey.Manager
	settingsManager *settings.Manager
	eventSvc        *recording.RecordingEventService
	recordingSvc    *RecordingService
	hotkeyErrors    []HotkeyErrorInfo
	ctx             context.Context
}

// NewHotkeyService 创建热键服务实例，并自动设置热键处理函数
func NewHotkeyService(
	hm *hotkey.Manager,
	sm *settings.Manager,
	eventSvc *recording.RecordingEventService,
	recSvc *RecordingService,
) *HotkeyService {
	s := &HotkeyService{
		hotkeyManager:   hm,
		settingsManager: sm,
		eventSvc:        eventSvc,
		recordingSvc:    recSvc,
	}
	// 设置热键处理函数（在构造时绑定，startup 之后开始响应）
	hm.SetHandler(s.handleHotkeyAction)
	return s
}

// SetContext 设置Wails上下文（用于截图事件推送等）
func (s *HotkeyService) SetContext(ctx context.Context) {
	s.ctx = ctx
}

// Start 启动热键管理器
func (s *HotkeyService) Start() error {
	return s.hotkeyManager.Start()
}

// Stop 停止热键管理器
func (s *HotkeyService) Stop() {
	s.hotkeyManager.Stop()
}

// unregisterAllHotkeys 注销所有已注册的热键
func (s *HotkeyService) unregisterAllHotkeys() {
	s.hotkeyManager.UnregisterHotkey(hotkey.ActionStartStop)
	s.hotkeyManager.UnregisterHotkey(hotkey.ActionPauseResume)
	s.hotkeyManager.UnregisterHotkey(hotkey.ActionScreenshot)
	s.hotkeyManager.UnregisterHotkey(hotkey.ActionTogglePanel)
}

// registerSingleHotkey 注册单个热键的公共方法
// 统一处理注册失败时的日志记录、错误存储和事件通知
func (s *HotkeyService) registerSingleHotkey(hotkeyStr string, action hotkey.HotkeyAction) {
	if hotkeyStr == "" {
		return
	}
	if err := s.hotkeyManager.RegisterHotkey(hotkeyStr, action, nil); err != nil {
		log.Printf("[热键] 注册 %s 热键失败: %v", action, err)
		errMsg := fmt.Sprintf("注册热键 %s 失败: %v", hotkeyStr, err)
		// E-05: 存储错误记录，供前端查询
		s.hotkeyErrors = append(s.hotkeyErrors, HotkeyErrorInfo{
			Action: string(action),
			Hotkey: hotkeyStr,
			Error:  errMsg,
		})
		// P20: 通过事件通知前端热键注册失败
		s.eventSvc.EmitHotkeyError(string(action), hotkeyStr, errMsg)
	}
}

// LoadAndRegisterHotkeys 从设置中加载热键配置并注册
// P20: 热键注册失败时，通过事件通知前端显示友好提示
// E-05: 同时存储错误到 hotkeyErrors，供前端启动后查询（解决事件丢失问题）
func (s *HotkeyService) LoadAndRegisterHotkeys() {
	hotkeySettings := s.settingsManager.GetHotkeySettings()
	// 清空之前的错误记录
	s.hotkeyErrors = nil
	// 逐个注册热键（失败时统一记录错误并通知前端）
	s.registerSingleHotkey(hotkeySettings.StartStop, hotkey.ActionStartStop)
	s.registerSingleHotkey(hotkeySettings.PauseResume, hotkey.ActionPauseResume)
	s.registerSingleHotkey(hotkeySettings.Screenshot, hotkey.ActionScreenshot)
	s.registerSingleHotkey(hotkeySettings.TogglePanel, hotkey.ActionTogglePanel)
}

// UnregisterAll 注销所有热键（供 App 层在更新设置前调用）
func (s *HotkeyService) UnregisterAll() {
	s.unregisterAllHotkeys()
}

// RegisterAll 从设置中加载并注册所有热键（供 App 层在更新设置后调用）
func (s *HotkeyService) RegisterAll() {
	s.LoadAndRegisterHotkeys()
}

// handleHotkeyAction 处理热键动作
func (s *HotkeyService) handleHotkeyAction(action hotkey.HotkeyAction) {
	log.Printf("[热键] 触发热键动作: %s", action)

	switch action {
	case hotkey.ActionStartStop:
		s.handleStartStop()
	case hotkey.ActionPauseResume:
		s.handlePauseResume()
	case hotkey.ActionScreenshot:
		s.handleScreenshot()
	case hotkey.ActionTogglePanel:
		log.Println("[热键] 执行: 显示/隐藏面板")
		wailsRuntime.EventsEmit(s.ctx, "toggle-panel")
	}
}

// handleStartStop 处理开始/停止录制热键
func (s *HotkeyService) handleStartStop() {
	log.Println("[热键] 执行: 开始/停止录制")
	state := s.recordingSvc.GetState()
	if state == recording.StateIdle {
		recordingSettings := s.settingsManager.GetRecordingSettings()
		outputSettings := s.settingsManager.GetOutputSettings()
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
		if err := s.recordingSvc.StartRecording(req); err != nil {
			log.Printf("[录制] 开始录制失败: %v", err)
		}
	} else {
		if _, err := s.recordingSvc.StopRecording(); err != nil {
			log.Printf("[录制] 停止录制失败: %v", err)
		}
	}
}

// handlePauseResume 处理暂停/恢复录制热键
func (s *HotkeyService) handlePauseResume() {
	log.Println("[热键] 执行: 暂停/恢复录制")
	state := s.recordingSvc.GetState()
	if state == recording.StateRecording {
		if err := s.recordingSvc.PauseRecording(); err != nil {
			log.Printf("[录制] 暂停录制失败: %v", err)
		}
	} else if state == recording.StatePaused {
		if err := s.recordingSvc.ResumeRecording(); err != nil {
			log.Printf("[录制] 恢复录制失败: %v", err)
		}
	}
}

// handleScreenshot 处理截图热键
func (s *HotkeyService) handleScreenshot() {
	log.Println("[热键] 执行: 截图")
	result, err := capture.CaptureFullScreenScreenshot()
	if err != nil {
		log.Printf("[截图] 截图失败: %v", err)
		wailsRuntime.EventsEmit(s.ctx, recording.EventScreenshotResult, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("截图失败: %v", err),
		})
	} else {
		log.Printf("[截图] 截图成功: %dx%d", result.Width, result.Height)
		wailsRuntime.EventsEmit(s.ctx, recording.EventScreenshotResult, map[string]interface{}{
			"success":     true,
			"base64Image": result.Base64Image,
			"width":       result.Width,
			"height":      result.Height,
		})
	}
}

// GetRegisteredHotkeys 获取所有已注册的热键
func (s *HotkeyService) GetRegisteredHotkeys() map[string]string {
	return s.hotkeyManager.GetRegisteredHotkeys()
}

// IsRunning 检查热键管理器是否正在运行
func (s *HotkeyService) IsRunning() bool {
	return s.hotkeyManager.IsRunning()
}

// UpdateSingleHotkey 更新单个热键
func (s *HotkeyService) UpdateSingleHotkey(action string, hotkeyStr string) error {
	return s.hotkeyManager.UpdateHotkey(hotkey.HotkeyAction(action), hotkeyStr)
}

// GetRegistrationErrors 获取热键注册失败列表（E-05修复）
func (s *HotkeyService) GetRegistrationErrors() []HotkeyErrorInfo {
	if s.hotkeyErrors == nil {
		return []HotkeyErrorInfo{}
	}
	return s.hotkeyErrors
}

// ClearRegistrationErrors 清除热键注册失败记录（E-05修复）
func (s *HotkeyService) ClearRegistrationErrors() {
	s.hotkeyErrors = nil
}
