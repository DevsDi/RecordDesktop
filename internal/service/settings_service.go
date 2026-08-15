package service

import (
	"RecordDesktop/internal/settings"
)

// SettingsService 设置管理服务
// 封装 settings.Manager 的所有设置读写操作
type SettingsService struct {
	settingsManager *settings.Manager
}

// NewSettingsService 创建设置服务实例
func NewSettingsService(sm *settings.Manager) *SettingsService {
	return &SettingsService{settingsManager: sm}
}

// GetSettings 获取所有设置
func (s *SettingsService) GetSettings() (*settings.AppSettings, error) {
	return s.settingsManager.GetSettings()
}

// UpdateSettings 更新所有设置
func (s *SettingsService) UpdateSettings(newSettings *settings.AppSettings) error {
	return s.settingsManager.UpdateSettings(newSettings)
}

// GetRecordingSettings 获取录制设置
func (s *SettingsService) GetRecordingSettings() settings.RecordingSettings {
	return s.settingsManager.GetRecordingSettings()
}

// UpdateRecordingSettings 更新录制设置
func (s *SettingsService) UpdateRecordingSettings(recording settings.RecordingSettings) error {
	return s.settingsManager.UpdateRecordingSettings(recording)
}

// GetAudioSettings 获取音频设置
func (s *SettingsService) GetAudioSettings() settings.AudioSettings {
	return s.settingsManager.GetAudioSettings()
}

// UpdateAudioSettings 更新音频设置
func (s *SettingsService) UpdateAudioSettings(audio settings.AudioSettings) error {
	return s.settingsManager.UpdateAudioSettings(audio)
}

// GetVideoSettings 获取视频设置
func (s *SettingsService) GetVideoSettings() settings.VideoSettings {
	return s.settingsManager.GetVideoSettings()
}

// UpdateVideoSettings 更新视频设置
func (s *SettingsService) UpdateVideoSettings(video settings.VideoSettings) error {
	return s.settingsManager.UpdateVideoSettings(video)
}

// GetHotkeySettings 获取热键设置
func (s *SettingsService) GetHotkeySettings() settings.HotkeySettings {
	return s.settingsManager.GetHotkeySettings()
}

// UpdateHotkeySettings 更新热键设置（仅更新配置，不处理热键注册）
func (s *SettingsService) UpdateHotkeySettings(hotkeySettings settings.HotkeySettings) error {
	return s.settingsManager.UpdateHotkeySettings(hotkeySettings)
}

// GetGeneralSettings 获取通用设置
func (s *SettingsService) GetGeneralSettings() settings.GeneralSettings {
	return s.settingsManager.GetGeneralSettings()
}

// UpdateGeneralSettings 更新通用设置
func (s *SettingsService) UpdateGeneralSettings(general settings.GeneralSettings) error {
	return s.settingsManager.UpdateGeneralSettings(general)
}

// GetOutputSettings 获取输出设置
func (s *SettingsService) GetOutputSettings() settings.OutputSettings {
	return s.settingsManager.GetOutputSettings()
}

// UpdateOutputSettings 更新输出设置
func (s *SettingsService) UpdateOutputSettings(output settings.OutputSettings) error {
	return s.settingsManager.UpdateOutputSettings(output)
}

// ResetSettingsToDefault 恢复默认设置（仅重置配置，不处理热键注册）
func (s *SettingsService) ResetSettingsToDefault() error {
	return s.settingsManager.ResetToDefault()
}

// GetSettingsJSON 获取设置的JSON字符串
func (s *SettingsService) GetSettingsJSON() (string, error) {
	return s.settingsManager.GetSettingsJSON()
}

// UpdateSettingsFromJSON 从JSON字符串更新设置（仅更新配置，不处理热键注册）
func (s *SettingsService) UpdateSettingsFromJSON(jsonStr string) error {
	return s.settingsManager.UpdateSettingsFromJSON(jsonStr)
}
