package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestDefaultSettings 测试默认设置
func TestDefaultSettings(t *testing.T) {
	settings := DefaultSettings()

	// 验证录制设置
	if settings.Recording.Mode != "screen" {
		t.Errorf("默认录制模式应为screen，实际为: %s", settings.Recording.Mode)
	}
	if settings.Recording.FrameRate != 30 {
		t.Errorf("默认帧率应为30，实际为: %d", settings.Recording.FrameRate)
	}

	// 验证视频设置
	if settings.Video.Encoder != "libx264" {
		t.Errorf("默认视频编码器应为libx264，实际为: %s", settings.Video.Encoder)
	}
	if settings.Video.Width != 1920 || settings.Video.Height != 1080 {
		t.Errorf("默认分辨率应为1920x1080，实际为: %dx%d", settings.Video.Width, settings.Video.Height)
	}

	// 验证音频设置
	if settings.Audio.Encoder != "aac" {
		t.Errorf("默认音频编码器应为aac，实际为: %s", settings.Audio.Encoder)
	}
	if settings.Audio.Bitrate != "128k" {
		t.Errorf("默认音频码率应为128k，实际为: %s", settings.Audio.Bitrate)
	}

	// 验证热键设置
	if settings.Hotkey.StartStop != "F9" {
		t.Errorf("默认开始/停止热键应为F9，实际为: %s", settings.Hotkey.StartStop)
	}
	if settings.Hotkey.PauseResume != "F10" {
		t.Errorf("默认暂停/恢复热键应为F10，实际为: %s", settings.Hotkey.PauseResume)
	}

	// 验证输出设置
	if settings.Output.Format != "mp4" {
		t.Errorf("默认输出格式应为mp4，实际为: %s", settings.Output.Format)
	}
}

// TestManagerCreate 测试创建设置管理器
func TestManagerCreate(t *testing.T) {
	// 使用临时目录
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, err := NewManager("TestApp")
	if err != nil {
		t.Fatalf("创建设置管理器失败: %v", err)
	}

	settings, err := mgr.GetSettings()
	if err != nil {
		t.Fatalf("获取设置失败: %v", err)
	}
	if settings == nil {
		t.Fatal("设置不应为nil")
	}
}

// TestManagerSaveLoad 测试设置保存和加载
func TestManagerSaveLoad(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	// 创建管理器
	mgr, err := NewManager("TestApp")
	if err != nil {
		t.Fatalf("创建设置管理器失败: %v", err)
	}

	// 修改设置
	settings, err := mgr.GetSettings()
	if err != nil {
		t.Fatalf("获取设置失败: %v", err)
	}
	settings.Video.Encoder = "h264_nvenc"
	settings.Video.Width = 3840
	settings.Video.Height = 2160
	settings.Recording.FrameRate = 60

	// 保存
	if err := mgr.UpdateSettings(settings); err != nil {
		t.Fatalf("保存设置失败: %v", err)
	}

	// 重新创建管理器（模拟重启）
	mgr2, err := NewManager("TestApp")
	if err != nil {
		t.Fatalf("重新创建设置管理器失败: %v", err)
	}

	// 验证设置已持久化
	loaded, err := mgr2.GetSettings()
	if err != nil {
		t.Fatalf("获取设置失败: %v", err)
	}
	if loaded.Video.Encoder != "h264_nvenc" {
		t.Errorf("视频编码器应为h264_nvenc，实际为: %s", loaded.Video.Encoder)
	}
	if loaded.Video.Width != 3840 {
		t.Errorf("视频宽度应为3840，实际为: %d", loaded.Video.Width)
	}
	if loaded.Recording.FrameRate != 60 {
		t.Errorf("帧率应为60，实际为: %d", loaded.Recording.FrameRate)
	}
}

// TestManagerUpdateRecordingSettings 测试更新录制设置
func TestManagerUpdateRecordingSettings(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	newRecording := RecordingSettings{
		Mode:               "region",
		FrameRate:          60,
		CaptureCursor:      false,
		CaptureSystemAudio: true,
		CaptureMicrophone:  true,
		Countdown:          5,
	}

	if err := mgr.UpdateRecordingSettings(newRecording); err != nil {
		t.Fatalf("更新录制设置失败: %v", err)
	}

	loaded := mgr.GetRecordingSettings()
	if loaded.Mode != "region" {
		t.Errorf("录制模式应为region，实际为: %s", loaded.Mode)
	}
	if loaded.FrameRate != 60 {
		t.Errorf("帧率应为60，实际为: %d", loaded.FrameRate)
	}
}

// TestManagerUpdateVideoSettings 测试更新视频设置
func TestManagerUpdateVideoSettings(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	newVideo := VideoSettings{
		Encoder:          "h264_nvenc",
		Width:            3840,
		Height:           2160,
		Bitrate:          "10000k",
		KeyframeInterval: 2,
		Preset:           "medium",
		CRF:              20,
		PixelFormat:      "yuv420p",
	}

	if err := mgr.UpdateVideoSettings(newVideo); err != nil {
		t.Fatalf("更新视频设置失败: %v", err)
	}

	loaded := mgr.GetVideoSettings()
	if loaded.Encoder != "h264_nvenc" {
		t.Errorf("视频编码器应为h264_nvenc，实际为: %s", loaded.Encoder)
	}
	if loaded.Width != 3840 || loaded.Height != 2160 {
		t.Errorf("分辨率应为3840x2160，实际为: %dx%d", loaded.Width, loaded.Height)
	}
}

// TestManagerUpdateAudioSettings 测试更新音频设置
func TestManagerUpdateAudioSettings(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	newAudio := AudioSettings{
		SystemAudioDevice:  "立体声混音",
		MicrophoneDevice:   "麦克风",
		SystemAudioVolume:  80,
		MicrophoneVolume:   60,
		Encoder:            "aac",
		Bitrate:            "192k",
		SampleRate:         48000,
		Channels:           2,
	}

	if err := mgr.UpdateAudioSettings(newAudio); err != nil {
		t.Fatalf("更新音频设置失败: %v", err)
	}

	loaded := mgr.GetAudioSettings()
	if loaded.SystemAudioDevice != "立体声混音" {
		t.Errorf("系统音频设备应为立体声混音，实际为: %s", loaded.SystemAudioDevice)
	}
	if loaded.Bitrate != "192k" {
		t.Errorf("音频码率应为192k，实际为: %s", loaded.Bitrate)
	}
}

// TestManagerUpdateOutputSettings 测试更新输出设置
func TestManagerUpdateOutputSettings(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	newOutput := OutputSettings{
		OutputDir:        "D:\\Recordings",
		FileNameTemplate: "REC_{date}_{time}",
		Format:           "mkv",
		SplitByTime:      30,
		SplitBySize:      500,
		MaxDiskSpace:     10,
	}

	if err := mgr.UpdateOutputSettings(newOutput); err != nil {
		t.Fatalf("更新输出设置失败: %v", err)
	}

	loaded := mgr.GetOutputSettings()
	if loaded.Format != "mkv" {
		t.Errorf("输出格式应为mkv，实际为: %s", loaded.Format)
	}
	if loaded.SplitByTime != 30 {
		t.Errorf("按时间分割应为30，实际为: %d", loaded.SplitByTime)
	}
}

// TestManagerResetToDefault 测试恢复默认设置
func TestManagerResetToDefault(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	// 修改设置
	video := mgr.GetVideoSettings()
	video.Encoder = "h264_nvenc"
	mgr.UpdateVideoSettings(video)

	// 恢复默认
	if err := mgr.ResetToDefault(); err != nil {
		t.Fatalf("恢复默认设置失败: %v", err)
	}

	// 验证已恢复
	loaded := mgr.GetVideoSettings()
	if loaded.Encoder != "libx264" {
		t.Errorf("恢复后视频编码器应为libx264，实际为: %s", loaded.Encoder)
	}
}

// TestManagerJSON 测试JSON序列化/反序列化
func TestManagerJSON(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	// 获取JSON
	jsonStr, err := mgr.GetSettingsJSON()
	if err != nil {
		t.Fatalf("获取设置JSON失败: %v", err)
	}

	// 验证是有效JSON
	var settings AppSettings
	if err := json.Unmarshal([]byte(jsonStr), &settings); err != nil {
		t.Fatalf("JSON解析失败: %v", err)
	}

	// 修改JSON
	settings.Video.Encoder = "libx265"
	newJSON, _ := json.Marshal(settings)

	// 从JSON更新
	if err := mgr.UpdateSettingsFromJSON(string(newJSON)); err != nil {
		t.Fatalf("从JSON更新设置失败: %v", err)
	}

	// 验证更新成功
	loaded := mgr.GetVideoSettings()
	if loaded.Encoder != "libx265" {
		t.Errorf("视频编码器应为libx265，实际为: %s", loaded.Encoder)
	}
}

// TestManagerConfigFilePath 测试配置文件路径
func TestManagerConfigFilePath(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	path := mgr.GetConfigFilePath()
	if path == "" {
		t.Error("配置文件路径不应为空")
	}

	// 验证文件存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("配置文件不存在: %s", path)
	}

	// 验证文件在正确的目录
	expectedDir := filepath.Join(tmpDir, "TestApp")
	if filepath.Dir(path) != expectedDir {
		t.Errorf("配置文件目录不匹配: %s vs %s", filepath.Dir(path), expectedDir)
	}
}

// TestManagerSettingsIsolation 测试设置隔离（返回副本）
func TestManagerSettingsIsolation(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	// 获取设置并修改
	settings1, err := mgr.GetSettings()
	if err != nil {
		t.Fatalf("获取设置失败: %v", err)
	}
	settings1.Video.Encoder = "modified"

	// 再次获取，不应被修改
	settings2, err := mgr.GetSettings()
	if err != nil {
		t.Fatalf("获取设置失败: %v", err)
	}
	if settings2.Video.Encoder == "modified" {
		t.Error("设置应返回副本，不应被外部修改影响")
	}
}

// TestHotkeySettings 测试热键设置
func TestHotkeySettings(t *testing.T) {
	settings := DefaultSettings()

	// 验证默认热键
	if settings.Hotkey.StartStop != "F9" {
		t.Errorf("默认开始/停止热键应为F9")
	}
	if settings.Hotkey.PauseResume != "F10" {
		t.Errorf("默认暂停/恢复热键应为F10")
	}
	if settings.Hotkey.Screenshot != "F11" {
		t.Errorf("默认截图热键应为F11")
	}
	if settings.Hotkey.TogglePanel != "F12" {
		t.Errorf("默认面板热键应为F12")
	}
}

// TestGeneralSettings 测试通用设置
func TestGeneralSettings(t *testing.T) {
	settings := DefaultSettings()

	if settings.General.Language != "zh-CN" {
		t.Errorf("默认语言应为zh-CN，实际为: %s", settings.General.Language)
	}
	if settings.General.Theme != "system" {
		t.Errorf("默认主题应为system，实际为: %s", settings.General.Theme)
	}
	if settings.General.AutoStart {
		t.Error("默认不应开机自启")
	}
	if !settings.General.ShowNotifications {
		t.Error("默认应显示通知")
	}
}

// TestMouseHighlightSettings 测试鼠标高亮设置
func TestMouseHighlightSettings(t *testing.T) {
	settings := DefaultSettings()

	if settings.Recording.MouseHighlight.Enabled {
		t.Error("默认不应启用鼠标高亮")
	}
	if settings.Recording.MouseHighlight.Color != "#FF0000" {
		t.Errorf("默认高亮颜色应为#FF0000，实际为: %s", settings.Recording.MouseHighlight.Color)
	}
	if settings.Recording.MouseHighlight.Size != 20 {
		t.Errorf("默认高亮大小应为20，实际为: %d", settings.Recording.MouseHighlight.Size)
	}
}

// TestOutputSettings 测试输出设置
func TestOutputSettings(t *testing.T) {
	settings := DefaultSettings()

	if settings.Output.FileNameTemplate != "RecordDesktop_{date}_{time}" {
		t.Errorf("默认文件名模板不匹配: %s", settings.Output.FileNameTemplate)
	}
	if settings.Output.SplitByTime != 0 {
		t.Errorf("默认不应按时间分割")
	}
	if settings.Output.SplitBySize != 0 {
		t.Errorf("默认不应按大小分割")
	}
	if settings.Output.MaxDiskSpace != 0 {
		t.Errorf("默认不限制磁盘空间")
	}
}

// TestInvalidJSON 测试无效JSON处理
func TestInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	// 无效JSON
	err := mgr.UpdateSettingsFromJSON("invalid json")
	if err == nil {
		t.Error("无效JSON应返回错误")
	}
}
