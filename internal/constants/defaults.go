package constants

// 窗口默认尺寸（紧凑扁平窗口，宽330px / 高150px）
const (
	DefaultWindowWidth  = 330
	DefaultWindowHeight = 150
	MinWindowWidth      = 330
	MinWindowHeight     = 150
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
