package ffmpeg

import (
	"testing"
)

// TestDetectEncoders 测试编码器检测
func TestDetectEncoders(t *testing.T) {
	detector := NewDetector()

	encoders, err := detector.GetAvailableEncoders()
	if err != nil {
		t.Fatalf("检测编码器失败: %v", err)
	}

	if len(encoders) == 0 {
		t.Fatal("未检测到任何编码器")
	}

	t.Logf("检测到 %d 个编码器:", len(encoders))
	for _, enc := range encoders {
		t.Logf("  [%s] %s (可用: %v, 硬件: %v) - %s",
			enc.Name, enc.DisplayName, enc.Available, enc.Hardware, enc.Description)
	}
}

// TestSoftwareEncoder 测试软件编码器可用性
func TestSoftwareEncoder(t *testing.T) {
	detector := NewDetector()

	// 测试 libx264
	ok, err := detector.TestEncoder("libx264")
	if err != nil {
		t.Errorf("libx264 测试失败: %v", err)
	}
	if !ok {
		t.Error("libx264 不可用")
	}
	t.Logf("libx264: 可用=%v", ok)
}

// TestSoftwareEncoderH265 测试H.265软件编码器
func TestSoftwareEncoderH265(t *testing.T) {
	detector := NewDetector()

	ok, err := detector.TestEncoder("libx265")
	if err != nil {
		t.Errorf("libx265 测试失败: %v", err)
	}
	if !ok {
		t.Error("libx265 不可用")
	}
	t.Logf("libx265: 可用=%v", ok)
}

// TestHardwareEncoderNVENC 测试NVIDIA硬件编码器
func TestHardwareEncoderNVENC(t *testing.T) {
	detector := NewDetector()

	ok, err := detector.TestEncoder("h264_nvenc")
	if err != nil {
		t.Logf("h264_nvenc 测试失败（可能无NVIDIA GPU）: %v", err)
	}
	t.Logf("h264_nvenc: 可用=%v", ok)
}

// TestHardwareEncoderQSV 测试Intel QSV硬件编码器
func TestHardwareEncoderQSV(t *testing.T) {
	detector := NewDetector()

	ok, err := detector.TestEncoder("h264_qsv")
	if err != nil {
		t.Logf("h264_qsv 测试失败（可能无Intel核显）: %v", err)
	}
	t.Logf("h264_qsv: 可用=%v", ok)
}

// TestHardwareEncoderAMF 测试AMD硬件编码器
func TestHardwareEncoderAMF(t *testing.T) {
	detector := NewDetector()

	ok, err := detector.TestEncoder("h264_amf")
	if err != nil {
		t.Logf("h264_amf 测试失败（可能无AMD GPU）: %v", err)
	}
	t.Logf("h264_amf: 可用=%v", ok)
}

// TestEncoderFallback 测试编码器降级逻辑
func TestEncoderFallback(t *testing.T) {
	detector := NewDetector()

	recommended, err := detector.GetRecommendedEncoder()
	if err != nil {
		t.Fatalf("获取推荐编码器失败: %v", err)
	}

	t.Logf("推荐编码器: %s (%s) - 硬件: %v",
		recommended.Name, recommended.DisplayName, recommended.Hardware)

	if !recommended.Available {
		t.Error("推荐的编码器不可用")
	}
}

// TestEncoderCacheClear 测试编码器缓存清除
func TestEncoderCacheClear(t *testing.T) {
	detector := NewDetector()

	// 第一次检测
	encoders1, err := detector.GetAvailableEncoders()
	if err != nil {
		t.Fatalf("第一次检测失败: %v", err)
	}

	// 清除缓存
	detector.ClearCache()

	// 第二次检测
	encoders2, err := detector.GetAvailableEncoders()
	if err != nil {
		t.Fatalf("第二次检测失败: %v", err)
	}

	if len(encoders1) != len(encoders2) {
		t.Errorf("缓存清除后编码器数量不一致: %d vs %d", len(encoders1), len(encoders2))
	}
}
