package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Manager 设置管理器
type Manager struct {
	mu       sync.RWMutex
	settings *AppSettings
	filePath string // 配置文件路径
	onChange func(*AppSettings) // 设置变更回调
}

// NewManager 创建设置管理器实例
// appName: 应用名称，用于确定配置文件目录
func NewManager(appName string) (*Manager, error) {
	// 获取配置文件路径
	configDir, err := getConfigDir(appName)
	if err != nil {
		return nil, fmt.Errorf("获取配置目录失败: %w", err)
	}

	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("创建配置目录失败: %w", err)
	}

	filePath := filepath.Join(configDir, "settings.json")

	m := &Manager{
		filePath: filePath,
	}

	// 尝试加载现有配置
	settings, err := m.loadFromFile()
	if err != nil {
		// 文件不存在或解析失败，使用默认配置
		if os.IsNotExist(err) {
			settings = DefaultSettings()
			// 保存默认配置到文件
			if saveErr := m.saveToFile(settings); saveErr != nil {
				return nil, fmt.Errorf("保存默认配置失败: %w", saveErr)
			}
		} else {
			return nil, fmt.Errorf("加载配置失败: %w", err)
		}
	}

	m.settings = settings
	return m, nil
}

// getConfigDir 获取配置文件目录
// Windows: %APPDATA%/RecordDesktop
// macOS: ~/Library/Application Support/RecordDesktop
// Linux: ~/.config/RecordDesktop
func getConfigDir(appName string) (string, error) {
	// 优先使用环境变量
	if appData := os.Getenv("APPDATA"); appData != "" {
		return filepath.Join(appData, appName), nil
	}

	// macOS 和 Linux
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户主目录失败: %w", err)
	}

	// macOS
	if _, err := os.Stat(filepath.Join(homeDir, "Library")); err == nil {
		return filepath.Join(homeDir, "Library", "Application Support", appName), nil
	}

	// Linux
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		configDir = filepath.Join(homeDir, ".config")
	}
	return filepath.Join(configDir, appName), nil
}

// loadFromFile 从文件加载配置
func (m *Manager) loadFromFile() (*AppSettings, error) {
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return nil, err
	}

	var settings AppSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &settings, nil
}

// saveToFile 保存配置到文件
func (m *Manager) saveToFile(settings *AppSettings) error {
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(m.filePath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

// GetSettings 获取当前设置（返回副本）
func (m *Manager) GetSettings() (*AppSettings, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 返回深拷贝，防止外部修改
	data, err := json.Marshal(m.settings)
	if err != nil {
		return nil, fmt.Errorf("序列化设置失败: %w", err)
	}

	var copy AppSettings
	if err := json.Unmarshal(data, &copy); err != nil {
		return nil, fmt.Errorf("反序列化设置失败: %w", err)
	}

	return &copy, nil
}

// UpdateSettings 更新完整设置
func (m *Manager) UpdateSettings(settings *AppSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.saveToFile(settings); err != nil {
		return err
	}

	m.settings = settings

	// 触发回调
	if m.onChange != nil {
		go m.onChange(settings)
	}

	return nil
}

// GetRecordingSettings 获取录制设置
func (m *Manager) GetRecordingSettings() RecordingSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.Recording
}

// UpdateRecordingSettings 更新录制设置
func (m *Manager) UpdateRecordingSettings(recording RecordingSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.settings.Recording = recording
	return m.saveToFile(m.settings)
}

// GetAudioSettings 获取音频设置
func (m *Manager) GetAudioSettings() AudioSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.Audio
}

// UpdateAudioSettings 更新音频设置
func (m *Manager) UpdateAudioSettings(audio AudioSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.settings.Audio = audio
	return m.saveToFile(m.settings)
}

// GetVideoSettings 获取视频设置
func (m *Manager) GetVideoSettings() VideoSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.Video
}

// UpdateVideoSettings 更新视频设置
func (m *Manager) UpdateVideoSettings(video VideoSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.settings.Video = video
	return m.saveToFile(m.settings)
}

// GetHotkeySettings 获取热键设置
func (m *Manager) GetHotkeySettings() HotkeySettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.Hotkey
}

// UpdateHotkeySettings 更新热键设置
func (m *Manager) UpdateHotkeySettings(hotkey HotkeySettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.settings.Hotkey = hotkey
	return m.saveToFile(m.settings)
}

// GetGeneralSettings 获取通用设置
func (m *Manager) GetGeneralSettings() GeneralSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.General
}

// UpdateGeneralSettings 更新通用设置
func (m *Manager) UpdateGeneralSettings(general GeneralSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.settings.General = general
	return m.saveToFile(m.settings)
}

// GetOutputSettings 获取输出设置
func (m *Manager) GetOutputSettings() OutputSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.Output
}

// UpdateOutputSettings 更新输出设置
func (m *Manager) UpdateOutputSettings(output OutputSettings) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.settings.Output = output
	return m.saveToFile(m.settings)
}

// SetOnChangeCallback 设置变更回调函数
func (m *Manager) SetOnChangeCallback(callback func(*AppSettings)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onChange = callback
}

// ResetToDefault 恢复默认设置
func (m *Manager) ResetToDefault() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	defaults := DefaultSettings()
	if err := m.saveToFile(defaults); err != nil {
		return err
	}

	m.settings = defaults

	if m.onChange != nil {
		go m.onChange(defaults)
	}

	return nil
}

// GetSettingsJSON 获取设置的JSON字符串（用于前端展示）
func (m *Manager) GetSettingsJSON() (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	data, err := json.MarshalIndent(m.settings, "", "  ")
	if err != nil {
		return "", fmt.Errorf("序列化设置失败: %w", err)
	}

	return string(data), nil
}

// UpdateSettingsFromJSON 从JSON字符串更新设置（用于前端提交）
func (m *Manager) UpdateSettingsFromJSON(jsonStr string) error {
	var settings AppSettings
	if err := json.Unmarshal([]byte(jsonStr), &settings); err != nil {
		return fmt.Errorf("解析设置JSON失败: %w", err)
	}

	return m.UpdateSettings(&settings)
}

// GetConfigFilePath 获取配置文件路径（用于调试和日志）
func (m *Manager) GetConfigFilePath() string {
	return m.filePath
}
