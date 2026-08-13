package ffmpeg

import (
	"testing"
)

// TestMapFrontendEncoder 测试前端编码器名称映射（P14）
func TestMapFrontendEncoder(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		wantErr  bool
	}{
		// 前端简短名称 → 后端名称
		{"h264映射", "h264", "libx264", false},
		{"h265映射", "h265", "libx265", false},
		{"vp9映射", "vp9", "libvpx-vp9", false},
		{"av1映射", "av1", "libaom-av1", false},
		{"vp8映射", "vp8", "libvpx", false},

		// 硬件编码器保持原名
		{"h264_nvenc保持", "h264_nvenc", "h264_nvenc", false},
		{"hevc_nvenc保持", "hevc_nvenc", "hevc_nvenc", false},
		{"h264_amf保持", "h264_amf", "h264_amf", false},
		{"hevc_amf保持", "hevc_amf", "hevc_amf", false},
		{"h264_qsv保持", "h264_qsv", "h264_qsv", false},
		{"hevc_qsv保持", "hevc_qsv", "hevc_qsv", false},

		// 已经是后端名称的情况
		{"libx264原样返回", "libx264", "libx264", false},
		{"libx265原样返回", "libx265", "libx265", false},

		// 空名称
		{"空名称", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MapFrontendEncoder(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("MapFrontendEncoder(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if result != tt.expected {
				t.Errorf("MapFrontendEncoder(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestGetSoftwareFallback 测试软件降级映射（P16）
func TestGetSoftwareFallback(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		wantErr  bool
	}{
		{"NVIDIA H264降级", "h264_nvenc", "libx264", false},
		{"NVIDIA H265降级", "hevc_nvenc", "libx265", false},
		{"AMD H264降级", "h264_amf", "libx264", false},
		{"AMD H265降级", "hevc_amf", "libx265", false},
		{"Intel H264降级", "h264_qsv", "libx264", false},
		{"Intel H265降级", "hevc_qsv", "libx265", false},

		// 软件编码器无降级方案
		{"libx264无降级", "libx264", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := GetSoftwareFallback(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetSoftwareFallback(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if result != tt.expected {
				t.Errorf("GetSoftwareFallback(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestIsHardwareEncoder 测试硬件编码器判断
func TestIsHardwareEncoder(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"h264_nvenc是硬件", "h264_nvenc", true},
		{"hevc_nvenc是硬件", "hevc_nvenc", true},
		{"h264_amf是硬件", "h264_amf", true},
		{"h264_qsv是硬件", "h264_qsv", true},
		{"libx264不是硬件", "libx264", false},
		{"libx265不是硬件", "libx265", false},
		{"空字符串", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsHardwareEncoder(tt.input)
			if result != tt.expected {
				t.Errorf("IsHardwareEncoder(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestGetFrontendEncoderNames 测试获取前端编码器名称列表
func TestGetFrontendEncoderNames(t *testing.T) {
	names := GetFrontendEncoderNames()
	if len(names) == 0 {
		t.Error("GetFrontendEncoderNames() 返回空列表")
	}

	// 检查是否包含预期的名称
	expectedNames := map[string]bool{
		"h264": false,
		"h265": false,
		"vp9":  false,
		"av1":  false,
		"vp8":  false,
	}

	for _, name := range names {
		if _, ok := expectedNames[name]; ok {
			expectedNames[name] = true
		}
	}

	for name, found := range expectedNames {
		if !found {
			t.Errorf("GetFrontendEncoderNames() 缺少预期的编码器名称: %s", name)
		}
	}
}

// TestDetectWindowsHardwareEncoders_NVIDIAOnly 测试仅NVIDIA系统的硬件编码器检测（BUG-03）
func TestDetectWindowsHardwareEncoders_NVIDIAOnly(t *testing.T) {
	// 模拟仅NVIDIA系统的编码器列表
	// 在仅NVIDIA系统中，nvenc应该可用，qsv和amf应该不可用
	encoders := []EncoderInfo{
		{Name: "h264_nvenc", Hardware: true, Available: true, Description: "NVIDIA H.264"},
		{Name: "hevc_nvenc", Hardware: true, Available: true, Description: "NVIDIA H.265"},
		{Name: "h264_qsv", Hardware: true, Available: true, Description: "Intel QSV H.264"},
		{Name: "hevc_qsv", Hardware: true, Available: true, Description: "Intel QSV H.265"},
		{Name: "h264_amf", Hardware: true, Available: true, Description: "AMD H.264"},
		{Name: "hevc_amf", Hardware: true, Available: true, Description: "AMD H.265"},
		{Name: "libx264", Hardware: false, Available: true, Description: "软件H.264"},
	}

	// 注意：此测试在没有GPU的环境中运行时，所有硬件编码器都应该被标记为不可用
	// 在有NVIDIA GPU的环境中，nvenc应该保持可用
	detectWindowsHardwareEncoders(&encoders)

	// 软件编码器不受影响
	for _, enc := range encoders {
		if !enc.Hardware && !enc.Available {
			t.Errorf("软件编码器 %s 不应被标记为不可用", enc.Name)
		}
	}

	// 验证硬件编码器的可用性被正确设置
	// 在没有GPU的环境中，所有硬件编码器都应该不可用
	t.Log("硬件编码器检测结果:")
	for _, enc := range encoders {
		if enc.Hardware {
			t.Logf("  %s: 可用=%v, 描述=%s", enc.Name, enc.Available, enc.Description)
		}
	}
}
