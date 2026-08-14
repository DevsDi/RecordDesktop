package constants

// 窗口默认尺寸
const (
	DefaultWindowWidth  = 600
	DefaultWindowHeight = 500
	MinWindowWidth      = 500
	MinWindowHeight     = 400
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
