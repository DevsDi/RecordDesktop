package hotkey

import (
	"testing"
)

// ==================== parseHotkeyString 测试 ====================

func TestParseHotkeyString_StandardFormat(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantMod   uint32
		wantVK    uint32
		wantErr   bool
	}{
		{
			name:    "Ctrl+F9",
			input:   "Ctrl+F9",
			wantMod: MOD_CONTROL | MOD_NOREPEAT,
			wantVK:  VK_F9,
		},
		{
			name:    "Alt+Shift+S",
			input:   "Alt+Shift+S",
			wantMod: MOD_ALT | MOD_SHIFT | MOD_NOREPEAT,
			wantVK:  0x53, // 'S'
		},
		{
			name:    "Ctrl+Alt+Delete",
			input:   "Ctrl+Alt+Delete",
			wantMod: MOD_CONTROL | MOD_ALT | MOD_NOREPEAT,
			wantVK:  0x2E, // VK_DELETE
		},
		{
			name:    "Win+F11",
			input:   "Win+F11",
			wantMod: MOD_WIN | MOD_NOREPEAT,
			wantVK:  VK_F11,
		},
		{
			name:    "Super+R",
			input:   "Super+R",
			wantMod: MOD_WIN | MOD_NOREPEAT,
			wantVK:  0x52, // 'R'
		},
		{
			name:    "Control+Shift+F5",
			input:   "Control+Shift+F5",
			wantMod: MOD_CONTROL | MOD_SHIFT | MOD_NOREPEAT,
			wantVK:  VK_F5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mod, vk, err := parseHotkeyString(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseHotkeyString(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if mod != tt.wantMod {
				t.Errorf("parseHotkeyString(%q) mod = 0x%X, want 0x%X", tt.input, mod, tt.wantMod)
			}
			if vk != tt.wantVK {
				t.Errorf("parseHotkeyString(%q) vk = 0x%X, want 0x%X", tt.input, vk, tt.wantVK)
			}
		})
	}
}

func TestParseHotkeyString_SingleKey(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantMod uint32
		wantVK  uint32
	}{
		{
			name:    "F11",
			input:   "F11",
			wantMod: MOD_NOREPEAT,
			wantVK:  VK_F11,
		},
		{
			name:    "PrintScreen",
			input:   "PrintScreen",
			wantMod: MOD_NOREPEAT,
			wantVK:  0x2C,
		},
		{
			name:    "Space",
			input:   "Space",
			wantMod: MOD_NOREPEAT,
			wantVK:  0x20,
		},
		{
			name:    "Enter",
			input:   "Enter",
			wantMod: MOD_NOREPEAT,
			wantVK:  0x0D,
		},
		{
			name:    "Escape",
			input:   "Escape",
			wantMod: MOD_NOREPEAT,
			wantVK:  0x1B,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mod, vk, err := parseHotkeyString(tt.input)
			if err != nil {
				t.Errorf("parseHotkeyString(%q) unexpected error: %v", tt.input, err)
				return
			}
			if mod != tt.wantMod {
				t.Errorf("parseHotkeyString(%q) mod = 0x%X, want 0x%X", tt.input, mod, tt.wantMod)
			}
			if vk != tt.wantVK {
				t.Errorf("parseHotkeyString(%q) vk = 0x%X, want 0x%X", tt.input, vk, tt.wantVK)
			}
		})
	}
}

func TestParseHotkeyString_InvalidFormat(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "空字符串",
			input: "",
		},
		{
			name:  "仅有修饰键",
			input: "Ctrl+",
		},
		{
			name:  "完全无效的键",
			input: "Ctrl+INVALIDKEY",
		},
		{
			name:  "未知修饰键前缀",
			input: "CtrlAlt+F5",
		},
		{
			name:  "无主键只有修饰键组合",
			input: "Ctrl+Alt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := parseHotkeyString(tt.input)
			if err == nil {
				t.Errorf("parseHotkeyString(%q) expected error, got nil", tt.input)
			}
		})
	}
}

func TestParseHotkeyString_CaseInsensitive(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"小写ctrl+f9", "ctrl+f9"},
		{"大写CTRL+F9", "CTRL+F9"},
		{"混合大小写cTrL+F9", "cTrL+F9"},
		{"小写alt+shift+s", "alt+shift+s"},
		{"小写f11", "f11"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := parseHotkeyString(tt.input)
			if err != nil {
				t.Errorf("parseHotkeyString(%q) unexpected error: %v", tt.input, err)
			}
		})
	}
}

func TestParseHotkeyString_WhitespaceHandling(t *testing.T) {
	// 测试带空格的格式
	mod, vk, err := parseHotkeyString("Ctrl + F9")
	if err != nil {
		t.Errorf("parseHotkeyString('Ctrl + F9') unexpected error: %v", err)
		return
	}
	if mod != MOD_CONTROL|MOD_NOREPEAT {
		t.Errorf("mod = 0x%X, want 0x%X", mod, MOD_CONTROL|MOD_NOREPEAT)
	}
	if vk != VK_F9 {
		t.Errorf("vk = 0x%X, want 0x%X", vk, VK_F9)
	}
}

// ==================== getVirtualKeyCode 测试 ====================

func TestGetVirtualKeyCode_FunctionKeys(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantVK  uint32
		wantErr bool
	}{
		{"F1", "F1", VK_F1, false},
		{"F2", "F2", VK_F2, false},
		{"F3", "F3", VK_F3, false},
		{"F4", "F4", VK_F4, false},
		{"F5", "F5", VK_F5, false},
		{"F6", "F6", VK_F6, false},
		{"F7", "F7", VK_F7, false},
		{"F8", "F8", VK_F8, false},
		{"F9", "F9", VK_F9, false},
		{"F10", "F10", VK_F10, false},
		{"F11", "F11", VK_F11, false},
		{"F12", "F12", VK_F12, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vk, err := getVirtualKeyCode(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("getVirtualKeyCode(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if vk != tt.wantVK {
				t.Errorf("getVirtualKeyCode(%q) = 0x%X, want 0x%X", tt.input, vk, tt.wantVK)
			}
		})
	}
}

func TestGetVirtualKeyCode_LetterKeys(t *testing.T) {
	// 测试 A-Z
	for c := 'A'; c <= 'Z'; c++ {
		key := string(c)
		vk, err := getVirtualKeyCode(key)
		if err != nil {
			t.Errorf("getVirtualKeyCode(%q) unexpected error: %v", key, err)
			continue
		}
		expected := uint32(c)
		if vk != expected {
			t.Errorf("getVirtualKeyCode(%q) = 0x%X, want 0x%X", key, vk, expected)
		}
	}
}

func TestGetVirtualKeyCode_DigitKeys(t *testing.T) {
	// 测试 0-9
	for c := '0'; c <= '9'; c++ {
		key := string(c)
		vk, err := getVirtualKeyCode(key)
		if err != nil {
			t.Errorf("getVirtualKeyCode(%q) unexpected error: %v", key, err)
			continue
		}
		expected := uint32(c)
		if vk != expected {
			t.Errorf("getVirtualKeyCode(%q) = 0x%X, want 0x%X", key, vk, expected)
		}
	}
}

func TestGetVirtualKeyCode_SpecialKeys(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wantVK uint32
	}{
		{"SPACE", "SPACE", 0x20},
		{"ENTER", "ENTER", 0x0D},
		{"RETURN", "RETURN", 0x0D},
		{"ESCAPE", "ESCAPE", 0x1B},
		{"ESC", "ESC", 0x1B},
		{"TAB", "TAB", 0x09},
		{"BACKSPACE", "BACKSPACE", 0x08},
		{"DELETE", "DELETE", 0x2E},
		{"INSERT", "INSERT", 0x2D},
		{"HOME", "HOME", 0x24},
		{"END", "END", 0x23},
		{"PAGEUP", "PAGEUP", 0x21},
		{"PAGEDOWN", "PAGEDOWN", 0x22},
		{"UP", "UP", 0x26},
		{"DOWN", "DOWN", 0x28},
		{"LEFT", "LEFT", 0x25},
		{"RIGHT", "RIGHT", 0x27},
		{"PRINTSCREEN", "PRINTSCREEN", 0x2C},
		{"PRISC", "PRISC", 0x2C},
		{"NUMPAD0", "NUMPAD0", 0x60},
		{"NUMPAD5", "NUMPAD5", 0x65},
		{"NUMPAD9", "NUMPAD9", 0x69},
		{"MULTIPLY", "MULTIPLY", 0x6A},
		{"ADD", "ADD", 0x6B},
		{"SUBTRACT", "SUBTRACT", 0x6D},
		{"DECIMAL", "DECIMAL", 0x6E},
		{"DIVIDE", "DIVIDE", 0x6F},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vk, err := getVirtualKeyCode(tt.input)
			if err != nil {
				t.Errorf("getVirtualKeyCode(%q) unexpected error: %v", tt.input, err)
				return
			}
			if vk != tt.wantVK {
				t.Errorf("getVirtualKeyCode(%q) = 0x%X, want 0x%X", tt.input, vk, tt.wantVK)
			}
		})
	}
}

func TestGetVirtualKeyCode_InvalidKeys(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"空字符串", ""},
		{"未知键", "UNKNOWNKEY"},
		{"特殊字符", "!@#"},
		{"F13", "F13"},
		{"小写f1", "f1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := getVirtualKeyCode(tt.input)
			if err == nil {
				t.Errorf("getVirtualKeyCode(%q) expected error, got nil", tt.input)
			}
		})
	}
}

// ==================== Manager 测试 ====================

func TestNewManager(t *testing.T) {
	m := NewManager()
	if m == nil {
		t.Fatal("NewManager() returned nil")
	}
	if m.registrations == nil {
		t.Error("registrations map not initialized")
	}
	if m.actionMap == nil {
		t.Error("actionMap map not initialized")
	}
	if m.nextID != 1 {
		t.Errorf("nextID = %d, want 1", m.nextID)
	}
	if m.running {
		t.Error("running should be false initially")
	}
}

func TestManager_SetHandler(t *testing.T) {
	m := NewManager()
	called := false
	handler := func(action HotkeyAction) {
		called = true
	}

	m.SetHandler(handler)
	if m.handler == nil {
		t.Error("handler not set")
	}

	// 验证 handler 可以被调用
	m.handler(ActionStartStop)
	if !called {
		t.Error("handler was not called")
	}
}

func TestManager_RegisterHotkey(t *testing.T) {
	m := NewManager()
	handler := func(action HotkeyAction) {}

	// 注册热键
	err := m.RegisterHotkey("F9", ActionStartStop, handler)
	if err != nil {
		t.Fatalf("RegisterHotkey failed: %v", err)
	}

	// 验证热键已注册
	reg, exists := m.actionMap[ActionStartStop]
	if !exists {
		t.Fatal("action not found in actionMap")
	}
	if reg.Action != ActionStartStop {
		t.Errorf("action = %s, want %s", reg.Action, ActionStartStop)
	}
	if reg.Hotkey != "F9" {
		t.Errorf("hotkey = %s, want F9", reg.Hotkey)
	}
	if reg.VKCode != VK_F9 {
		t.Errorf("VKCode = 0x%X, want 0x%X", reg.VKCode, VK_F9)
	}
	if reg.Handler == nil {
		t.Error("handler not stored in registration")
	}
}

func TestManager_RegisterHotkey_DuplicateAction(t *testing.T) {
	m := NewManager()
	handler := func(action HotkeyAction) {}

	// 第一次注册
	err := m.RegisterHotkey("F9", ActionStartStop, handler)
	if err != nil {
		t.Fatalf("first RegisterHotkey failed: %v", err)
	}

	// 重复注册同一动作
	err = m.RegisterHotkey("F10", ActionStartStop, handler)
	if err == nil {
		t.Error("duplicate registration should return error")
	}
}

func TestManager_RegisterHotkey_InvalidHotkey(t *testing.T) {
	m := NewManager()
	handler := func(action HotkeyAction) {}

	// 注册无效热键字符串
	err := m.RegisterHotkey("", ActionStartStop, handler)
	if err == nil {
		t.Error("empty hotkey string should return error")
	}

	err = m.RegisterHotkey("INVALIDKEY", ActionStartStop, handler)
	if err == nil {
		t.Error("invalid hotkey string should return error")
	}
}

func TestManager_UnregisterHotkey(t *testing.T) {
	m := NewManager()
	handler := func(action HotkeyAction) {}

	// 先注册
	err := m.RegisterHotkey("F9", ActionStartStop, handler)
	if err != nil {
		t.Fatalf("RegisterHotkey failed: %v", err)
	}

	// 注销
	err = m.UnregisterHotkey(ActionStartStop)
	if err != nil {
		t.Fatalf("UnregisterHotkey failed: %v", err)
	}

	// 验证已注销
	_, exists := m.actionMap[ActionStartStop]
	if exists {
		t.Error("action still exists in actionMap after unregister")
	}
}

func TestManager_UnregisterHotkey_NotRegistered(t *testing.T) {
	m := NewManager()

	// 注销未注册的动作
	err := m.UnregisterHotkey(ActionStartStop)
	if err == nil {
		t.Error("unregister non-existent action should return error")
	}
}

func TestManager_UpdateHotkey(t *testing.T) {
	m := NewManager()
	handler := func(action HotkeyAction) {}

	// 先注册 F9
	err := m.RegisterHotkey("F9", ActionStartStop, handler)
	if err != nil {
		t.Fatalf("RegisterHotkey failed: %v", err)
	}

	// 更新为 F10
	err = m.UpdateHotkey(ActionStartStop, "F10")
	if err != nil {
		t.Fatalf("UpdateHotkey failed: %v", err)
	}

	// 验证更新后的热键
	reg, exists := m.actionMap[ActionStartStop]
	if !exists {
		t.Fatal("action not found after update")
	}
	if reg.Hotkey != "F10" {
		t.Errorf("hotkey = %s, want F10", reg.Hotkey)
	}
	if reg.VKCode != VK_F10 {
		t.Errorf("VKCode = 0x%X, want 0x%X", reg.VKCode, VK_F10)
	}
}

func TestManager_UpdateHotkey_NotRegistered(t *testing.T) {
	m := NewManager()

	// 更新未注册的动作（应该成功注册新的）
	err := m.UpdateHotkey(ActionStartStop, "F10")
	if err != nil {
		t.Fatalf("UpdateHotkey for unregistered action failed: %v", err)
	}

	// 验证新注册的热键
	reg, exists := m.actionMap[ActionStartStop]
	if !exists {
		t.Fatal("action not found after update")
	}
	if reg.Hotkey != "F10" {
		t.Errorf("hotkey = %s, want F10", reg.Hotkey)
	}
}

func TestManager_GetRegisteredHotkeys(t *testing.T) {
	m := NewManager()
	handler := func(action HotkeyAction) {}

	// 注册多个热键
	m.RegisterHotkey("F9", ActionStartStop, handler)
	m.RegisterHotkey("F10", ActionPauseResume, handler)
	m.RegisterHotkey("F11", ActionScreenshot, handler)

	// 获取已注册的热键
	hotkeys := m.GetRegisteredHotkeys()

	if len(hotkeys) != 3 {
		t.Errorf("GetRegisteredHotkeys returned %d items, want 3", len(hotkeys))
	}

	if hotkeys[string(ActionStartStop)] != "F9" {
		t.Errorf("StartStop hotkey = %s, want F9", hotkeys[string(ActionStartStop)])
	}
	if hotkeys[string(ActionPauseResume)] != "F10" {
		t.Errorf("PauseResume hotkey = %s, want F10", hotkeys[string(ActionPauseResume)])
	}
	if hotkeys[string(ActionScreenshot)] != "F11" {
		t.Errorf("Screenshot hotkey = %s, want F11", hotkeys[string(ActionScreenshot)])
	}
}

func TestManager_IsRunning(t *testing.T) {
	m := NewManager()

	// 初始状态
	if m.IsRunning() {
		t.Error("IsRunning should be false initially")
	}

	// 注意：Start() 会调用 Windows API，在单元测试中不测试 Start/Stop
	// 这些在集成测试中验证
}

func TestManager_RegisterHotkey_WithNilHandler(t *testing.T) {
	m := NewManager()

	// 注册热键时不提供特定 handler
	err := m.RegisterHotkey("F9", ActionStartStop, nil)
	if err != nil {
		t.Fatalf("RegisterHotkey with nil handler failed: %v", err)
	}

	// 验证 handler 为 nil
	reg := m.actionMap[ActionStartStop]
	if reg.Handler != nil {
		t.Error("handler should be nil when not provided")
	}
}

func TestManager_RegisterMultipleHotkeys(t *testing.T) {
	m := NewManager()
	handler := func(action HotkeyAction) {}

	// 注册多个不同动作的热键
	actions := []struct {
		hotkey string
		action HotkeyAction
	}{
		{"F9", ActionStartStop},
		{"F10", ActionPauseResume},
		{"F11", ActionScreenshot},
		{"F12", ActionTogglePanel},
	}

	for _, a := range actions {
		err := m.RegisterHotkey(a.hotkey, a.action, handler)
		if err != nil {
			t.Errorf("RegisterHotkey(%s, %s) failed: %v", a.hotkey, a.action, err)
		}
	}

	// 验证所有热键都已注册
	if len(m.actionMap) != 4 {
		t.Errorf("actionMap size = %d, want 4", len(m.actionMap))
	}
	if len(m.registrations) != 4 {
		t.Errorf("registrations size = %d, want 4", len(m.registrations))
	}

	// 验证 ID 互不相同（map 迭代顺序不确定，不能假设 ID 严格递增）
	seenIDs := make(map[int]bool)
	for _, reg := range m.registrations {
		if seenIDs[reg.ID] {
			t.Errorf("duplicate registration ID: %d", reg.ID)
		}
		seenIDs[reg.ID] = true
		if reg.ID < 1 || reg.ID > 4 {
			t.Errorf("registration ID = %d, want between 1 and 4", reg.ID)
		}
	}
}

func TestManager_RegisterHotkey_ComplexModifiers(t *testing.T) {
	m := NewManager()
	handler := func(action HotkeyAction) {}

	tests := []struct {
		name    string
		hotkey  string
		wantMod uint32
	}{
		{"Ctrl+Shift+F5", "Ctrl+Shift+F5", MOD_CONTROL | MOD_SHIFT | MOD_NOREPEAT},
		{"Alt+Shift+R", "Alt+Shift+R", MOD_ALT | MOD_SHIFT | MOD_NOREPEAT},
		{"Ctrl+Alt+Delete", "Ctrl+Alt+Delete", MOD_CONTROL | MOD_ALT | MOD_NOREPEAT},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action := HotkeyAction(tt.name)
			err := m.RegisterHotkey(tt.hotkey, action, handler)
			if err != nil {
				t.Fatalf("RegisterHotkey failed: %v", err)
			}

			reg := m.actionMap[action]
			if reg.Mod != tt.wantMod {
				t.Errorf("mod = 0x%X, want 0x%X", reg.Mod, tt.wantMod)
			}
		})
	}
}

// ==================== 常量验证测试 ====================

func TestConstants(t *testing.T) {
	// 验证修饰键常量
	if MOD_ALT != 0x0001 {
		t.Errorf("MOD_ALT = 0x%X, want 0x0001", MOD_ALT)
	}
	if MOD_CONTROL != 0x0002 {
		t.Errorf("MOD_CONTROL = 0x%X, want 0x0002", MOD_CONTROL)
	}
	if MOD_SHIFT != 0x0004 {
		t.Errorf("MOD_SHIFT = 0x%X, want 0x0004", MOD_SHIFT)
	}
	if MOD_WIN != 0x0008 {
		t.Errorf("MOD_WIN = 0x%X, want 0x0008", MOD_WIN)
	}
	if MOD_NOREPEAT != 0x4000 {
		t.Errorf("MOD_NOREPEAT = 0x%X, want 0x4000", MOD_NOREPEAT)
	}
	if WM_HOTKEY != 0x0312 {
		t.Errorf("WM_HOTKEY = 0x%X, want 0x0312", WM_HOTKEY)
	}
}

func TestHotkeyAction_Constants(t *testing.T) {
	if ActionStartStop != "startStop" {
		t.Errorf("ActionStartStop = %s, want startStop", ActionStartStop)
	}
	if ActionPauseResume != "pauseResume" {
		t.Errorf("ActionPauseResume = %s, want pauseResume", ActionPauseResume)
	}
	if ActionScreenshot != "screenshot" {
		t.Errorf("ActionScreenshot = %s, want screenshot", ActionScreenshot)
	}
	if ActionTogglePanel != "togglePanel" {
		t.Errorf("ActionTogglePanel = %s, want togglePanel", ActionTogglePanel)
	}
}

// ==================== Start/Stop 边界测试 ====================

func TestManager_Start_AlreadyRunning(t *testing.T) {
	m := NewManager()
	// 模拟已运行状态
	m.running = true

	err := m.Start()
	if err == nil {
		t.Error("Start() should return error when already running")
	}
}

func TestManager_Stop_NotRunning(t *testing.T) {
	m := NewManager()
	// 初始状态未运行，Stop 不应 panic
	m.Stop()

	if m.IsRunning() {
		t.Error("IsRunning should be false after Stop on non-running manager")
	}
}

func TestManager_GetRegisteredHotkeys_Empty(t *testing.T) {
	m := NewManager()

	hotkeys := m.GetRegisteredHotkeys()
	if len(hotkeys) != 0 {
		t.Errorf("GetRegisteredHotkeys on empty manager returned %d items, want 0", len(hotkeys))
	}
}

func TestManager_UpdateHotkey_WithInvalidNewKey(t *testing.T) {
	m := NewManager()
	handler := func(action HotkeyAction) {}

	// 先注册一个有效热键
	err := m.RegisterHotkey("F9", ActionStartStop, handler)
	if err != nil {
		t.Fatalf("RegisterHotkey failed: %v", err)
	}

	// 更新为无效热键
	err = m.UpdateHotkey(ActionStartStop, "INVALIDKEY")
	if err == nil {
		t.Error("UpdateHotkey with invalid key should return error")
	}
}

func TestManager_RegisterHotkey_HandlerCalled(t *testing.T) {
	m := NewManager()
	var receivedAction HotkeyAction
	handler := func(action HotkeyAction) {
		receivedAction = action
	}

	err := m.RegisterHotkey("F9", ActionStartStop, handler)
	if err != nil {
		t.Fatalf("RegisterHotkey failed: %v", err)
	}

	// 直接调用 handler 验证绑定正确
	reg := m.actionMap[ActionStartStop]
	reg.Handler(reg.Action)

	if receivedAction != ActionStartStop {
		t.Errorf("handler received action = %s, want %s", receivedAction, ActionStartStop)
	}
}
