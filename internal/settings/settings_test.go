package settings

import (
	"os"
	"testing"
)

// TestSettingsDefault 测试默认设置的完整性和正确性
func TestSettingsDefault(t *testing.T) {
	settings := DefaultSettings()

	// 验证设置不为nil
	if settings == nil {
		t.Fatal("默认设置不应为nil")
	}

	// 验证录制设置
	if settings.Recording.Mode != "screen" {
		t.Errorf("默认录制模式应为screen, 实际为: %s", settings.Recording.Mode)
	}
	if settings.Recording.FrameRate != 30 {
		t.Errorf("默认帧率应为30, 实际为: %d", settings.Recording.FrameRate)
	}
	if !settings.Recording.CaptureCursor {
		t.Error("默认应录制鼠标光标")
	}
	if !settings.Recording.CaptureSystemAudio {
		t.Error("默认应录制系统音频")
	}
	if settings.Recording.CaptureMicrophone {
		t.Error("默认不应录制麦克风")
	}
	if settings.Recording.Countdown != 3 {
		t.Errorf("默认倒计时应为3秒, 实际为: %d", settings.Recording.Countdown)
	}

	// 验证音频设置
	if settings.Audio.Encoder != "aac" {
		t.Errorf("默认音频编码器应为aac, 实际为: %s", settings.Audio.Encoder)
	}
	if settings.Audio.Bitrate != "128k" {
		t.Errorf("默认音频码率应为128k, 实际为: %s", settings.Audio.Bitrate)
	}
	if settings.Audio.SampleRate != 44100 {
		t.Errorf("默认采样率应为44100, 实际为: %d", settings.Audio.SampleRate)
	}
	if settings.Audio.Channels != 2 {
		t.Errorf("默认声道数应为2, 实际为: %d", settings.Audio.Channels)
	}

	// 验证视频设置
	if settings.Video.Encoder != "libx264" {
		t.Errorf("默认视频编码器应为libx264, 实际为: %s", settings.Video.Encoder)
	}
	if settings.Video.Width != 1920 || settings.Video.Height != 1080 {
		t.Errorf("默认分辨率应为1920x1080, 实际为: %dx%d", settings.Video.Width, settings.Video.Height)
	}
	if settings.Video.CRF != 23 {
		t.Errorf("默认CRF应为23, 实际为: %d", settings.Video.CRF)
	}
	if settings.Video.Preset != "veryfast" {
		t.Errorf("默认预设应为veryfast, 实际为: %s", settings.Video.Preset)
	}

	// 验证热键设置
	if settings.Hotkey.StartStop != "F9" {
		t.Errorf("默认开始/停止热键应为F9, 实际为: %s", settings.Hotkey.StartStop)
	}
	if settings.Hotkey.PauseResume != "F10" {
		t.Errorf("默认暂停/恢复热键应为F10, 实际为: %s", settings.Hotkey.PauseResume)
	}
	if settings.Hotkey.Screenshot != "F11" {
		t.Errorf("默认截图热键应为F11, 实际为: %s", settings.Hotkey.Screenshot)
	}
	if settings.Hotkey.TogglePanel != "F12" {
		t.Errorf("默认面板热键应为F12, 实际为: %s", settings.Hotkey.TogglePanel)
	}

	// 验证通用设置
	if settings.General.Language != "zh-CN" {
		t.Errorf("默认语言应为zh-CN, 实际为: %s", settings.General.Language)
	}
	if settings.General.Theme != "system" {
		t.Errorf("默认主题应为system, 实际为: %s", settings.General.Theme)
	}
	if settings.General.AutoStart {
		t.Error("默认不应开机自启")
	}
	if !settings.General.MinimizeToTray {
		t.Error("默认应最小化到托盘")
	}
	if !settings.General.ShowNotifications {
		t.Error("默认应显示通知")
	}

	// 验证输出设置
	if settings.Output.Format != "mp4" {
		t.Errorf("默认输出格式应为mp4, 实际为: %s", settings.Output.Format)
	}
	if settings.Output.FileNameTemplate != "RecordDesktop_{date}_{time}" {
		t.Errorf("默认文件名模板不匹配, 实际为: %s", settings.Output.FileNameTemplate)
	}
}

// TestSettingsSaveLoad 测试设置的保存和加载（持久化）
func TestSettingsSaveLoad(t *testing.T) {
	// 使用临时目录作为APPDATA
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	// 创建管理器（首次会生成默认配置文件）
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
	settings.Audio.Bitrate = "192k"
	settings.Output.Format = "mkv"

	// 保存设置
	if err := mgr.UpdateSettings(settings); err != nil {
		t.Fatalf("保存设置失败: %v", err)
	}

	// 重新创建管理器（模拟应用重启）
	mgr2, err := NewManager("TestApp")
	if err != nil {
		t.Fatalf("重新创建设置管理器失败: %v", err)
	}

	// 验证设置已持久化
	loaded, err := mgr2.GetSettings()
	if err != nil {
		t.Fatalf("获取加载后的设置失败: %v", err)
	}

	if loaded.Video.Encoder != "h264_nvenc" {
		t.Errorf("视频编码器应为h264_nvenc, 实际为: %s", loaded.Video.Encoder)
	}
	if loaded.Video.Width != 3840 {
		t.Errorf("视频宽度应为3840, 实际为: %d", loaded.Video.Width)
	}
	if loaded.Video.Height != 2160 {
		t.Errorf("视频高度应为2160, 实际为: %d", loaded.Video.Height)
	}
	if loaded.Recording.FrameRate != 60 {
		t.Errorf("帧率应为60, 实际为: %d", loaded.Recording.FrameRate)
	}
	if loaded.Audio.Bitrate != "192k" {
		t.Errorf("音频码率应为192k, 实际为: %s", loaded.Audio.Bitrate)
	}
	if loaded.Output.Format != "mkv" {
		t.Errorf("输出格式应为mkv, 实际为: %s", loaded.Output.Format)
	}
}

// TestSettingsReset 测试恢复默认设置
func TestSettingsReset(t *testing.T) {
	// 使用临时目录
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	// 创建管理器
	mgr, err := NewManager("TestApp")
	if err != nil {
		t.Fatalf("创建设置管理器失败: %v", err)
	}

	// 修改设置
	video := mgr.GetVideoSettings()
	video.Encoder = "h264_nvenc"
	video.Width = 3840
	video.Height = 2160
	if err := mgr.UpdateVideoSettings(video); err != nil {
		t.Fatalf("更新视频设置失败: %v", err)
	}

	recording := mgr.GetRecordingSettings()
	recording.FrameRate = 60
	recording.Mode = "region"
	if err := mgr.UpdateRecordingSettings(recording); err != nil {
		t.Fatalf("更新录制设置失败: %v", err)
	}

	// 验证修改已生效
	if mgr.GetVideoSettings().Encoder != "h264_nvenc" {
		t.Fatal("修改前验证失败")
	}

	// 恢复默认设置
	if err := mgr.ResetToDefault(); err != nil {
		t.Fatalf("恢复默认设置失败: %v", err)
	}

	// 验证已恢复为默认值
	afterReset := mgr.GetVideoSettings()
	if afterReset.Encoder != "libx264" {
		t.Errorf("重置后视频编码器应为libx264, 实际为: %s", afterReset.Encoder)
	}
	if afterReset.Width != 1920 || afterReset.Height != 1080 {
		t.Errorf("重置后分辨率应为1920x1080, 实际为: %dx%d", afterReset.Width, afterReset.Height)
	}

	afterRecording := mgr.GetRecordingSettings()
	if afterRecording.FrameRate != 30 {
		t.Errorf("重置后帧率应为30, 实际为: %d", afterRecording.FrameRate)
	}
	if afterRecording.Mode != "screen" {
		t.Errorf("重置后录制模式应为screen, 实际为: %s", afterRecording.Mode)
	}

	// 验证重置持久化（模拟重启）
	mgr2, err := NewManager("TestApp")
	if err != nil {
		t.Fatalf("重新创建管理器失败: %v", err)
	}
	persisted := mgr2.GetVideoSettings()
	if persisted.Encoder != "libx264" {
		t.Errorf("持久化后视频编码器应为libx264, 实际为: %s", persisted.Encoder)
	}
}

// TestSettingsIsolation 测试设置隔离（返回副本不影响原设置）
func TestSettingsIsolation(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	// 获取设置并修改副本
	settings1, err := mgr.GetSettings()
	if err != nil {
		t.Fatalf("获取设置失败: %v", err)
	}
	settings1.Video.Encoder = "modified_encoder"

	// 再次获取设置，不应被上一次的修改影响
	settings2, err := mgr.GetSettings()
	if err != nil {
		t.Fatalf("再次获取设置失败: %v", err)
	}
	if settings2.Video.Encoder == "modified_encoder" {
		t.Error("设置应返回副本，外部修改不应影响内部状态")
	}
}

// TestSettingsPartialUpdate 测试部分设置更新不影响其他设置
func TestSettingsPartialUpdate(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	// 只更新视频设置
	newVideo := VideoSettings{
		Encoder:          "libx265",
		Width:            2560,
		Height:           1440,
		Bitrate:          "8000k",
		KeyframeInterval: 2,
		Preset:           "medium",
		CRF:              22,
		PixelFormat:      "yuv420p",
	}
	if err := mgr.UpdateVideoSettings(newVideo); err != nil {
		t.Fatalf("更新视频设置失败: %v", err)
	}

	// 验证视频设置已更新
	video := mgr.GetVideoSettings()
	if video.Encoder != "libx265" {
		t.Errorf("视频编码器应为libx265, 实际为: %s", video.Encoder)
	}

	// 验证其他设置未被修改
	audio := mgr.GetAudioSettings()
	if audio.Encoder != "aac" {
		t.Errorf("音频编码器应仍为aac, 实际为: %s", audio.Encoder)
	}

	recording := mgr.GetRecordingSettings()
	if recording.FrameRate != 30 {
		t.Errorf("帧率应仍为30, 实际为: %d", recording.FrameRate)
	}
}

// TestSettingsCallbackOnChange 测试设置变更回调
func TestSettingsCallbackOnChange(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("APPDATA", tmpDir)
	defer os.Unsetenv("APPDATA")

	mgr, _ := NewManager("TestApp")

	// 设置变更回调
	callbackCalled := make(chan *AppSettings, 1)
	mgr.SetOnChangeCallback(func(s *AppSettings) {
		callbackCalled <- s
	})

	// 更新设置触发回调
	newVideo := mgr.GetVideoSettings()
	newVideo.Encoder = "libx265"
	if err := mgr.UpdateVideoSettings(newVideo); err != nil {
		t.Fatalf("更新设置失败: %v", err)
	}
}
