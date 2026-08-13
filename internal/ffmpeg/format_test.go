package ffmpeg

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMP4Format 测试MP4格式输出
func TestMP4Format(t *testing.T) {
	config := NewDefaultFormatConfig(FormatMP4, "test_output.mp4")

	// 验证格式配置
	if err := config.Validate(); err != nil {
		t.Fatalf("MP4配置验证失败: %v", err)
	}

	args := config.BuildFFmpegArgs()
	argsStr := strings.Join(args, " ")

	// 验证MP4相关参数
	if !strings.Contains(argsStr, "-f mp4") {
		t.Error("缺少MP4格式参数")
	}
	if !strings.Contains(argsStr, "-movflags +faststart") {
		t.Error("缺少faststart优化参数")
	}

	t.Log("MP4格式配置验证通过")
}

// TestMKVFormat 测试MKV格式输出
func TestMKVFormat(t *testing.T) {
	config := NewDefaultFormatConfig(FormatMKV, "test_output.mkv")

	// 验证格式配置
	if err := config.Validate(); err != nil {
		t.Fatalf("MKV配置验证失败: %v", err)
	}

	args := config.BuildFFmpegArgs()
	argsStr := strings.Join(args, " ")

	// 验证MKV相关参数
	if !strings.Contains(argsStr, "-f matroska") {
		t.Error("缺少MKV格式参数")
	}

	t.Log("MKV格式配置验证通过")
}

// TestFormatValidationFPS 测试帧率验证
func TestFormatValidationFPS(t *testing.T) {
	tests := []struct {
		name    string
		fps     int
		wantErr bool
	}{
		{"有效帧率30", 30, false},
		{"有效帧率60", 60, false},
		{"有效帧率120", 120, false},
		{"无效帧率0", 0, true},
		{"无效帧率负数", -1, true},
		{"无效帧率超限", 121, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := NewDefaultFormatConfig(FormatMP4, "test.mp4")
			config.FPS = tt.fps
			err := config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("FPS=%d, error=%v, wantErr=%v", tt.fps, err, tt.wantErr)
			}
		})
	}
}

// TestFormatValidationCRF 测试CRF值验证
func TestFormatValidationCRF(t *testing.T) {
	tests := []struct {
		name    string
		crf     int
		wantErr bool
	}{
		{"有效CRF0", 0, false},
		{"有效CRF23", 23, false},
		{"有效CRF51", 51, false},
		{"无效CRF负数", -1, true},
		{"无效CRF超限", 52, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := NewDefaultFormatConfig(FormatMP4, "test.mp4")
			config.CRF = tt.crf
			err := config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("CRF=%d, error=%v, wantErr=%v", tt.crf, err, tt.wantErr)
			}
		})
	}
}

// TestFormatValidationResolution 测试分辨率验证
func TestFormatValidationResolution(t *testing.T) {
	tests := []struct {
		name       string
		resolution string
		wantErr    bool
	}{
		{"有效1080p", "1920x1080", false},
		{"有效720p", "1280x720", false},
		{"有效4K", "3840x2160", false},
		{"无效格式", "1920", true},
		{"无效分隔符", "1920*1080", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := NewDefaultFormatConfig(FormatMP4, "test.mp4")
			config.Resolution = tt.resolution
			err := config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Resolution=%s, error=%v, wantErr=%v", tt.resolution, err, tt.wantErr)
			}
		})
	}
}

// TestIsSupportedFormat 测试格式支持检查
func TestIsSupportedFormat(t *testing.T) {
	tests := []struct {
		format   string
		expected bool
	}{
		{"mp4", true},
		{"MP4", true},
		{"mkv", true},
		{"MKV", true},
		{"avi", false},
		{"webm", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			result := IsSupportedFormat(tt.format)
			if result != tt.expected {
				t.Errorf("IsSupportedFormat(%s) = %v, want %v", tt.format, result, tt.expected)
			}
		})
	}
}

// TestFormatFileExtension 测试文件扩展名
func TestFormatFileExtension(t *testing.T) {
	if FormatMP4.GetFileExtension() != ".mp4" {
		t.Errorf("MP4扩展名错误: %s", FormatMP4.GetFileExtension())
	}
	if FormatMKV.GetFileExtension() != ".mkv" {
		t.Errorf("MKV扩展名错误: %s", FormatMKV.GetFileExtension())
	}
}

// TestFormatMimeType 测试MIME类型
func TestFormatMimeType(t *testing.T) {
	if FormatMP4.GetMimeType() != "video/mp4" {
		t.Errorf("MP4 MIME类型错误: %s", FormatMP4.GetMimeType())
	}
	if FormatMKV.GetMimeType() != "video/x-matroska" {
		t.Errorf("MKV MIME类型错误: %s", FormatMKV.GetMimeType())
	}
}

// TestRealMP4Recording 测试实际MP4录制（短时间）
func TestRealMP4Recording(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test_record.mp4")

	// 使用FFmpeg录制2秒桌面
	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "gdigrab",
		"-framerate", "30",
		"-video_size", "640x480",
		"-i", "desktop",
		"-t", "2",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-crf", "28",
		"-pix_fmt", "yuv420p",
		"-f", "mp4",
		"-movflags", "+faststart",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("MP4录制失败: %v\n输出: %s", err, string(output))
	}

	// 验证文件存在
	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("输出文件不存在: %v", err)
	}

	if info.Size() == 0 {
		t.Error("输出文件大小为0")
	}

	t.Logf("MP4录制成功: %s (大小: %d 字节)", outputPath, info.Size())
}

// TestRealMKVRecording 测试实际MKV录制（短时间）
func TestRealMKVRecording(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test_record.mkv")

	// 使用FFmpeg录制2秒桌面
	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "gdigrab",
		"-framerate", "30",
		"-video_size", "640x480",
		"-i", "desktop",
		"-t", "2",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-crf", "28",
		"-pix_fmt", "yuv420p",
		"-f", "matroska",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("MKV录制失败: %v\n输出: %s", err, string(output))
	}

	// 验证文件存在
	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("输出文件不存在: %v", err)
	}

	if info.Size() == 0 {
		t.Error("输出文件大小为0")
	}

	t.Logf("MKV录制成功: %s (大小: %d 字节)", outputPath, info.Size())
}
