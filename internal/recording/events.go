package recording

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"RecordDesktop/internal/ffmpeg"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// EventName 事件名称常量
const (
	EventRecordingState    = "recording:state"    // 录制状态变更事件
	EventRecordingProgress = "recording:progress" // 录制进度更新事件
	EventRecordingComplete = "recording:complete" // 录制完成事件
	EventRecordingError    = "recording:error"    // 录制错误事件
	EventHotkeyError       = "hotkey:error"       // 热键注册失败事件 (P20)
	EventEncoderFallback   = "encoder:fallback"   // 编码器降级事件 (P16)
	EventDeviceError       = "device:error"       // 设备枚举错误事件 (P19)
	EventScreenshotResult  = "screenshot:result"  // 截图结果事件 (F-01)
)

// EventEmitter 事件发射器
// 使用 sync.RWMutex 保护 ctx 字段，防止 SetContext 与 Emit* 方法之间的数据竞争
type EventEmitter struct {
	ctx context.Context // Wails运行时上下文
	mu  sync.RWMutex    // 读写锁，保护 ctx 字段的并发访问
}

// NewEventEmitter 创建事件发射器
func NewEventEmitter() *EventEmitter {
	return &EventEmitter{}
}

// SetContext 设置Wails上下文（使用写锁保护并发写入）
func (e *EventEmitter) SetContext(ctx context.Context) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.ctx = ctx
}

// EmitRecordingState 发送录制状态事件（使用读锁保护并发读取 ctx）
func (e *EventEmitter) EmitRecordingState(info RecordingInfo) {
	e.mu.RLock()
	ctx := e.ctx
	e.mu.RUnlock()

	if ctx == nil {
		return
	}
	runtime.EventsEmit(ctx, EventRecordingState, info)
}

// EmitRecordingProgress 发送录制进度事件（使用读锁保护并发读取 ctx）
func (e *EventEmitter) EmitRecordingProgress(info RecordingInfo) {
	e.mu.RLock()
	ctx := e.ctx
	e.mu.RUnlock()

	if ctx == nil {
		return
	}
	runtime.EventsEmit(ctx, EventRecordingProgress, info)
}

// EmitRecordingComplete 发送录制完成事件（使用读锁保护并发读取 ctx）
// 确保事件包含文件路径和大小信息
func (e *EventEmitter) EmitRecordingComplete(fileInfo OutputFileInfo) {
	e.mu.RLock()
	ctx := e.ctx
	e.mu.RUnlock()

	if ctx == nil {
		return
	}

	// 构建完整的事件数据，确保包含文件路径和大小
	completeInfo := map[string]interface{}{
		"filePath":   fileInfo.FilePath,
		"fileName":   fileInfo.FileName,
		"fileSize":   fileInfo.FileSize,
		"format":     fileInfo.Format,
		"createdAt":  fileInfo.CreatedAt,
		"duration":   fileInfo.Duration,
		"isAvailable": fileInfo.IsAvailable,
	}
	runtime.EventsEmit(ctx, EventRecordingComplete, completeInfo)
}

// EmitRecordingError 发送录制错误事件（使用读锁保护并发读取 ctx）
func (e *EventEmitter) EmitRecordingError(err error) {
	e.mu.RLock()
	ctx := e.ctx
	e.mu.RUnlock()

	if ctx == nil {
		return
	}
	errInfo := map[string]string{
		"error": err.Error(),
	}
	runtime.EventsEmit(ctx, EventRecordingError, errInfo)
}

// EmitHotkeyError 发送热键注册失败事件（P20）
// 当热键注册失败时通知前端显示友好提示
// 参数:
//   - action: 热键动作名称（如 "startStop"）
//   - hotkeyStr: 热键字符串（如 "F9"）
//   - errMsg: 错误描述信息
func (e *EventEmitter) EmitHotkeyError(action, hotkeyStr, errMsg string) {
	e.mu.RLock()
	ctx := e.ctx
	e.mu.RUnlock()

	if ctx == nil {
		return
	}
	errInfo := map[string]string{
		"action":  action,
		"hotkey":  hotkeyStr,
		"error":   errMsg,
	}
	runtime.EventsEmit(ctx, EventHotkeyError, errInfo)
}

// EmitEncoderFallback 发送编码器降级事件（P16）
// 当硬件编码器不可用自动降级到软件编码器时通知前端
// 参数:
//   - originalEncoder: 用户选择的原始编码器
//   - fallbackEncoder: 降级后的编码器
//   - reason: 降级原因
func (e *EventEmitter) EmitEncoderFallback(originalEncoder, fallbackEncoder, reason string) {
	e.mu.RLock()
	ctx := e.ctx
	e.mu.RUnlock()

	if ctx == nil {
		return
	}
	fallbackInfo := map[string]string{
		"original": originalEncoder,
		"fallback": fallbackEncoder,
		"reason":   reason,
	}
	runtime.EventsEmit(ctx, EventEncoderFallback, fallbackInfo)
}

// EmitDeviceError 发送设备枚举错误事件（P19）
// 当设备枚举部分失败时通知前端，附带已成功获取的设备列表
// 参数:
//   - deviceType: 设备类型（screen/window/audio_input/audio_output）
//   - errMsg: 错误描述信息
//   - partialData: 部分成功的设备数据（JSON序列化后发送）
func (e *EventEmitter) EmitDeviceError(deviceType, errMsg string, partialData interface{}) {
	e.mu.RLock()
	ctx := e.ctx
	e.mu.RUnlock()

	if ctx == nil {
		return
	}
	deviceErrInfo := map[string]interface{}{
		"deviceType":  deviceType,
		"error":       errMsg,
		"partialData": partialData,
	}
	runtime.EventsEmit(ctx, EventDeviceError, deviceErrInfo)
}

// RecordingEventService 带事件推送的录制服务
type RecordingEventService struct {
	service  *Service
	emitter  *EventEmitter
}

// NewRecordingEventService 创建带事件推送的录制服务
func NewRecordingEventService(outputDir string) *RecordingEventService {
	service := NewService(outputDir)
	emitter := NewEventEmitter()

	es := &RecordingEventService{
		service: service,
		emitter: emitter,
	}

	// 设置回调
	service.SetStateChangeCallback(es.onStateChange)
	service.SetProgressCallback(es.onProgress)
	service.SetErrorCallback(es.onError) // P18: FFmpeg异常退出错误回调

	return es
}

// SetContext 设置Wails上下文
func (s *RecordingEventService) SetContext(ctx context.Context) {
	s.emitter.SetContext(ctx)
}

// SetOutputDir 设置输出目录（M1修复：支持动态更新输出目录）
// CO-03修复：通过Service层的锁保护，避免直接绕过锁访问outputMgr
func (s *RecordingEventService) SetOutputDir(dir string) {
	s.service.mu.Lock()
	defer s.service.mu.Unlock()
	s.service.outputMgr.SetOutputDir(dir)
}

// GetState 获取录制状态
func (s *RecordingEventService) GetState() RecordingState {
	return s.service.GetState()
}

// GetRecordingInfo 获取录制信息
func (s *RecordingEventService) GetRecordingInfo() RecordingInfo {
	return s.service.GetRecordingInfo()
}

// StartRecording 开始录制
func (s *RecordingEventService) StartRecording(config *ffmpeg.RecordingConfig) error {
	if err := s.service.StartRecording(config); err != nil {
		s.emitter.EmitRecordingError(err)
		return err
	}
	return nil
}

// PauseRecording 暂停录制
func (s *RecordingEventService) PauseRecording() error {
	if err := s.service.PauseRecording(); err != nil {
		s.emitter.EmitRecordingError(err)
		return err
	}
	return nil
}

// ResumeRecording 恢复录制
func (s *RecordingEventService) ResumeRecording() error {
	if err := s.service.ResumeRecording(); err != nil {
		s.emitter.EmitRecordingError(err)
		return err
	}
	return nil
}

// StopRecording 停止录制
func (s *RecordingEventService) StopRecording() (*OutputFileInfo, error) {
	fileInfo, err := s.service.StopRecording()
	if err != nil {
		s.emitter.EmitRecordingError(err)
		return nil, err
	}

	// 发送录制完成事件
	if fileInfo != nil {
		s.emitter.EmitRecordingComplete(*fileInfo)
	}

	return fileInfo, nil
}

// ListRecordings 列出录制文件
// E-03修复：通过Service层访问，避免绕过Service层直接访问outputMgr
func (s *RecordingEventService) ListRecordings() ([]*OutputFileInfo, error) {
	return s.service.ListRecordings()
}

// DeleteRecording 删除录制文件
// E-03修复：通过Service层访问，避免绕过Service层直接访问outputMgr
func (s *RecordingEventService) DeleteRecording(filePath string) error {
	return s.service.DeleteRecording(filePath)
}

// onStateChange 状态变更回调
func (s *RecordingEventService) onStateChange(info RecordingInfo) {
	s.emitter.EmitRecordingState(info)
}

// onError FFmpeg异常退出错误回调（P18）
// 当FFmpeg进程异常退出时，通过 recording:error 事件通知前端
func (s *RecordingEventService) onError(err error) {
	s.emitter.EmitRecordingError(fmt.Errorf("FFmpeg进程异常退出: %w", err))
}

// EmitHotkeyError 发送热键注册失败事件（P20）
func (s *RecordingEventService) EmitHotkeyError(action, hotkeyStr, errMsg string) {
	s.emitter.EmitHotkeyError(action, hotkeyStr, errMsg)
}

// EmitEncoderFallback 发送编码器降级事件（P16）
func (s *RecordingEventService) EmitEncoderFallback(originalEncoder, fallbackEncoder, reason string) {
	s.emitter.EmitEncoderFallback(originalEncoder, fallbackEncoder, reason)
}

// EmitDeviceError 发送设备枚举错误事件（P19）
func (s *RecordingEventService) EmitDeviceError(deviceType, errMsg string, partialData interface{}) {
	s.emitter.EmitDeviceError(deviceType, errMsg, partialData)
}

// SetFileNameTemplate 设置文件名模板（BUG-02修复）
// CO-03修复：通过Service层的锁保护
func (s *RecordingEventService) SetFileNameTemplate(template string) {
	s.service.mu.Lock()
	defer s.service.mu.Unlock()
	s.service.outputMgr.SetFileNameTemplate(template)
}

// SetSplitSettings 设置自动分割参数（F-04）
// splitByTime: 按时间分割（分钟），0表示不分割
// splitBySize: 按大小分割（MB），0表示不分割
func (s *RecordingEventService) SetSplitSettings(splitByTime, splitBySize int) {
	s.service.SetSplitSettings(splitByTime, splitBySize)
}

// onProgress 进度更新回调
func (s *RecordingEventService) onProgress(info RecordingInfo) {
	s.emitter.EmitRecordingProgress(info)
}

// RecordingEvent 录制事件（用于JSON序列化）
type RecordingEvent struct {
	Type    string      `json:"type"`    // 事件类型
	Payload interface{} `json:"payload"` // 事件数据
}

// ToJSON 转换为JSON字符串
func (e *RecordingEvent) ToJSON() (string, error) {
	data, err := json.Marshal(e)
	if err != nil {
		return "", fmt.Errorf("JSON序列化失败: %w", err)
	}
	return string(data), nil
}
