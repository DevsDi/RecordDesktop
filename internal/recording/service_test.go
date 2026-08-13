package recording

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"RecordDesktop/internal/ffmpeg"
)

// TestServiceCreate 测试创建录制服务
func TestServiceCreate(t *testing.T) {
	tmpDir := t.TempDir()
	service := NewService(tmpDir)

	if service.GetState() != StateIdle {
		t.Errorf("初始状态应为idle，实际为: %s", service.GetState())
	}
}

// TestServiceGetState 测试获取录制状态
func TestServiceGetState(t *testing.T) {
	tmpDir := t.TempDir()
	service := NewService(tmpDir)

	// 初始状态应为idle
	if service.GetState() != StateIdle {
		t.Errorf("初始状态应为idle，实际为: %s", service.GetState())
	}

	// 测试状态常量的字符串值
	if string(StateIdle) != "idle" {
		t.Errorf("StateIdle字符串应为idle, 实际为: %s", string(StateIdle))
	}
	if string(StateRecording) != "recording" {
		t.Errorf("StateRecording字符串应为recording, 实际为: %s", string(StateRecording))
	}
	if string(StatePaused) != "paused" {
		t.Errorf("StatePaused字符串应为paused, 实际为: %s", string(StatePaused))
	}
	if string(StateStopping) != "stopping" {
		t.Errorf("StateStopping字符串应为stopping, 实际为: %s", string(StateStopping))
	}
}

// TestServiceReset 测试服务重置（通过GetRecordingInfo验证状态清理）
func TestServiceReset(t *testing.T) {
	tmpDir := t.TempDir()
	service := NewService(tmpDir)

	// 初始状态获取录制信息
	info := service.GetRecordingInfo()
	if info.State != StateIdle {
		t.Errorf("初始录制信息状态应为idle，实际为: %s", info.State)
	}

	// 验证初始录制信息各字段
	if info.Frame != 0 {
		t.Errorf("初始帧数应为0，实际为: %d", info.Frame)
	}
	if info.FPS != 0 {
		t.Errorf("初始FPS应为0，实际为: %f", info.FPS)
	}
	if info.OutputPath != "" {
		t.Errorf("初始输出路径应为空，实际为: %s", info.OutputPath)
	}

	// 多次获取录制信息应保持一致
	info2 := service.GetRecordingInfo()
	if info2.State != StateIdle {
		t.Errorf("再次获取状态应为idle，实际为: %s", info2.State)
	}
}

// TestServiceCallbacks 测试回调函数设置
func TestServiceCallbacks(t *testing.T) {
	tmpDir := t.TempDir()
	service := NewService(tmpDir)

	// 设置状态变更回调
	stateCallbackCalled := false
	service.SetStateChangeCallback(func(info RecordingInfo) {
		stateCallbackCalled = true
	})

	// 设置进度回调
	progressCallbackCalled := false
	service.SetProgressCallback(func(info RecordingInfo) {
		progressCallbackCalled = true
	})

	// 设置错误回调
 errorCallbackCalled := false
	service.SetErrorCallback(func(err error) {
	 errorCallbackCalled = true
	})

	// 回调在设置时不应被调用
	if stateCallbackCalled {
		t.Error("设置状态回调时不应触发")
	}
	if progressCallbackCalled {
		t.Error("设置进度回调时不应触发")
	}
	if errorCallbackCalled {
		t.Error("设置错误回调时不应触发")
	}
}

// TestServiceStateTransitions 测试状态转换
func TestServiceStateTransitions(t *testing.T) {
	tmpDir := t.TempDir()
	service := NewService(tmpDir)

	// 初始状态应为idle
	if service.GetState() != StateIdle {
		t.Errorf("初始状态应为idle，实际为: %s", service.GetState())
	}

	// 暂停/恢复/停止在idle状态应返回错误
	if err := service.PauseRecording(); err == nil {
		t.Error("idle状态下暂停应返回错误")
	}
	if err := service.ResumeRecording(); err == nil {
		t.Error("idle状态下恢复应返回错误")
	}
	if _, err := service.StopRecording(); err == nil {
		t.Error("idle状态下停止应返回错误")
	}
}

// TestServiceStartRecordingInvalidConfig 测试无效配置启动录制
func TestServiceStartRecordingInvalidConfig(t *testing.T) {
	tmpDir := t.TempDir()
	service := NewService(tmpDir)

	// 无效帧率
	config := &ffmpeg.RecordingConfig{
		ScreenWidth:  1920,
		ScreenHeight: 1080,
		FPS:          0,
		Format:       ffmpeg.FormatMP4,
		OutputPath:   filepath.Join(tmpDir, "test.mp4"),
		VideoBitrate: "3000k",
		AudioBitrate: "128k",
		Preset:       "veryfast",
		CRF:          23,
		RecordAudio:  true,
	}

	err := service.StartRecording(config)
	if err == nil {
		t.Error("无效帧率配置应返回错误")
	}
}

// TestServiceFormatConfig 测试格式配置验证
func TestServiceFormatConfig(t *testing.T) {
	config := &ffmpeg.RecordingConfig{
		ScreenWidth:  1920,
		ScreenHeight: 1080,
		FPS:          30,
		Format:       ffmpeg.FormatMP4,
		OutputPath:   "test.mp4",
		VideoBitrate: "3000k",
		AudioBitrate: "128k",
		Preset:       "veryfast",
		CRF:          23,
		RecordAudio:  true,
	}

	formatConfig := config.ToFormatConfig()

	if formatConfig.VideoCodec != "libx264" {
		t.Errorf("默认视频编码器应为libx264，实际为: %s", formatConfig.VideoCodec)
	}
	if formatConfig.AudioCodec != "aac" {
		t.Errorf("默认音频编码器应为aac，实际为: %s", formatConfig.AudioCodec)
	}
	if formatConfig.FPS != 30 {
		t.Errorf("帧率应为30，实际为: %d", formatConfig.FPS)
	}
}

// TestServiceBuildArgs 测试参数构建
func TestServiceBuildArgs(t *testing.T) {
	config := &ffmpeg.RecordingConfig{
		ScreenWidth:  1920,
		ScreenHeight: 1080,
		FPS:          60,
		Format:       ffmpeg.FormatMKV,
		OutputPath:   "test.mkv",
		VideoBitrate: "5000k",
		AudioBitrate: "192k",
		Preset:       "medium",
		CRF:          20,
		RecordAudio:  true,
	}

	args := config.BuildArgs()

	// 验证关键参数
	found := false
	for _, arg := range args {
		if arg == "libx264" {
			found = true
			break
		}
	}
	if !found {
		t.Error("参数中缺少libx264编码器")
	}
}

// TestRecordingInfo 测试录制信息结构
func TestRecordingInfo(t *testing.T) {
	info := RecordingInfo{
		State:      StateRecording,
		StartTime:  time.Now(),
		Duration:   "00:01:30",
		Frame:      1800,
		FPS:        30.0,
		Bitrate:    3000.0,
		Size:       1024000,
		Speed:      1.0,
		OutputPath: "test.mp4",
		Format:     "mp4",
	}

	if info.State != StateRecording {
		t.Errorf("状态应为recording，实际为: %s", info.State)
	}
	if info.FPS != 30.0 {
		t.Errorf("FPS应为30.0，实际为: %f", info.FPS)
	}
}

// TestFormatDuration 测试时长格式化
func TestFormatDuration(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{0, "00:00:00"},
		{30 * time.Second, "00:00:30"},
		{1*time.Minute + 30*time.Second, "00:01:30"},
		{1*time.Hour + 2*time.Minute + 3*time.Second, "01:02:03"},
	}

	for _, tt := range tests {
		result := formatDuration(tt.duration)
		if result != tt.expected {
			t.Errorf("formatDuration(%v) = %s, want %s", tt.duration, result, tt.expected)
		}
	}
}

// TestEventEmitter 测试事件发射器
func TestEventEmitter(t *testing.T) {
	emitter := NewEventEmitter()

	// 未设置context时不应panic
	emitter.EmitRecordingState(RecordingInfo{
		State: StateRecording,
	})
	emitter.EmitRecordingProgress(RecordingInfo{
		State: StateRecording,
	})
	emitter.EmitRecordingComplete(OutputFileInfo{
		FileName: "test.mp4",
	})
	emitter.EmitRecordingError(os.ErrNotExist)

	t.Log("事件发射器在无context时不panic，测试通过")
}

// TestFormatFileSize 测试文件大小格式化
func TestFormatFileSize(t *testing.T) {
	tests := []struct {
		bytes    int64
		expected string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1.00 KB"},
		{1024 * 1024, "1.00 MB"},
		{1024 * 1024 * 1024, "1.00 GB"},
	}

	for _, tt := range tests {
		// FormatFileSize 已迁移至 internal/ffmpeg/util.go
		result := ffmpeg.FormatFileSize(tt.bytes)
		if result != tt.expected {
			t.Errorf("FormatFileSize(%d) = %s, want %s", tt.bytes, result, tt.expected)
		}
	}
}
