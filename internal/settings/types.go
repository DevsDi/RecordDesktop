package settings

// AppSettings 应用设置数据结构
type AppSettings struct {
	// 录制设置
	Recording RecordingSettings `json:"recording"`
	// 音频设置
	Audio AudioSettings `json:"audio"`
	// 视频设置
	Video VideoSettings `json:"video"`
	// 热键设置
	Hotkey HotkeySettings `json:"hotkey"`
	// 通用设置
	General GeneralSettings `json:"general"`
	// 输出设置
	Output OutputSettings `json:"output"`
}

// RecordingSettings 录制设置
type RecordingSettings struct {
	// 录制模式：screen(全屏) / window(窗口) / region(区域)
	Mode string `json:"mode"`
	// 帧率
	FrameRate int `json:"frameRate"`
	// 是否录制鼠标光标
	CaptureCursor bool `json:"captureCursor"`
	// 是否录制系统音频
	CaptureSystemAudio bool `json:"captureSystemAudio"`
	// 是否录制麦克风
	CaptureMicrophone bool `json:"captureMicrophone"`
	// 录制前倒计时（秒）
	Countdown int `json:"countdown"`
	// 自动停止时间（分钟），0表示不自动停止
	AutoStopMinutes int `json:"autoStopMinutes"`
	// 鼠标高亮效果
	MouseHighlight MouseHighlightSettings `json:"mouseHighlight"`
}

// MouseHighlightSettings 鼠标高亮设置
type MouseHighlightSettings struct {
	// 是否启用
	Enabled bool `json:"enabled"`
	// 高亮颜色
	Color string `json:"color"`
	// 高亮大小
	Size int `json:"size"`
}

// AudioSettings 音频设置
type AudioSettings struct {
	// 系统音频设备ID
	SystemAudioDevice string `json:"systemAudioDevice"`
	// 麦克风设备ID
	MicrophoneDevice string `json:"microphoneDevice"`
	// 系统音频音量（0-100）
	SystemAudioVolume int `json:"systemAudioVolume"`
	// 麦克风音量（0-100）
	MicrophoneVolume int `json:"microphoneVolume"`
	// 音频编码器
	Encoder string `json:"encoder"`
	// 音频比特率
	Bitrate string `json:"bitrate"`
	// 采样率
	SampleRate int `json:"sampleRate"`
	// 声道数
	Channels int `json:"channels"`
}

// VideoSettings 视频设置
type VideoSettings struct {
	// 视频编码器
	Encoder string `json:"encoder"`
	// 分辨率宽度
	Width int `json:"width"`
	// 分辨率高度
	Height int `json:"height"`
	// 视频比特率
	Bitrate string `json:"bitrate"`
	// 关键帧间隔（秒）
	KeyframeInterval int `json:"keyframeInterval"`
	// 编码预设：ultrafast/superfast/veryfast/faster/fast/medium/slow/slower/veryslow
	Preset string `json:"preset"`
	// 编码质量（CRF值，0-51，越小质量越高）
	CRF int `json:"crf"`
	// 像素格式
	PixelFormat string `json:"pixelFormat"`
}

// HotkeySettings 热键设置
type HotkeySettings struct {
	// 开始/停止录制热键
	StartStop string `json:"startStop"`
	// 暂停/恢复录制热键
	PauseResume string `json:"pauseResume"`
	// 截图热键
	Screenshot string `json:"screenshot"`
	// 显示/隐藏面板热键
	TogglePanel string `json:"togglePanel"`
}

// GeneralSettings 通用设置
type GeneralSettings struct {
	// 语言
	Language string `json:"language"`
	// 主题：light/dark/system
	Theme string `json:"theme"`
	// 开机自启
	AutoStart bool `json:"autoStart"`
	// 启动时最小化
	MinimizeOnStart bool `json:"minimizeOnStart"`
	// 关闭时最小化到托盘
	MinimizeToTray bool `json:"minimizeToTray"`
	// 显示通知
	ShowNotifications bool `json:"showNotifications"`
	// 检查更新
	CheckUpdates bool `json:"checkUpdates"`
}

// OutputSettings 输出设置
type OutputSettings struct {
	// 输出目录
	OutputDir string `json:"outputDir"`
	// 文件名模板，支持 {date} {time} {index} 占位符
	FileNameTemplate string `json:"fileNameTemplate"`
	// 输出格式：mp4/mkv/avi/webm
	Format string `json:"format"`
	// 自动分割：按时间（分钟），0表示不分割
	SplitByTime int `json:"splitByTime"`
	// 自动分割：按大小（MB），0表示不分割
	SplitBySize int `json:"splitBySize"`
	// 最大磁盘空间（GB），0表示不限制
	MaxDiskSpace int `json:"maxDiskSpace"`
}

// DefaultSettings 返回默认设置
func DefaultSettings() *AppSettings {
	return &AppSettings{
		Recording: RecordingSettings{
			Mode:               "screen",
			FrameRate:          30,
			CaptureCursor:      true,
			CaptureSystemAudio: true,
			CaptureMicrophone:  false,
			Countdown:          3,
			AutoStopMinutes:    0,
			MouseHighlight: MouseHighlightSettings{
				Enabled: false,
				Color:   "#FF0000",
				Size:    20,
			},
		},
		Audio: AudioSettings{
			SystemAudioDevice:  "default",
			MicrophoneDevice:   "default",
			SystemAudioVolume:  100,
			MicrophoneVolume:   80,
			Encoder:            "aac",
			Bitrate:            "128k",
			SampleRate:         44100,
			Channels:           2,
		},
		Video: VideoSettings{
			Encoder:          "libx264",
			Width:            1920,
			Height:           1080,
			Bitrate:          "5000k",
			KeyframeInterval: 2,
			Preset:           "veryfast",
			CRF:              23,
			PixelFormat:      "yuv420p",
		},
		Hotkey: HotkeySettings{
			StartStop:   "F9",
			PauseResume: "F10",
			Screenshot:  "F11",
			TogglePanel: "F12",
		},
		General: GeneralSettings{
			Language:          "zh-CN",
			Theme:             "system",
			AutoStart:         false,
			MinimizeOnStart:   false,
			MinimizeToTray:    true,
			ShowNotifications: true,
			CheckUpdates:      true,
		},
		Output: OutputSettings{
			OutputDir:        "", // 空字符串表示使用默认目录（用户视频目录）
			FileNameTemplate: "RecordDesktop_{date}_{time}",
			Format:           "mp4",
			SplitByTime:      0,
			SplitBySize:      0,
			MaxDiskSpace:     0,
		},
	}
}
