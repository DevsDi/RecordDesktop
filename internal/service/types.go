package service

// HotkeyErrorInfo 热键注册错误信息（E-05修复：支持前端查询启动时热键注册失败状态）
type HotkeyErrorInfo struct {
	Action string `json:"action"` // 热键动作名称（如 "startStop"）
	Hotkey string `json:"hotkey"` // 热键字符串（如 "F9"）
	Error  string `json:"error"`  // 错误描述信息
}

// RecordingRequest 录制请求参数（前端传递设备选择和录制参数）
type RecordingRequest struct {
	FPS          int    `json:"fps"`          // 帧率
	Format       string `json:"format"`       // 输出格式 (mp4, mkv)
	ScreenDevice string `json:"screenDevice"` // 屏幕设备标识
	AudioInput   string `json:"audioInput"`   // 音频输入设备名称（麦克风）
	AudioOutput  string `json:"audioOutput"`  // 音频输出设备名称（系统音频/loopback）
	CaptureMode  string `json:"captureMode"`  // 捕获模式：fullscreen/window
	WindowTitle  string `json:"windowTitle"`  // 窗口标题（窗口模式）
}

// HealthCheckResponse 健康检查响应
type HealthCheckResponse struct {
	Status         string `json:"status"`              // 状态：healthy/degraded/unhealthy
	FFmpegOK       bool   `json:"ffmpegOk"`            // FFmpeg是否可用
	DiskSpaceMB    uint64 `json:"diskSpaceMb"`         // 磁盘可用空间(MB)
	RecordingState string `json:"recordingState"`      // 录制状态
	Error          string `json:"error,omitempty"`     // 错误信息
}
