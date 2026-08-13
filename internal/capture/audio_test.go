package capture

import (
	"strings"
	"testing"
)

// TestParseAudioDevices 测试解析音频设备列表
func TestParseAudioDevices(t *testing.T) {
	// 模拟 FFmpeg dshow 输出
	testOutput := `[in#0 @ 000002e2ba3bea40] Could not enumerate video devices (or none found).
[in#0 @ 000002e2ba3bea40] "立体声混音 (Realtek High Definition Audio)" (audio)
[in#0 @ 000002e2ba3bea40]   Alternative name "@device_cm_{33D9A762-90C8-11D0-BD43-00A0C911CE86}\wave_{990C9558-659B-4E58-8AFC-5A882BA8ED84}"
[in#0 @ 000002e2ba3bea40] "麦克风 (Realtek High Definition Audio)" (audio)
[in#0 @ 000002e2ba3bea40]   Alternative name "@device_cm_{33D9A762-90C8-11D0-BD43-00A0C911CE86}\wave_{12345678-1234-1234-1234-123456789012}"
Error opening input file dummy.`

	devices := parseAudioDevices(testOutput)

	if len(devices) != 2 {
		t.Fatalf("期望2个设备，实际得到 %d 个", len(devices))
	}

	// 检查第一个设备（立体声混音 - 应该是loopback）
	if devices[0].Name != "立体声混音 (Realtek High Definition Audio)" {
		t.Errorf("第一个设备名称错误: %s", devices[0].Name)
	}
	if !devices[0].IsLoopback {
		t.Error("立体声混音应该被标记为loopback设备")
	}
	if devices[0].DeviceType != "audio_output" {
		t.Errorf("立体声混音设备类型应该是audio_output，实际为: %s", devices[0].DeviceType)
	}

	// 检查第二个设备（麦克风 - 应该不是loopback）
	if devices[1].Name != "麦克风 (Realtek High Definition Audio)" {
		t.Errorf("第二个设备名称错误: %s", devices[1].Name)
	}
	if devices[1].IsLoopback {
		t.Error("麦克风不应该被标记为loopback设备")
	}
	if devices[1].DeviceType != "audio_input" {
		t.Errorf("麦克风设备类型应该是audio_input，实际为: %s", devices[1].DeviceType)
	}
}

// TestValidateAudioConfig 测试音频配置验证
func TestValidateAudioConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  AudioCaptureConfig
		wantErr bool
	}{
		{
			name: "有效系统音频配置",
			config: AudioCaptureConfig{
				Type:         AudioTypeSystem,
				SystemDevice: "立体声混音",
				OutputPath:   "test.wav",
			},
			wantErr: false,
		},
		{
			name: "有效麦克风配置",
			config: AudioCaptureConfig{
				Type:             AudioTypeMicrophone,
				MicrophoneDevice: "麦克风",
				OutputPath:       "test.wav",
			},
			wantErr: false,
		},
		{
			name: "有效混合音频配置",
			config: AudioCaptureConfig{
				Type:             AudioTypeMixed,
				SystemDevice:     "立体声混音",
				MicrophoneDevice: "麦克风",
				OutputPath:       "test.wav",
			},
			wantErr: false,
		},
		{
			name: "缺少捕获类型",
			config: AudioCaptureConfig{
				OutputPath: "test.wav",
			},
			wantErr: true,
		},
		{
			name: "系统音频缺少设备",
			config: AudioCaptureConfig{
				Type:       AudioTypeSystem,
				OutputPath: "test.wav",
			},
			wantErr: true,
		},
		{
			name: "麦克风缺少设备",
			config: AudioCaptureConfig{
				Type:       AudioTypeMicrophone,
				OutputPath: "test.wav",
			},
			wantErr: true,
		},
		{
			name: "缺少输出路径",
			config: AudioCaptureConfig{
				Type:         AudioTypeSystem,
				SystemDevice: "立体声混音",
			},
			wantErr: true,
		},
		{
			name: "音量超出范围",
			config: AudioCaptureConfig{
				Type:         AudioTypeSystem,
				SystemDevice: "立体声混音",
				OutputPath:   "test.wav",
				SystemVolume: 1.5,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAudioConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateAudioConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestBuildFFmpegArgs 测试FFmpeg参数构建
func TestBuildFFmpegArgs(t *testing.T) {
	// 测试系统音频参数
	session := &AudioCaptureSession{
		config: AudioCaptureConfig{
			Type:         AudioTypeSystem,
			SystemDevice: "立体声混音 (Realtek High Definition Audio)",
			SampleRate:   48000,
			Channels:     2,
			OutputPath:   "output.wav",
			OutputFormat: "wav",
			SystemVolume: 0.8,
		},
	}

	args := session.buildFFmpegArgs()
	argsStr := strings.Join(args, " ")

	// 验证关键参数
	if !strings.Contains(argsStr, "-f dshow") {
		t.Error("缺少 dshow 格式参数")
	}
	if !strings.Contains(argsStr, "audio=立体声混音 (Realtek High Definition Audio)") {
		t.Error("缺少音频设备参数")
	}
	if !strings.Contains(argsStr, "-ar 48000") {
		t.Error("缺少采样率参数")
	}
	if !strings.Contains(argsStr, "volume=0.80") {
		t.Error("缺少音量调节参数")
	}
}

// TestListAudioDevices 测试实际设备列表获取
func TestListAudioDevices(t *testing.T) {
	ac := NewAudioCapture()
	devices, err := ac.ListAudioDevices()
	if err != nil {
		t.Fatalf("获取设备列表失败: %v", err)
	}

	t.Logf("发现 %d 个音频设备:", len(devices))
	for i, d := range devices {
		t.Logf("  [%d] %s (loopback: %v, type: %s, alt: %s)",
			i, d.Name, d.IsLoopback, d.DeviceType, d.AlternateName)
	}

	// 至少应该检测到一个设备（在有声卡的系统上）
	if len(devices) == 0 {
		t.Log("警告: 未检测到任何音频设备，这可能是因为系统没有声卡或权限不足")
	}
}

// TestBuildMixedAudioArgs 测试混合音频参数构建
func TestBuildMixedAudioArgs(t *testing.T) {
	session := &AudioCaptureSession{
		config: AudioCaptureConfig{
			Type:             AudioTypeMixed,
			SystemDevice:     "立体声混音",
			MicrophoneDevice: "麦克风",
			SampleRate:       48000,
			Channels:         2,
			OutputPath:       "output.wav",
			OutputFormat:     "wav",
			SystemVolume:     0.7,
			MicrophoneVolume: 0.9,
		},
	}

	args := session.buildFFmpegArgs()
	argsStr := strings.Join(args, " ")

	// 验证混合参数
	if !strings.Contains(argsStr, "audio=立体声混音") {
		t.Error("缺少系统音频设备参数")
	}
	if !strings.Contains(argsStr, "audio=麦克风") {
		t.Error("缺少麦克风设备参数")
	}
	if !strings.Contains(argsStr, "amix=inputs=2") {
		t.Error("缺少 amix 混合滤镜")
	}
	if !strings.Contains(argsStr, "volume=0.70") {
		t.Error("缺少系统音频音量参数")
	}
	if !strings.Contains(argsStr, "volume=0.90") {
		t.Error("缺少麦克风音量参数")
	}
}
