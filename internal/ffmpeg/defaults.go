package ffmpeg

import (
	"fmt"

	"RecordDesktop/internal/constants"
)

// 默认配置创建函数集中管理
// 避免 builder.go、format.go、command.go 中重复定义默认值

// NewRecordingConfig 创建默认录制配置
func NewRecordingConfig(outputPath string, format OutputFormat) *RecordingConfig {
	return &RecordingConfig{
		ScreenWidth:      constants.DefaultWidth,
		ScreenHeight:     constants.DefaultHeight,
		FPS:              constants.DefaultFPS,
		Format:           format,
		OutputPath:       outputPath,
		VideoBitrate:     constants.DefaultBitrate,
		AudioBitrate:     constants.DefaultAudioBitrate,
		Preset:           constants.DefaultPreset,
		CRF:              constants.DefaultCRF,
		RecordAudio:      true,
		VideoEncoder:     constants.DefaultVideoEncoder,
		AudioEncoder:     constants.DefaultAudioEncoder,
		AudioSampleRate:  constants.DefaultAudioSampleRate,
		AudioChannels:    constants.DefaultAudioChannels,
	}
}

// NewDefaultFormatConfig 创建默认格式配置
func NewDefaultFormatConfig(format OutputFormat, outputPath string) *FormatConfig {
	return &FormatConfig{
		Format:          format,
		OutputPath:      outputPath,
		VideoCodec:      constants.DefaultVideoEncoder,
		AudioCodec:      constants.DefaultAudioEncoder,
		VideoBitrate:    constants.DefaultBitrate,
		AudioBitrate:    constants.DefaultAudioBitrate,
		FPS:             constants.DefaultFPS,
		Resolution:      fmt.Sprintf("%dx%d", constants.DefaultWidth, constants.DefaultHeight),
		Preset:          constants.DefaultPreset,
		CRF:             constants.DefaultCRF,
		AudioSampleRate: constants.DefaultAudioSampleRate,
		AudioChannels:   constants.DefaultAudioChannels,
	}
}

// NewFFmpegCommand 创建新的FFmpeg命令构建器（使用统一默认值）
func NewFFmpegCommand() *FFmpegCommand {
	return &FFmpegCommand{
		inputSource:   "desktop",
		captureMode:   CaptureFullScreen,
		videoEncoder:  EncoderH264,
		audioEncoder:  constants.DefaultAudioEncoder,
		pixelFormat:   "yuv420p",
		frameRate:     constants.DefaultFPS,
		bitRate:       constants.DefaultBitrate,
		outputPath:    "output.mp4",
		format:        FormatMP4,
		preset:        constants.DefaultPreset,
		crf:           constants.DefaultCRF,
		threads:       0, // 0表示自动
		audioSample:   constants.DefaultAudioSampleRate,
		audioBitrate:  constants.DefaultAudioBitrate,
	}
}
