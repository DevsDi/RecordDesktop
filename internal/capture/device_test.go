package capture

import (
	"encoding/json"
	"testing"
)

// TestEnumerateAll 测试枚举所有设备
func TestEnumerateAll(t *testing.T) {
	de := NewDeviceEnumerator()
	devices, err := de.EnumerateAll()
	if err != nil {
		t.Fatalf("枚举设备失败: %v", err)
	}

	// 打印设备列表
	data, _ := json.MarshalIndent(devices, "", "  ")
	t.Logf("设备列表:\n%s", string(data))

	// 验证返回了设备列表
	if devices == nil {
		t.Fatal("设备列表为nil")
	}

	// 打印各类设备数量
	t.Logf("屏幕: %d 个", len(devices.Screens))
	t.Logf("窗口: %d 个", len(devices.Windows))
	t.Logf("音频输入: %d 个", len(devices.AudioInputs))
	t.Logf("音频输出: %d 个", len(devices.AudioOutputs))

	// 验证至少有一个屏幕
	if len(devices.Screens) == 0 {
		t.Error("未检测到屏幕设备")
	}

	// 验证音频设备
	if len(devices.AudioInputs) == 0 && len(devices.AudioOutputs) == 0 {
		t.Log("警告: 未检测到任何音频设备")
	}
}

// TestGetScreenList 测试获取屏幕列表
func TestGetScreenList(t *testing.T) {
	de := NewDeviceEnumerator()
	screens, err := de.GetScreenList()
	if err != nil {
		t.Fatalf("获取屏幕列表失败: %v", err)
	}

	t.Logf("屏幕列表 (%d 个):", len(screens))
	for i, s := range screens {
		t.Logf("  [%d] %s (%s) - %dx%d", i, s.Name, s.Description, s.Width, s.Height)
	}

	if len(screens) == 0 {
		t.Error("未检测到屏幕")
	}
}

// TestGetWindowList 测试获取窗口列表
func TestGetWindowList(t *testing.T) {
	de := NewDeviceEnumerator()
	windows, err := de.GetWindowList()
	if err != nil {
		t.Fatalf("获取窗口列表失败: %v", err)
	}

	t.Logf("窗口列表 (%d 个):", len(windows))
	for i, w := range windows {
		if i < 10 { // 只显示前10个
			t.Logf("  [%d] %s (ID: %s)", i, w.Name, w.ID)
		}
	}
	if len(windows) > 10 {
		t.Logf("  ... 还有 %d 个窗口", len(windows)-10)
	}
}

// TestGetAudioInputList 测试获取音频输入设备列表
func TestGetAudioInputList(t *testing.T) {
	de := NewDeviceEnumerator()
	inputs, err := de.GetAudioInputList()
	if err != nil {
		t.Fatalf("获取音频输入设备列表失败: %v", err)
	}

	t.Logf("音频输入设备 (%d 个):", len(inputs))
	for i, d := range inputs {
		t.Logf("  [%d] %s (default: %v)", i, d.Name, d.IsDefault)
	}
}

// TestGetAudioOutputList 测试获取音频输出设备列表
func TestGetAudioOutputList(t *testing.T) {
	de := NewDeviceEnumerator()
	outputs, err := de.GetAudioOutputList()
	if err != nil {
		t.Fatalf("获取音频输出设备列表失败: %v", err)
	}

	t.Logf("音频输出设备 (%d 个):", len(outputs))
	for i, d := range outputs {
		t.Logf("  [%d] %s (loopback: %v)", i, d.Name, d.IsLoopback)
	}
}

// TestRefreshDevices 测试刷新设备列表
func TestRefreshDevices(t *testing.T) {
	de := NewDeviceEnumerator()

	// 第一次获取
	devices1, err := de.EnumerateAll()
	if err != nil {
		t.Fatalf("第一次枚举设备失败: %v", err)
	}

	// 刷新
	devices2, err := de.RefreshDevices()
	if err != nil {
		t.Fatalf("刷新设备失败: %v", err)
	}

	// 验证两次结果一致（设备数量应该相同）
	if len(devices1.Screens) != len(devices2.Screens) {
		t.Errorf("屏幕数量不一致: %d vs %d", len(devices1.Screens), len(devices2.Screens))
	}
}

// TestCachedDeviceList 测试缓存的设备列表
func TestCachedDeviceList(t *testing.T) {
	de := NewDeviceEnumerator()

	// 先枚举一次
	_, err := de.EnumerateAll()
	if err != nil {
		t.Fatalf("枚举设备失败: %v", err)
	}

	// 获取缓存
	cached := de.GetCachedDeviceList()
	if cached == nil {
		t.Fatal("缓存的设备列表为nil")
	}

	t.Logf("缓存的设备数量 - 屏幕: %d, 窗口: %d, 音频输入: %d, 音频输出: %d",
		len(cached.Screens), len(cached.Windows), len(cached.AudioInputs), len(cached.AudioOutputs))
}
