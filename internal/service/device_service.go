package service

import (
	"fmt"
	"log"

	"RecordDesktop/internal/capture"
	"RecordDesktop/internal/recording"
)

// DeviceService 设备枚举服务
// 封装屏幕、窗口、音频设备的枚举操作
type DeviceService struct {
	enumerator *capture.DeviceEnumerator
	eventSvc   *recording.RecordingEventService
}

// NewDeviceService 创建设备服务实例
func NewDeviceService(de *capture.DeviceEnumerator, eventSvc *recording.RecordingEventService) *DeviceService {
	return &DeviceService{
		enumerator: de,
		eventSvc:   eventSvc,
	}
}

// GetScreenList 获取屏幕/显示器列表
func (s *DeviceService) GetScreenList() ([]capture.Device, error) {
	screens, err := s.enumerator.GetScreenList()
	if err != nil {
		s.eventSvc.EmitDeviceError("screen", fmt.Sprintf("枚举屏幕失败: %v", err), nil)
		return nil, fmt.Errorf("获取屏幕列表失败: %w", err)
	}
	return screens, nil
}

// GetWindowList 获取当前可见窗口列表
func (s *DeviceService) GetWindowList() ([]capture.Device, error) {
	windows, err := s.enumerator.GetWindowList()
	if err != nil {
		s.eventSvc.EmitDeviceError("window", fmt.Sprintf("枚举窗口失败: %v", err), nil)
		return nil, fmt.Errorf("获取窗口列表失败: %w", err)
	}
	return windows, nil
}

// GetAudioInputDevices 获取音频输入设备列表（麦克风）
func (s *DeviceService) GetAudioInputDevices() ([]capture.Device, error) {
	inputs, err := s.enumerator.GetAudioInputList()
	if err != nil {
		s.eventSvc.EmitDeviceError("audio_input", fmt.Sprintf("枚举音频输入设备失败: %v", err), nil)
		return nil, fmt.Errorf("获取音频输入设备失败: %w", err)
	}
	return inputs, nil
}

// GetAudioOutputDevices 获取音频输出设备列表（系统音频/loopback）
func (s *DeviceService) GetAudioOutputDevices() ([]capture.Device, error) {
	outputs, err := s.enumerator.GetAudioOutputList()
	if err != nil {
		s.eventSvc.EmitDeviceError("audio_output", fmt.Sprintf("枚举音频输出设备失败: %v", err), nil)
		return nil, fmt.Errorf("获取音频输出设备失败: %w", err)
	}
	return outputs, nil
}

// EnumerateAllDevices 枚举所有设备（屏幕、窗口、音频输入、音频输出）
// P19: 部分设备枚举失败时，通过事件通知前端，同时返回已成功获取的设备
func (s *DeviceService) EnumerateAllDevices() (*capture.DeviceList, error) {
	deviceList, err := s.enumerator.EnumerateAll()
	if err != nil {
		log.Printf("[设备枚举] 枚举所有设备失败: %v", err)
		return nil, fmt.Errorf("枚举设备失败: %w", err)
	}

	// P19: 检查各类型设备是否为空
	if len(deviceList.Screens) == 0 {
		s.eventSvc.EmitDeviceError("screen", "未检测到屏幕设备", deviceList)
	}
	if len(deviceList.Windows) == 0 {
		s.eventSvc.EmitDeviceError("window", "未检测到可见窗口", deviceList)
	}
	if len(deviceList.AudioInputs) == 0 && len(deviceList.AudioOutputs) == 0 {
		s.eventSvc.EmitDeviceError("audio", "未检测到音频设备", deviceList)
	}

	return deviceList, nil
}
