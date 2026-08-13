package capture

import (
	"encoding/json"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strings"
	"sync"
)

// DeviceType 设备类型
type DeviceType string

const (
	DeviceTypeScreen     DeviceType = "screen"      // 屏幕/显示器
	DeviceTypeWindow     DeviceType = "window"       // 窗口
	DeviceTypeAudioInput DeviceType = "audio_input"  // 音频输入设备（麦克风）
	DeviceTypeAudioOutput DeviceType = "audio_output" // 音频输出设备（系统音频）
)

// Device 设备信息
type Device struct {
	ID           string     `json:"id"`            // 设备唯一标识
	Name         string     `json:"name"`          // 设备显示名称
	Type         DeviceType `json:"type"`          // 设备类型
	Description  string     `json:"description"`   // 设备描述
	IsDefault    bool       `json:"is_default"`    // 是否为默认设备
	AlternateName string    `json:"alternate_name"` // 备用名称（FFmpeg使用）
	Width        int        `json:"width,omitempty"`  // 屏幕宽度（仅屏幕设备）
	Height       int        `json:"height,omitempty"` // 屏幕高度（仅屏幕设备）
	IsLoopback   bool       `json:"is_loopback"`   // 是否为loopback设备
}

// DeviceList 设备列表
type DeviceList struct {
	Screens      []Device `json:"screens"`       // 屏幕列表
	Windows      []Device `json:"windows"`       // 窗口列表
	AudioInputs  []Device `json:"audio_inputs"`  // 音频输入设备列表
	AudioOutputs []Device `json:"audio_outputs"` // 音频输出设备列表
}

// DeviceEnumerator 设备枚举器
type DeviceEnumerator struct {
	mu          sync.RWMutex
	deviceCache *DeviceList
}

// NewDeviceEnumerator 创建设备枚举器
func NewDeviceEnumerator() *DeviceEnumerator {
	return &DeviceEnumerator{}
}

// EnumerateAll 枚举所有设备
// 返回包含屏幕、窗口、音频输入和音频输出设备的完整列表
func (de *DeviceEnumerator) EnumerateAll() (*DeviceList, error) {
	de.mu.Lock()
	defer de.mu.Unlock()

	deviceList := &DeviceList{}

	// 并行枚举各类设备
	var wg sync.WaitGroup
	var errList []error
	var errMu sync.Mutex

	// 枚举屏幕
	wg.Add(1)
	go func() {
		defer wg.Done()
		screens, err := de.enumerateScreens()
		if err != nil {
			errMu.Lock()
			errList = append(errList, fmt.Errorf("枚举屏幕失败: %w", err))
			errMu.Unlock()
			return
		}
		deviceList.Screens = screens
	}()

	// 枚举窗口
	wg.Add(1)
	go func() {
		defer wg.Done()
		windows, err := de.enumerateWindows()
		if err != nil {
			errMu.Lock()
			errList = append(errList, fmt.Errorf("枚举窗口失败: %w", err))
			errMu.Unlock()
			return
		}
		deviceList.Windows = windows
	}()

	// 枚举音频设备
	wg.Add(1)
	go func() {
		defer wg.Done()
		audioInputs, audioOutputs, err := de.enumerateAudioDevices()
		if err != nil {
			errMu.Lock()
			errList = append(errList, fmt.Errorf("枚举音频设备失败: %w", err))
			errMu.Unlock()
			return
		}
		deviceList.AudioInputs = audioInputs
		deviceList.AudioOutputs = audioOutputs
	}()

	wg.Wait()

	if len(errList) > 0 {
		// 部分设备枚举失败，仍然返回已获取的设备列表
		log.Printf("[设备枚举] 部分设备枚举失败: %v", errList)
	}

	// 缓存设备列表
	de.deviceCache = deviceList

	return deviceList, nil
}

// GetCachedDeviceList 获取缓存的设备列表
func (de *DeviceEnumerator) GetCachedDeviceList() *DeviceList {
	de.mu.RLock()
	defer de.mu.RUnlock()
	return de.deviceCache
}

// RefreshDevices 刷新设备列表
func (de *DeviceEnumerator) RefreshDevices() (*DeviceList, error) {
	// 清除缓存
	de.mu.Lock()
	de.deviceCache = nil
	de.mu.Unlock()

	return de.EnumerateAll()
}

// enumerateScreens 枚举屏幕/显示器
// 使用 FFmpeg gdigrab 的 list_devices 功能获取屏幕列表
func (de *DeviceEnumerator) enumerateScreens() ([]Device, error) {
	var screens []Device

	// 使用 PowerShell 获取屏幕信息
	cmd := exec.Command("powershell", "-Command",
		"Get-CimInstance -ClassName Win32_VideoController | Select-Object Name, CurrentHorizontalResolution, CurrentVerticalResolution | ConvertTo-Json",
	)
	output, err := cmd.Output()
	if err != nil {
		log.Printf("[设备枚举] 获取屏幕信息失败: %v", err)
		// 如果 PowerShell 失败，返回默认桌面
		screens = append(screens, Device{
			ID:          "desktop",
			Name:        "整个桌面",
			Type:        DeviceTypeScreen,
			Description: "捕获整个桌面",
			IsDefault:   true,
		})
		return screens, nil
	}

	// 解析 PowerShell 输出
	var controllers []struct {
		Name                       string `json:"Name"`
		CurrentHorizontalResolution int    `json:"CurrentHorizontalResolution"`
		CurrentVerticalResolution   int    `json:"CurrentVerticalResolution"`
	}

	if err := json.Unmarshal(output, &controllers); err != nil {
		// 解析失败时尝试单个对象
		var controller struct {
			Name                       string `json:"Name"`
			CurrentHorizontalResolution int    `json:"CurrentHorizontalResolution"`
			CurrentVerticalResolution   int    `json:"CurrentVerticalResolution"`
		}
		if err2 := json.Unmarshal(output, &controller); err2 == nil {
			controllers = append(controllers, controller)
		}
	}

	if len(controllers) == 0 {
		// 没有获取到屏幕信息，返回默认桌面
		screens = append(screens, Device{
			ID:          "desktop",
			Name:        "整个桌面",
			Type:        DeviceTypeScreen,
			Description: "捕获整个桌面",
			IsDefault:   true,
		})
		return screens, nil
	}

	for i, ctrl := range controllers {
		width := ctrl.CurrentHorizontalResolution
		height := ctrl.CurrentVerticalResolution
		if width == 0 {
			width = 1920
		}
		if height == 0 {
			height = 1080
		}

		screens = append(screens, Device{
			ID:          fmt.Sprintf("screen_%d", i),
			Name:        ctrl.Name,
			Type:        DeviceTypeScreen,
			Description: fmt.Sprintf("%dx%d", width, height),
			IsDefault:   i == 0,
			Width:       width,
			Height:      height,
		})
	}

	// 始终添加"整个桌面"选项
	screens = append(screens, Device{
		ID:          "desktop",
		Name:        "整个桌面",
		Type:        DeviceTypeScreen,
		Description: "捕获所有屏幕组合的桌面",
		IsDefault:   len(controllers) == 0,
	})

	return screens, nil
}

// enumerateWindows 枚举可见窗口
// 使用 PowerShell 获取所有可见窗口的标题和句柄
func (de *DeviceEnumerator) enumerateWindows() ([]Device, error) {
	var windows []Device

	// 使用 PowerShell 获取窗口列表
	psScript := `
Add-Type @"
    using System;
    using System.Runtime.InteropServices;
    using System.Text;
    using System.Collections.Generic;

    public class WindowEnumerator {
        [DllImport("user32.dll")]
        public static extern bool EnumWindows(EnumWindowsProc lpEnumFunc, IntPtr lParam);

        [DllImport("user32.dll", CharSet = CharSet.Auto)]
        public static extern int GetWindowText(IntPtr hWnd, StringBuilder lpString, int nMaxCount);

        [DllImport("user32.dll")]
        public static extern bool IsWindowVisible(IntPtr hWnd);

        [DllImport("user32.dll")]
        public static extern IntPtr GetShellWindow();

        public delegate bool EnumWindowsProc(IntPtr hWnd, IntPtr lParam);

        public static List<string> GetVisibleWindows() {
            var windows = new List<string>();
            IntPtr shellWindow = GetShellWindow();

            EnumWindows((hWnd, lParam) => {
                if (hWnd == shellWindow) return true;
                if (!IsWindowVisible(hWnd)) return true;

                StringBuilder sb = new StringBuilder(256);
                GetWindowText(hWnd, sb, 256);
                string title = sb.ToString();

                if (!string.IsNullOrWhiteSpace(title)) {
                    windows.Add(hWnd.ToInt64() + "|" + title);
                }
                return true;
            }, IntPtr.Zero);

            return windows;
        }
    }
"@

[WindowEnumerator]::GetVisibleWindows() | ForEach-Object {
    $parts = $_ -split '\|', 2
    [PSCustomObject]@{
        Handle = $parts[0]
        Title = $parts[1]
    }
} | ConvertTo-Json
`

	cmd := exec.Command("powershell", "-Command", psScript)
	output, err := cmd.Output()
	if err != nil {
		log.Printf("[设备枚举] 获取窗口列表失败: %v", err)
		return windows, nil
	}

	// 解析输出
	var windowList []struct {
		Handle string `json:"Handle"`
		Title  string `json:"Title"`
	}

	if err := json.Unmarshal(output, &windowList); err != nil {
		// 尝试解析单个窗口
		var single struct {
			Handle string `json:"Handle"`
			Title  string `json:"Title"`
		}
		if err2 := json.Unmarshal(output, &single); err2 == nil && single.Title != "" {
			windowList = append(windowList, single)
		}
	}

	for _, w := range windowList {
		if w.Title == "" {
			continue
		}
		windows = append(windows, Device{
			ID:          fmt.Sprintf("hwnd_%s", w.Handle),
			Name:        w.Title,
			Type:        DeviceTypeWindow,
			Description: fmt.Sprintf("窗口句柄: %s", w.Handle),
			IsDefault:   false,
		})
	}

	return windows, nil
}

// enumerateAudioDevices 枚举音频设备
// 使用 FFmpeg dshow 获取音频输入和输出设备
func (de *DeviceEnumerator) enumerateAudioDevices() ([]Device, []Device, error) {
	var audioInputs []Device
	var audioOutputs []Device

	// 运行 FFmpeg 获取 dshow 设备列表
	cmd := exec.Command("ffmpeg", "-list_devices", "true", "-f", "dshow", "-i", "dummy")
	output, err := cmd.CombinedOutput()
	if err != nil && len(output) == 0 {
		return nil, nil, fmt.Errorf("执行 FFmpeg 设备列表命令失败: %w", err)
	}

	// 解析设备列表
	devices := parseAudioDevicesFromOutput(string(output))

	// 分类设备：loopback设备归为输出设备，其他归为输入设备
	for i, dev := range devices {
		device := Device{
			ID:            fmt.Sprintf("audio_%d", i),
			Name:          dev.Name,
			AlternateName: dev.AlternateName,
			IsLoopback:    dev.IsLoopback,
			IsDefault:     i == 0,
		}

		if dev.IsLoopback {
			device.Type = DeviceTypeAudioOutput
			device.Description = "系统音频输出（loopback）"
			audioOutputs = append(audioOutputs, device)
		} else {
			device.Type = DeviceTypeAudioInput
			device.Description = "音频输入设备"
			audioInputs = append(audioInputs, device)
		}
	}

	return audioInputs, audioOutputs, nil
}

// parseAudioDevicesFromOutput 解析 FFmpeg dshow 设备列表输出
func parseAudioDevicesFromOutput(output string) []AudioDevice {
	var devices []AudioDevice
	lines := strings.Split(output, "\n")

	// 匹配设备行的正则表达式
	deviceRegex := regexp.MustCompile(`"([^"]+)"\s+\(audio\)`)
	altNameRegex := regexp.MustCompile(`"(@device[^"]+)"`)

	var currentDevice *AudioDevice

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// 检查是否是设备行
		if matches := deviceRegex.FindStringSubmatch(line); len(matches) > 1 {
			deviceName := matches[1]
			device := AudioDevice{
				Name:       deviceName,
				DeviceType: "audio_input",
			}
			devices = append(devices, device)
			currentDevice = &devices[len(devices)-1]
			continue
		}

		// 检查是否是备用名称行
		if currentDevice != nil && strings.Contains(line, "Alternative name") {
			if altMatches := altNameRegex.FindStringSubmatch(line); len(altMatches) > 1 {
				currentDevice.AlternateName = altMatches[1]
			}
			currentDevice = nil
		}
	}

	// 根据设备名称判断是否为loopback设备
	loopbackKeywords := []string{"混音", "Stereo Mix", "What U Hear", "Loopback", "Wave Out", "Speakers", "扬声器"}
	for i := range devices {
		nameLower := strings.ToLower(devices[i].Name)
		for _, keyword := range loopbackKeywords {
			if strings.Contains(nameLower, strings.ToLower(keyword)) {
				devices[i].IsLoopback = true
				devices[i].DeviceType = "audio_output"
				break
			}
		}
	}

	return devices
}

// GetScreenList 获取屏幕列表
func (de *DeviceEnumerator) GetScreenList() ([]Device, error) {
	return de.enumerateScreens()
}

// GetWindowList 获取窗口列表
func (de *DeviceEnumerator) GetWindowList() ([]Device, error) {
	return de.enumerateWindows()
}

// GetAudioInputList 获取音频输入设备列表
func (de *DeviceEnumerator) GetAudioInputList() ([]Device, error) {
	audioInputs, _, err := de.enumerateAudioDevices()
	if err != nil {
		return nil, err
	}
	return audioInputs, nil
}

// GetAudioOutputList 获取音频输出设备列表
func (de *DeviceEnumerator) GetAudioOutputList() ([]Device, error) {
	_, audioOutputs, err := de.enumerateAudioDevices()
	if err != nil {
		return nil, err
	}
	return audioOutputs, nil
}
