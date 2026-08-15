package constants

// 窗口默认尺寸
const (
	DefaultWindowWidth  = 360
	DefaultWindowHeight = 220
	MinWindowWidth      = 360
	MinWindowHeight     = 220
)

// 视频默认参数
const (
	DefaultFPS     = 30
	DefaultBitrate = "3000k"
	DefaultWidth   = 1920
	DefaultHeight  = 1080
)

// 录制默认参数
const (
	DefaultFormat          = "mp4"
	MinDiskSpace    int64  = 1024 * 1024 * 1024 // 1GB
	DefaultPreset          = "veryfast"
	DefaultCRF             = 23
	DefaultVideoEncoder    = "libx264"
	DefaultAudioEncoder    = "aac"
	DefaultAudioBitrate    = "128k"
	DefaultAudioSampleRate = 44100
	DefaultAudioChannels   = 2
)
