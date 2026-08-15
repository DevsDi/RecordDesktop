package service

import (
	"fmt"
	"log"

	"RecordDesktop/internal/ffmpeg"
	"RecordDesktop/internal/recording"
)

// EncoderService 编码器检测与管理服务
// 封装编码器检测、映射、GPU降级等逻辑
type EncoderService struct {
	detector  *ffmpeg.Detector
	eventSvc  *recording.RecordingEventService
}

// NewEncoderService 创建编码器服务实例
func NewEncoderService(detector *ffmpeg.Detector, eventSvc *recording.RecordingEventService) *EncoderService {
	return &EncoderService{
		detector: detector,
		eventSvc: eventSvc,
	}
}

// GetAvailableEncoders 获取所有可用的编码器
func (s *EncoderService) GetAvailableEncoders() ([]ffmpeg.EncoderInfo, error) {
	return s.detector.GetAvailableEncoders()
}

// TestEncoder 测试指定编码器是否可用
func (s *EncoderService) TestEncoder(encoderName string) (bool, error) {
	return s.detector.TestEncoder(encoderName)
}

// GetRecommendedEncoder 获取推荐的编码器
func (s *EncoderService) GetRecommendedEncoder() (*ffmpeg.EncoderInfo, error) {
	return s.detector.GetRecommendedEncoder()
}

// ClearCache 清除编码器缓存
func (s *EncoderService) ClearCache() {
	s.detector.ClearCache()
}

// MapFrontendEncoder 将前端编码器名称映射为后端 FFmpeg 编码器名称（P14）
func (s *EncoderService) MapFrontendEncoder(frontendName string) (string, error) {
	return ffmpeg.MapFrontendEncoder(frontendName)
}

// SetFFmpegPath 设置ffmpeg可执行文件路径
func (s *EncoderService) SetFFmpegPath(path string) error {
	return s.detector.SetFFmpegPath(path)
}

// CheckFFmpeg 检查FFmpeg是否可用
func (s *EncoderService) CheckFFmpeg() (*ffmpeg.FFmpegInfo, error) {
	return ffmpeg.CheckFFmpeg()
}

// IsVirtualMachine 检测是否运行在虚拟机中
func (s *EncoderService) IsVirtualMachine() bool {
	return s.detector.IsVirtualMachine()
}

// ResolveEncoderWithFallback 解析编码器并处理GPU降级（P16）
// 当用户选择硬件编码器但不可用时，自动降级到软件编码器，并通过事件通知前端
func (s *EncoderService) ResolveEncoderWithFallback(encoderName string) (string, error) {
	// 先映射前端名称到后端名称
	resolvedName, err := ffmpeg.MapFrontendEncoder(encoderName)
	if err != nil {
		return "", err
	}

	// 检查是否为硬件编码器
	if !ffmpeg.IsHardwareEncoder(resolvedName) {
		return resolvedName, nil
	}

	// 硬件编码器：检测是否可用
	encoders, err := s.detector.GetAvailableEncoders()
	if err != nil {
		// 检测失败时降级到软件编码器
		fallback, fbErr := ffmpeg.GetSoftwareFallback(resolvedName)
		if fbErr != nil {
			return resolvedName, nil // 无法降级，返回原编码器
		}
		s.eventSvc.EmitEncoderFallback(resolvedName, fallback, "编码器检测失败，已自动降级")
		return fallback, nil
	}

	// 在已检测的编码器列表中查找
	for _, enc := range encoders {
		if enc.Name == resolvedName && enc.Available {
			return resolvedName, nil
		}
	}

	// 硬件编码器不可用，降级到软件编码器
	fallback, fbErr := ffmpeg.GetSoftwareFallback(resolvedName)
	if fbErr != nil {
		return resolvedName, fmt.Errorf("编码器 %s 不可用且无软件降级方案", resolvedName)
	}

	// P16: 通过事件通知前端发生了降级
	s.eventSvc.EmitEncoderFallback(
		resolvedName,
		fallback,
		fmt.Sprintf("硬件编码器 %s 不可用（未检测到对应GPU），已自动降级到软件编码器 %s", resolvedName, fallback),
	)

	log.Printf("[编码器] GPU降级: %s → %s（硬件编码器不可用）", resolvedName, fallback)
	return fallback, nil
}
