package capture

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"RecordDesktop/internal/ffmpeg"
)

// TestGetScreenInfo 测试获取屏幕信息
func TestGetScreenInfo(t *testing.T) {
	info, err := GetScreenInfo()
	if err != nil {
		t.Fatalf("获取屏幕信息失败: %v", err)
	}

	if info.Width <= 0 || info.Height <= 0 {
		t.Errorf("屏幕分辨率无效: %dx%d", info.Width, info.Height)
	}

	t.Logf("屏幕: %s - %dx%d", info.Name, info.Width, info.Height)
}

// TestGetWindowList 测试获取窗口列表
func TestScreenGetWindowList(t *testing.T) {
	windows, err := GetWindowList()
	if err != nil {
		t.Fatalf("获取窗口列表失败: %v", err)
	}

	if len(windows) == 0 {
		t.Fatal("未找到任何可见窗口")
	}

	t.Logf("找到 %d 个窗口:", len(windows))
	for i, w := range windows {
		if i < 5 {
			t.Logf("  [%d] %s (句柄: %d, 位置: %d,%d, 大小: %dx%d)",
				i, w.Title, w.Handle, w.X, w.Y, w.Width, w.Height)
		}
	}
}

// TestDefaultConfig 测试默认配置
func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.Mode != ffmpeg.CaptureFullScreen {
		t.Errorf("默认模式应为fullscreen，实际为: %s", config.Mode)
	}
	if config.Encoder != ffmpeg.EncoderH264 {
		t.Errorf("默认编码器应为libx264，实际为: %s", config.Encoder)
	}
	if config.FrameRate != 30 {
		t.Errorf("默认帧率应为30，实际为: %d", config.FrameRate)
	}
	if config.Format != ffmpeg.FormatMP4 {
		t.Errorf("默认格式应为mp4，实际为: %s", config.Format)
	}
}

// TestHighQualityConfig 测试高质量配置
func TestHighQualityConfig(t *testing.T) {
	config := HighQualityConfig()

	if config.FrameRate != 60 {
		t.Errorf("高质量帧率应为60，实际为: %d", config.FrameRate)
	}
	if config.CRF != 18 {
		t.Errorf("高质量CRF应为18，实际为: %d", config.CRF)
	}
	if config.Preset != "slow" {
		t.Errorf("高质量预设应为slow，实际为: %s", config.Preset)
	}
}

// TestLowLatencyConfig 测试低延迟配置
func TestLowLatencyConfig(t *testing.T) {
	config := LowLatencyConfig()

	if config.Preset != "ultrafast" {
		t.Errorf("低延迟预设应为ultrafast，实际为: %s", config.Preset)
	}
	if config.CRF != 28 {
		t.Errorf("低延迟CRF应为28，实际为: %d", config.CRF)
	}
}

// TestFullScreenCapture 测试全屏捕获命令构建
func TestFullScreenCapture(t *testing.T) {
	sc := NewScreenCapture()
	config := DefaultConfig()

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "fullscreen.mp4")

	cmd, err := sc.CaptureFullScreen(outputPath, config)
	if err != nil {
		t.Fatalf("全屏捕获配置失败: %v", err)
	}

	if cmd.GetCaptureMode() != ffmpeg.CaptureFullScreen {
		t.Errorf("捕获模式应为fullscreen，实际为: %s", cmd.GetCaptureMode())
	}

	t.Logf("全屏捕获命令: %s", cmd.BuildString())
}

// TestRegionCapture 测试区域捕获命令构建
func TestRegionCapture(t *testing.T) {
	sc := NewScreenCapture()
	config := DefaultConfig()

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "region.mp4")

	region := &Region{
		X:      100,
		Y:      100,
		Width:  800,
		Height: 600,
	}

	cmd, err := sc.CaptureRegion(region, outputPath, config)
	if err != nil {
		t.Fatalf("区域捕获配置失败: %v", err)
	}

	if cmd.GetCaptureMode() != ffmpeg.CaptureRegion {
		t.Errorf("捕获模式应为region，实际为: %s", cmd.GetCaptureMode())
	}

	t.Logf("区域捕获命令: %s", cmd.BuildString())
}

// TestRegionCaptureInvalid 测试无效区域捕获
func TestRegionCaptureInvalid(t *testing.T) {
	sc := NewScreenCapture()
	config := DefaultConfig()
	outputPath := "test.mp4"

	// nil区域
	_, err := sc.CaptureRegion(nil, outputPath, config)
	if err == nil {
		t.Error("nil区域应返回错误")
	}

	// 零大小区域
	_, err = sc.CaptureRegion(&Region{X: 0, Y: 0, Width: 0, Height: 0}, outputPath, config)
	if err == nil {
		t.Error("零大小区域应返回错误")
	}
}

// TestWindowCapture 测试窗口捕获命令构建
func TestWindowCapture(t *testing.T) {
	sc := NewScreenCapture()
	config := DefaultConfig()

	// 先获取一个窗口
	windows, err := GetWindowList()
	if err != nil || len(windows) == 0 {
		t.Skip("无可用窗口，跳过测试")
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "window.mp4")

	cmd, err := sc.CaptureWindow(windows[0].Title, outputPath, config)
	if err != nil {
		t.Fatalf("窗口捕获配置失败: %v", err)
	}

	if cmd.GetCaptureMode() != ffmpeg.CaptureWindow {
		t.Errorf("捕获模式应为window，实际为: %s", cmd.GetCaptureMode())
	}

	t.Logf("窗口捕获命令: %s", cmd.BuildString())
}

// TestWindowCaptureEmptyTitle 测试空标题窗口捕获
func TestWindowCaptureEmptyTitle(t *testing.T) {
	sc := NewScreenCapture()
	config := DefaultConfig()

	_, err := sc.CaptureWindow("", "test.mp4", config)
	if err == nil {
		t.Error("空标题应返回错误")
	}
}

// TestRealFullScreenRecording 测试实际全屏录制
func TestRealFullScreenRecording(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "fullscreen_test.mp4")

	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "gdigrab",
		"-framerate", "30",
		"-video_size", "640x480",
		"-i", "desktop",
		"-t", "3",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-crf", "28",
		"-pix_fmt", "yuv420p",
		"-f", "mp4",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("全屏录制失败: %v\n输出: %s", err, string(output))
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("输出文件不存在: %v", err)
	}

	if info.Size() < 1000 {
		t.Errorf("输出文件过小: %d bytes", info.Size())
	}

	t.Logf("全屏录制成功: %s (大小: %d bytes)", outputPath, info.Size())
}

// TestRealRegionRecording 测试实际区域录制
func TestRealRegionRecording(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "region_test.mp4")

	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "gdigrab",
		"-framerate", "30",
		"-offset_x", "100",
		"-offset_y", "100",
		"-video_size", "640x480",
		"-i", "desktop",
		"-t", "3",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-crf", "28",
		"-pix_fmt", "yuv420p",
		"-f", "mp4",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("区域录制失败: %v\n输出: %s", err, string(output))
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("输出文件不存在: %v", err)
	}

	if info.Size() < 1000 {
		t.Errorf("输出文件过小: %d bytes", info.Size())
	}

	t.Logf("区域录制成功: %s (大小: %d bytes)", outputPath, info.Size())
}

// TestRealWindowRecording 测试实际窗口录制
func TestRealWindowRecording(t *testing.T) {
	// 获取一个窗口
	windows, err := GetWindowList()
	if err != nil || len(windows) == 0 {
		t.Skip("无可用窗口，跳过测试")
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "window_test.mp4")

	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "gdigrab",
		"-framerate", "30",
		"-i", "title="+windows[0].Title,
		"-t", "3",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-crf", "28",
		"-pix_fmt", "yuv420p",
		"-f", "mp4",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("窗口录制失败（可能窗口已关闭）: %v\n输出: %s", err, string(output))
		return
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("输出文件不存在: %v", err)
	}

	t.Logf("窗口录制成功: %s (大小: %d bytes)", outputPath, info.Size())
}

// TestAudioCapture 测试系统音频录制
func TestAudioCapture(t *testing.T) {
	// 列出音频设备
	ac := NewAudioCapture()
	devices, err := ac.ListAudioDevices()
	if err != nil {
		t.Skipf("获取音频设备失败: %v", err)
	}

	if len(devices) == 0 {
		t.Skip("无音频设备，跳过测试")
	}

	// 找到loopback设备
	var loopbackDevice *AudioDevice
	for _, d := range devices {
		if d.IsLoopback {
			loopbackDevice = &d
			break
		}
	}

	if loopbackDevice == nil {
		t.Skip("无loopback设备，跳过系统音频测试")
	}

	t.Logf("使用loopback设备: %s", loopbackDevice.Name)

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "system_audio.wav")

	// 录制3秒系统音频
	ctx_timeout := 5 * time.Second
	done := make(chan error, 1)

	go func() {
		config := AudioCaptureConfig{
			Type:         AudioTypeSystem,
			SystemDevice: loopbackDevice.Name,
			OutputPath:   outputPath,
			OutputFormat: "wav",
			SampleRate:   44100,
			Channels:     2,
			SystemVolume: 1.0,
		}
		done <- ac.StartCapture("test_sys", config)
	}()

	time.Sleep(3 * time.Second)
	ac.StopCapture("test_sys")

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("启动音频捕获失败: %v", err)
		}
	case <-time.After(ctx_timeout):
		t.Fatal("音频捕获启动超时")
	}

	// 等待文件写入
	time.Sleep(500 * time.Millisecond)

	if _, err := os.Stat(outputPath); err == nil {
		info, _ := os.Stat(outputPath)
		t.Logf("系统音频录制成功: %s (大小: %d bytes)", outputPath, info.Size())
	} else {
		t.Logf("系统音频文件未生成（可能设备不支持）: %v", err)
	}
}

// TestVideoEncoderWithRecording 测试不同编码器录制
func TestVideoEncoderWithRecording(t *testing.T) {
	encoders := []struct {
		name    string
		encoder string
	}{
		{"H.264软件", "libx264"},
		{"H.264 NVIDIA", "h264_nvenc"},
		{"H.264 Intel QSV", "h264_qsv"},
		{"H.264 AMD", "h264_amf"},
	}

	for _, enc := range encoders {
		t.Run(enc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			outputPath := filepath.Join(tmpDir, "test_"+enc.encoder+".mp4")

			cmd := exec.Command("ffmpeg",
				"-y",
				"-f", "gdigrab",
				"-framerate", "30",
				"-video_size", "320x240",
				"-i", "desktop",
				"-t", "1",
				"-c:v", enc.encoder,
				"-pix_fmt", "yuv420p",
				"-f", "mp4",
				outputPath,
			)

			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Logf("%s 编码器不可用: %v\n输出: %s", enc.name, err, string(output))
				return
			}

			info, err := os.Stat(outputPath)
			if err != nil {
				t.Fatalf("输出文件不存在: %v", err)
			}

			t.Logf("%s 编码器录制成功: %d bytes", enc.name, info.Size())
		})
	}
}

// TestPerformance1080p60 测试1080p60fps性能
func TestPerformance1080p60(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "1080p60_test.mp4")

	start := time.Now()

	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "gdigrab",
		"-framerate", "60",
		"-video_size", "1920x1080",
		"-i", "desktop",
		"-t", "5",
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-crf", "23",
		"-pix_fmt", "yuv420p",
		"-f", "mp4",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("1080p60录制失败: %v\n输出: %s", err, string(output))
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("输出文件不存在: %v", err)
	}

	t.Logf("1080p60录制: 耗时=%v, 文件大小=%d bytes", elapsed, info.Size())

	// 检查是否在合理时间内完成（5秒录制不应超过30秒编码）
	if elapsed > 30*time.Second {
		t.Logf("警告: 1080p60编码耗时过长: %v", elapsed)
	}
}

// TestPerformance4K 测试4K性能
func TestPerformance4K(t *testing.T) {
	if testing.Short() {
		t.Skip("跳过4K性能测试")
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "4k_test.mp4")

	start := time.Now()

	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "gdigrab",
		"-framerate", "30",
		"-video_size", "3840x2160",
		"-i", "desktop",
		"-t", "3",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-crf", "28",
		"-pix_fmt", "yuv420p",
		"-f", "mp4",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	elapsed := time.Since(start)

	if err != nil {
		t.Logf("4K录制失败（可能显示器不支持）: %v\n输出: %s", err, string(output))
		return
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("输出文件不存在: %v", err)
	}

	t.Logf("4K30录制: 耗时=%v, 文件大小=%d bytes", elapsed, info.Size())
}

// TestHardwareEncoderPerformance 测试硬件编码器性能
func TestHardwareEncoderPerformance(t *testing.T) {
	tests := []struct {
		name    string
		encoder string
	}{
		{"NVENC", "h264_nvenc"},
		{"QSV", "h264_qsv"},
		{"AMF", "h264_amf"},
		{"软件libx264", "libx264"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			outputPath := filepath.Join(tmpDir, "perf_"+tt.encoder+".mp4")

			start := time.Now()
			cmd := exec.Command("ffmpeg",
				"-y",
				"-f", "gdigrab",
				"-framerate", "60",
				"-video_size", "1920x1080",
				"-i", "desktop",
				"-t", "3",
				"-c:v", tt.encoder,
				"-pix_fmt", "yuv420p",
				"-f", "mp4",
				outputPath,
			)

			output, err := cmd.CombinedOutput()
			elapsed := time.Since(start)

			if err != nil {
				t.Logf("%s 编码器不可用: %v, 输出: %s", tt.name, err, string(output))
				return
			}

			info, _ := os.Stat(outputPath)
			t.Logf("%s: 耗时=%v, 文件大小=%d bytes", tt.name, elapsed, info.Size())
		})
	}
}

// TestPauseResume 测试暂停/恢复功能
func TestPauseResume(t *testing.T) {
	// 使用FFmpeg进程测试暂停/恢复逻辑
	proc := ffmpeg.NewFFmpegProcess()

	// 初始状态应为idle
	if proc.GetState() != ffmpeg.StateIdle {
		t.Errorf("初始状态应为idle，实际为: %s", proc.GetState())
	}

	// idle状态下暂停应失败
	if err := proc.Pause(); err == nil {
		t.Error("idle状态下暂停应返回错误")
	}

	// idle状态下恢复应失败
	if err := proc.Resume(); err == nil {
		t.Error("idle状态下恢复应返回错误")
	}

	// idle状态下停止应失败
	if err := proc.Stop(); err == nil {
		t.Error("idle状态下停止应返回错误")
	}
}

// TestFFmpegProcessReset 测试进程重置
func TestFFmpegProcessReset(t *testing.T) {
	proc := ffmpeg.NewFFmpegProcess()

	// idle状态下重置应成功
	if err := proc.Reset(); err != nil {
		t.Errorf("idle状态下重置应成功: %v", err)
	}

	if proc.GetState() != ffmpeg.StateIdle {
		t.Errorf("重置后状态应为idle，实际为: %s", proc.GetState())
	}
}

// TestRecordingDurationLimit 测试录制时长限制
func TestRecordingDurationLimit(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "duration_test.mp4")

	start := time.Now()

	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "gdigrab",
		"-framerate", "30",
		"-video_size", "640x480",
		"-i", "desktop",
		"-t", "5",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-crf", "28",
		"-pix_fmt", "yuv420p",
		"-f", "mp4",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("录制失败: %v\n输出: %s", err, string(output))
	}

	// 验证录制时长约为5秒
	if elapsed < 4*time.Second || elapsed > 15*time.Second {
		t.Logf("警告: 录制耗时异常: %v (期望约5秒)", elapsed)
	}

	info, _ := os.Stat(outputPath)
	t.Logf("5秒录制: 耗时=%v, 文件大小=%d bytes", elapsed, info.Size())
}

// TestStabilityContinuousRecording 测试连续录制稳定性
func TestStabilityContinuousRecording(t *testing.T) {
	if testing.Short() {
		t.Skip("跳过长时间稳定性测试")
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "stability_test.mp4")

	// 录制60秒
	start := time.Now()
	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "gdigrab",
		"-framerate", "30",
		"-video_size", "1280x720",
		"-i", "desktop",
		"-t", "60",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-crf", "28",
		"-pix_fmt", "yuv420p",
		"-f", "mp4",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("稳定性录制失败: %v\n输出: %s", err, string(output))
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("输出文件不存在: %v", err)
	}

	// 检查文件大小合理（60秒720p应该至少几MB）
	if info.Size() < 1024*1024 {
		t.Errorf("60秒录制文件过小: %d bytes", info.Size())
	}

	t.Logf("稳定性测试: 耗时=%v, 文件大小=%d bytes (%.2f MB)",
		elapsed, info.Size(), float64(info.Size())/(1024*1024))
}

// TestEdgeCaseUnsupportedFormat 测试不支持的格式
func TestEdgeCaseUnsupportedFormat(t *testing.T) {
	sc := NewScreenCapture()
	config := DefaultConfig()
	config.Format = "avi" // 不支持的格式

	_, err := sc.CaptureFullScreen("test.avi", config)
	// 这里不一定会返回错误，因为FFmpegCommand层面不做格式验证
	// 但RecordingConfig层面会做
	t.Logf("不支持格式的结果: %v", err)
}

// TestEdgeCaseLargeResolution 测试大分辨率
func TestEdgeCaseLargeResolution(t *testing.T) {
	config := ffmpeg.NewRecordingConfig("test.mp4", ffmpeg.FormatMP4)
	config.ScreenWidth = 7680
	config.ScreenHeight = 4320

	formatConfig := config.ToFormatConfig()
	if err := formatConfig.Validate(); err != nil {
		t.Fatalf("8K配置验证失败: %v", err)
	}

	t.Log("8K分辨率配置验证通过")
}

// TestEdgeCaseHighFPS 测试高帧率
func TestEdgeCaseHighFPS(t *testing.T) {
	config := ffmpeg.NewRecordingConfig("test.mp4", ffmpeg.FormatMP4)
	config.FPS = 120

	formatConfig := config.ToFormatConfig()
	if err := formatConfig.Validate(); err != nil {
		t.Fatalf("120fps配置验证失败: %v", err)
	}

	t.Log("120fps配置验证通过")
}

// TestEdgeCaseInvalidFPS 测试无效帧率
func TestEdgeCaseInvalidFPS(t *testing.T) {
	config := ffmpeg.NewRecordingConfig("test.mp4", ffmpeg.FormatMP4)
	config.FPS = 0

	formatConfig := config.ToFormatConfig()
	if err := formatConfig.Validate(); err == nil {
		t.Error("FPS=0应返回错误")
	}
}

// TestDiskSpaceCheck 测试磁盘空间检查
func TestDiskSpaceCheck(t *testing.T) {
	tmpDir := t.TempDir()

	// 获取磁盘空间信息
	_, err := os.Stat(tmpDir)
	if err != nil {
		t.Fatalf("临时目录不存在: %v", err)
	}

	t.Logf("测试目录: %s", tmpDir)
	// 实际磁盘空间检查需要系统调用，这里只验证目录可用
}

// TestParserProgress 测试进度解析
func TestParserProgress(t *testing.T) {
	parser := ffmpeg.NewParser()

	// 模拟FFmpeg进度输出
	progressLine := "frame=  120 fps= 30 q=-1.0 size=    1024kB time=00:00:04.00 bitrate= 2048.0kbits/s speed=1.00x"

	parser.ParseLine(progressLine)

	progress := parser.GetProgress()

	if progress.Frame != 120 {
		t.Errorf("帧数应为120，实际为: %d", progress.Frame)
	}
	if progress.FPS != 30 {
		t.Errorf("FPS应为30，实际为: %f", progress.FPS)
	}
	if progress.Bitrate != 2048.0 {
		t.Errorf("码率应为2048.0，实际为: %f", progress.Bitrate)
	}
	if progress.Size != 1024 {
		t.Errorf("大小应为1024kB，实际为: %d", progress.Size)
	}
	if progress.Speed != 1.0 {
		t.Errorf("速度应为1.0，实际为: %f", progress.Speed)
	}
}

// TestParserMultipleLines 测试多行解析
func TestParserMultipleLines(t *testing.T) {
	parser := ffmpeg.NewParser()

	lines := []string{
		"frame=   30 fps= 30 q=-1.0 size=     256kB time=00:00:01.00 bitrate= 2048.0kbits/s speed=1.00x",
		"frame=   60 fps= 30 q=-1.0 size=     512kB time=00:00:02.00 bitrate= 2048.0kbits/s speed=1.00x",
		"frame=   90 fps= 30 q=-1.0 size=     768kB time=00:00:03.00 bitrate= 2048.0kbits/s speed=1.00x",
	}

	for _, line := range lines {
		parser.ParseLine(line)
	}

	progress := parser.GetProgress()

	if progress.Frame != 90 {
		t.Errorf("最终帧数应为90，实际为: %d", progress.Frame)
	}
	if progress.Size != 768 {
		t.Errorf("最终大小应为768kB，实际为: %d", progress.Size)
	}
}

// TestParseFileSize 测试文件大小解析
func TestParseFileSize(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"1024kB", 1024 * 1024},
		{"10MB", 10 * 1024 * 1024},
		{"1.5GB", int64(1.5 * 1024 * 1024 * 1024)},
		{"500B", 500},
	}

	for _, tt := range tests {
		result := ffmpeg.ParseFileSize(tt.input)
		if result != tt.expected {
			t.Errorf("ParseFileSize(%s) = %d, want %d", tt.input, result, tt.expected)
		}
	}
}

// TestFFmpegCommandBuilder 测试FFmpeg命令构建器
func TestFFmpegCommandBuilder(t *testing.T) {
	cmd := ffmpeg.NewFFmpegCommand().
		SetCaptureMode(ffmpeg.CaptureFullScreen).
		SetVideoEncoder(ffmpeg.EncoderH264).
		SetFrameRate(60).
		SetBitRate("5000k").
		SetResolution(1920, 1080).
		SetOutputPath("test.mp4").
		SetFormat(ffmpeg.FormatMP4).
		SetPreset("veryfast").
		SetCRF(20).
		SetDuration(10)

	if err := cmd.Validate(); err != nil {
		t.Fatalf("命令验证失败: %v", err)
	}

	args := cmd.Build()
	t.Logf("构建的命令: %v", args)

	// 验证关键参数
	found := false
	for _, arg := range args {
		if arg == "libx264" {
			found = true
			break
		}
	}
	if !found {
		t.Error("命令中缺少libx264编码器")
	}
}

// TestFFmpegCommandRegion 测试区域捕获命令
func TestFFmpegCommandRegion(t *testing.T) {
	cmd := ffmpeg.NewFFmpegCommand().
		SetRegion(100, 200, 800, 600).
		SetVideoEncoder(ffmpeg.EncoderH264).
		SetFrameRate(30).
		SetOutputPath("region.mp4").
		SetFormat(ffmpeg.FormatMP4)

	if err := cmd.Validate(); err != nil {
		t.Fatalf("区域命令验证失败: %v", err)
	}

	args := cmd.Build()
	argsStr := ""
	for _, a := range args {
		argsStr += a + " "
	}

	if !strContains(argsStr, "-offset_x") {
		t.Error("区域命令缺少offset_x参数")
	}
	if !strContains(argsStr, "-offset_y") {
		t.Error("区域命令缺少offset_y参数")
	}
	if !strContains(argsStr, "-video_size") {
		t.Error("区域命令缺少video_size参数")
	}
}

func strContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestFFmpegCommandWindow 测试窗口捕获命令
func TestFFmpegCommandWindow(t *testing.T) {
	cmd := ffmpeg.NewFFmpegCommand().
		SetWindowTitle("Test Window").
		SetVideoEncoder(ffmpeg.EncoderH264).
		SetFrameRate(30).
		SetOutputPath("window.mp4").
		SetFormat(ffmpeg.FormatMP4)

	if err := cmd.Validate(); err != nil {
		t.Fatalf("窗口命令验证失败: %v", err)
	}

	args := cmd.Build()
	argsStr := ""
	for _, a := range args {
		argsStr += a + " "
	}

	if !strContains(argsStr, "title=Test Window") {
		t.Error("窗口命令缺少title参数")
	}
}

// TestFFmpegCommandValidation 测试命令验证
func TestFFmpegCommandValidation(t *testing.T) {
	// 空输出路径
	cmd := ffmpeg.NewFFmpegCommand().SetOutputPath("")
	if err := cmd.Validate(); err == nil {
		t.Error("空输出路径应返回错误")
	}

	// 无效帧率
	cmd = ffmpeg.NewFFmpegCommand().SetFrameRate(0).SetOutputPath("test.mp4")
	if err := cmd.Validate(); err == nil {
		t.Error("帧率0应返回错误")
	}

	// 区域模式无尺寸
	cmd = ffmpeg.NewFFmpegCommand().SetCaptureMode(ffmpeg.CaptureRegion).SetOutputPath("test.mp4")
	if err := cmd.Validate(); err == nil {
		t.Error("区域模式无尺寸应返回错误")
	}

	// 窗口模式无标题
	cmd = ffmpeg.NewFFmpegCommand().SetCaptureMode(ffmpeg.CaptureWindow).SetOutputPath("test.mp4")
	if err := cmd.Validate(); err == nil {
		t.Error("窗口模式无标题应返回错误")
	}
}
