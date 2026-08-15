package hotkey

import (
	"fmt"
	"log"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Windows API 常量
const (
	MOD_ALT      = 0x0001
	MOD_CONTROL  = 0x0002
	MOD_SHIFT    = 0x0004
	MOD_WIN      = 0x0008
	MOD_NOREPEAT = 0x4000
	WM_HOTKEY    = 0x0312

	// hotkeyIDMax Windows API 热键 ID 最大值（0x0000 - 0xBFFF）
	// 超出此范围的 ID 可能导致 RegisterHotKey 失败
	hotkeyIDMax = 0xBFFF
)

// 虚拟键码常量
const (
	VK_F1  = 0x70
	VK_F2  = 0x71
	VK_F3  = 0x72
	VK_F4  = 0x73
	VK_F5  = 0x74
	VK_F6  = 0x75
	VK_F7  = 0x76
	VK_F8  = 0x77
	VK_F9  = 0x78
	VK_F10 = 0x79
	VK_F11 = 0x7A
	VK_F12 = 0x7B
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	pRegisterHotKey   = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	pGetMessageW      = user32.NewProc("GetMessageW")
	pPeekMessageW     = user32.NewProc("PeekMessageW")
)

// HotkeyAction 热键动作类型
type HotkeyAction string

const (
	ActionStartStop   HotkeyAction = "startStop"   // 开始/停止录制
	ActionPauseResume HotkeyAction = "pauseResume"  // 暂停/恢复录制
	ActionScreenshot  HotkeyAction = "screenshot"    // 截图
	ActionTogglePanel HotkeyAction = "togglePanel"   // 显示/隐藏面板
)

// HotkeyHandler 热键处理函数类型
type HotkeyHandler func(action HotkeyAction)

// HotkeyRegistration 热键注册信息
type HotkeyRegistration struct {
	ID       int          // 热键ID
	Action   HotkeyAction // 热键动作
	Mod      uint32       // 修饰键
	VKCode   uint32       // 虚拟键码
	Hotkey   string       // 热键字符串描述
	Handler  HotkeyHandler // 处理函数
}

// Manager 热键管理器
type Manager struct {
	mu              sync.RWMutex
	registrations   map[int]*HotkeyRegistration // 已注册的热键
	actionMap       map[HotkeyAction]*HotkeyRegistration // 动作到注册的映射
	nextID          int                          // 下一个热键ID
	running         bool                         // 是否正在运行
	stopChan        chan struct{}                 // 停止信号
	handler         HotkeyHandler                // 通用处理函数
}

// NewManager 创建热键管理器实例
func NewManager() *Manager {
	return &Manager{
		registrations: make(map[int]*HotkeyRegistration),
		actionMap:     make(map[HotkeyAction]*HotkeyRegistration),
		nextID:        1,
		stopChan:      make(chan struct{}),
	}
}

// SetHandler 设置通用热键处理函数
func (m *Manager) SetHandler(handler HotkeyHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handler = handler
}

// RegisterHotkey 注册全局热键
// hotkeyStr: 热键字符串，如 "F9", "Ctrl+F5", "Alt+Shift+R"
// action: 热键动作
// handler: 可选的特定处理函数，为nil时使用通用处理函数
func (m *Manager) RegisterHotkey(hotkeyStr string, action HotkeyAction, handler HotkeyHandler) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查动作是否已注册
	if _, exists := m.actionMap[action]; exists {
		return fmt.Errorf("动作 %s 已注册热键", action)
	}

	// 解析热键字符串
	mod, vkCode, err := parseHotkeyString(hotkeyStr)
	if err != nil {
		return fmt.Errorf("解析热键字符串失败: %w", err)
	}

	id := m.nextID
	m.nextID++

	// 检查 ID 是否超出 Windows API 限制（0x0000 - 0xBFFF）
	// 超出范围时重置为 1，避免 RegisterHotKey 失败
	if m.nextID > hotkeyIDMax {
		m.nextID = 1
	}

	reg := &HotkeyRegistration{
		ID:      id,
		Action:  action,
		Mod:     mod,
		VKCode:  vkCode,
		Hotkey:  hotkeyStr,
		Handler: handler,
	}

	m.registrations[id] = reg
	m.actionMap[action] = reg

	// 如果管理器正在运行，立即注册热键
	if m.running {
		if err := m.registerSystemHotkey(reg); err != nil {
			delete(m.registrations, id)
			delete(m.actionMap, action)
			return fmt.Errorf("注册系统热键失败: %w", err)
		}
	}

	log.Printf("[热键] 注册热键: %s -> %s (ID: %d)", hotkeyStr, action, id)
	return nil
}

// UnregisterHotkey 注销指定动作的热键
func (m *Manager) UnregisterHotkey(action HotkeyAction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	reg, exists := m.actionMap[action]
	if !exists {
		return fmt.Errorf("动作 %s 未注册热键", action)
	}

	// 如果正在运行，先注销系统热键
	if m.running {
		m.unregisterSystemHotkey(reg)
	}

	delete(m.registrations, reg.ID)
	delete(m.actionMap, action)

	log.Printf("[热键] 注销热键: %s (ID: %d)", action, reg.ID)
	return nil
}

// UpdateHotkey 更新指定动作的热键
func (m *Manager) UpdateHotkey(action HotkeyAction, newHotkeyStr string) error {
	// 先注销旧热键
	if err := m.UnregisterHotkey(action); err != nil {
		// 如果未注册，忽略错误
		if !strings.Contains(err.Error(), "未注册") {
			return err
		}
	}

	// 注册新热键
	return m.RegisterHotkey(newHotkeyStr, action, nil)
}

// Start 启动热键监听
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return fmt.Errorf("热键管理器已在运行")
	}

	m.running = true

	// 启动热键监听 goroutine（注册 + 消息循环必须在同一线程）
	go m.run()

	log.Println("[热键] 热键管理器已启动")
	return nil
}

// run 热键监听主循环（单线程执行）
// 修复：Windows 要求 RegisterHotKey 和消息循环在同一线程，
// 否则 WM_HOTKEY 消息无法被 PeekMessage 捕获，导致热键失效。
// 使用 runtime.LockOSThread 将 goroutine 锁定到固定的 OS 线程。
func (m *Manager) run() {
	// 锁定当前 goroutine 到固定的 OS 线程
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// 在锁定线程上注册所有已配置的热键
	m.mu.Lock()
	for _, reg := range m.registrations {
		if err := m.registerSystemHotkey(reg); err != nil {
			log.Printf("[热键] 注册热键 %s 失败: %v", reg.Hotkey, err)
		}
	}
	m.mu.Unlock()

	// 消息循环（与注册在同一线程）
	m.messageLoop()
}

// Stop 停止热键监听
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return
	}

	m.running = false

	// 注销所有系统热键
	for _, reg := range m.registrations {
		m.unregisterSystemHotkey(reg)
	}

	// 发送停止信号
	close(m.stopChan)
	m.stopChan = make(chan struct{})

	log.Println("[热键] 热键管理器已停止")
}

// registerSystemHotkey 注册系统级热键
// EH-05修复：错误信息包含热键ID、VK码、修饰键等诊断信息
func (m *Manager) registerSystemHotkey(reg *HotkeyRegistration) error {
	ret, _, err := pRegisterHotKey.Call(
		0,
		uintptr(reg.ID),
		uintptr(reg.Mod),
		uintptr(reg.VKCode),
	)
	if ret == 0 {
		return fmt.Errorf("RegisterHotKey失败 (ID=%d, Mod=0x%X, VK=0x%X, Hotkey=%s): %v",
			reg.ID, reg.Mod, reg.VKCode, reg.Hotkey, err)
	}
	return nil
}

// unregisterSystemHotkey 注销系统级热键
func (m *Manager) unregisterSystemHotkey(reg *HotkeyRegistration) {
	pUnregisterHotKey.Call(0, uintptr(reg.ID))
}

// messageLoop Windows消息循环
// 使用PeekMessage非阻塞检查消息，避免GetMessage阻塞导致goroutine无法退出
// P-01优化：使用50ms休眠间隔降低CPU占用（从100次/秒降至20次/秒），热键响应延迟对用户无感知
// 每次循环检查stopChan是否关闭，确保Stop()能及时终止消息循环
func (m *Manager) messageLoop() {
	var msg struct {
		HWnd    uintptr
		Message uint32
		WParam  uintptr
		LParam  uintptr
		Time    uint32
		Pt      struct{ X, Y int32 }
	}

	// PM_REMOVE常量：从消息队列中移除消息
	const PM_REMOVE = 0x0001

	for {
		// 检查停止信号，确保Stop()能及时终止消息循环
		select {
		case <-m.stopChan:
			return
		default:
		}

		// 使用PeekMessage非阻塞检查消息，而非GetMessage阻塞调用
		ret, _, _ := pPeekMessageW.Call(
			uintptr(unsafe.Pointer(&msg)),
			0,
			0,
			0,
			PM_REMOVE,
		)

		if ret == 0 {
			// 没有消息，短暂休眠避免CPU空转
			// P-01优化：使用50ms间隔，降低CPU占用（从100次/秒降至20次/秒）
			// 50ms延迟对用户无感知，热键响应仍然及时
			time.Sleep(50 * time.Millisecond)
			continue
		}

		if msg.Message == WM_HOTKEY {
			m.mu.RLock()
			handler := m.handler
			reg, exists := m.registrations[int(msg.WParam)]
			m.mu.RUnlock()

			if exists {
				// 优先使用特定处理函数
				if reg.Handler != nil {
					go reg.Handler(reg.Action)
				} else if handler != nil {
					go handler(reg.Action)
				}
			}
		}
	}
}

// GetRegisteredHotkeys 获取所有已注册的热键信息
func (m *Manager) GetRegisteredHotkeys() map[string]string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]string)
	for action, reg := range m.actionMap {
		result[string(action)] = reg.Hotkey
	}
	return result
}

// IsRunning 检查热键管理器是否正在运行
func (m *Manager) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.running
}

// parseHotkeyString 解析热键字符串
// 支持格式: "F9", "Ctrl+F5", "Alt+Shift+R", "Ctrl+Alt+Delete"
func parseHotkeyString(hotkeyStr string) (uint32, uint32, error) {
	var mod uint32
	var vkCode uint32

	parts := strings.Split(strings.ToUpper(hotkeyStr), "+")

	for i, part := range parts {
		part = strings.TrimSpace(part)
		if i == len(parts)-1 {
			// 最后一部分是主键
			code, err := getVirtualKeyCode(part)
			if err != nil {
				return 0, 0, err
			}
			vkCode = code
		} else {
			// 前面的部分是修饰键
			switch part {
			case "CTRL", "CONTROL":
				mod |= MOD_CONTROL
			case "ALT":
				mod |= MOD_ALT
			case "SHIFT":
				mod |= MOD_SHIFT
			case "WIN", "SUPER":
				mod |= MOD_WIN
			default:
				return 0, 0, fmt.Errorf("未知的修饰键: %s", part)
			}
		}
	}

	if vkCode == 0 {
		return 0, 0, fmt.Errorf("未指定主键")
	}

	// 添加NOREPEAT标志，防止重复触发
	mod |= MOD_NOREPEAT

	return mod, vkCode, nil
}

// getVirtualKeyCode 获取虚拟键码
func getVirtualKeyCode(key string) (uint32, error) {
	// 功能键
	fKeys := map[string]uint32{
		"F1": VK_F1, "F2": VK_F2, "F3": VK_F3, "F4": VK_F4,
		"F5": VK_F5, "F6": VK_F6, "F7": VK_F7, "F8": VK_F8,
		"F9": VK_F9, "F10": VK_F10, "F11": VK_F11, "F12": VK_F12,
	}

	if code, ok := fKeys[key]; ok {
		return code, nil
	}

	// 字母键 A-Z
	if len(key) == 1 && key[0] >= 'A' && key[0] <= 'Z' {
		return uint32(key[0]), nil
	}

	// 数字键 0-9
	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		return uint32(key[0]), nil
	}

	// 特殊键
	specialKeys := map[string]uint32{
		"SPACE":     0x20,
		"ENTER":     0x0D,
		"RETURN":    0x0D,
		"ESCAPE":    0x1B,
		"ESC":       0x1B,
		"TAB":       0x09,
		"BACKSPACE": 0x08,
		"DELETE":    0x2E,
		"INSERT":    0x2D,
		"HOME":      0x24,
		"END":       0x23,
		"PAGEUP":    0x21,
		"PAGEDOWN":  0x22,
		"UP":        0x26,
		"DOWN":      0x28,
		"LEFT":      0x25,
		"RIGHT":     0x27,
		"PRINTSCREEN": 0x2C,
		"PRISC":     0x2C,
		"NUMPAD0":   0x60,
		"NUMPAD1":   0x61,
		"NUMPAD2":   0x62,
		"NUMPAD3":   0x63,
		"NUMPAD4":   0x64,
		"NUMPAD5":   0x65,
		"NUMPAD6":   0x66,
		"NUMPAD7":   0x67,
		"NUMPAD8":   0x68,
		"NUMPAD9":   0x69,
		"MULTIPLY":  0x6A,
		"ADD":       0x6B,
		"SUBTRACT":  0x6D,
		"DECIMAL":   0x6E,
		"DIVIDE":    0x6F,
	}

	if code, ok := specialKeys[key]; ok {
		return code, nil
	}

	return 0, fmt.Errorf("未知的按键: %s", key)
}
