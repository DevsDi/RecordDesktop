package ffmpeg

import "fmt"

// 前端编码器名称 → 后端 FFmpeg 编码器名称映射表
// 前端使用简短名称（如 h264），后端使用 FFmpeg 实际编码器名称（如 libx264）
// 硬件编码器保持原名不变
var frontendToBackendMap = map[string]string{
	"h264": "libx264",     // H.264 软件编码器
	"h265": "libx265",     // H.265/HEVC 软件编码器
	"vp9":  "libvpx-vp9",  // VP9 软件编码器
	"av1":  "libaom-av1",  // AV1 软件编码器
	"vp8":  "libvpx",      // VP8 软件编码器
}

// 硬件编码器名称列表（保持原名，不做映射）
var hardwareEncoderNames = map[string]bool{
	"h264_nvenc": true,  // NVIDIA H.264 硬件编码器
	"hevc_nvenc": true,  // NVIDIA H.265 硬件编码器
	"h264_amf":   true,  // AMD H.264 硬件编码器
	"hevc_amf":   true,  // AMD H.265 硬件编码器
	"h264_qsv":   true,  // Intel QSV H.264 硬件编码器
	"hevc_qsv":   true,  // Intel QSV H.265 硬件编码器
}

// 软件编码器降级映射表
// 当硬件编码器不可用时，自动降级到对应的软件编码器
var softwareFallbackMap = map[string]string{
	"h264_nvenc": "libx264",     // NVIDIA H.264 → 软件 H.264
	"hevc_nvenc": "libx265",     // NVIDIA H.265 → 软件 H.265
	"h264_amf":   "libx264",     // AMD H.264 → 软件 H.264
	"hevc_amf":   "libx265",     // AMD H.265 → 软件 H.265
	"h264_qsv":   "libx264",     // Intel QSV H.264 → 软件 H.264
	"hevc_qsv":   "libx265",     // Intel QSV H.265 → 软件 H.265
}

// MapFrontendEncoder 将前端编码器名称映射为后端 FFmpeg 编码器名称
// 如果输入的是硬件编码器名称或已经是后端名称，则原样返回
// 参数:
//   - frontendName: 前端编码器名称（如 "h264", "h265", "vp9", "av1"）
//
// 返回:
//   - 后端 FFmpeg 编码器名称
//   - 如果输入无效则返回错误
func MapFrontendEncoder(frontendName string) (string, error) {
	if frontendName == "" {
		return "", fmt.Errorf("编码器名称不能为空")
	}

	// 检查是否为已知的硬件编码器（保持原名）
	if hardwareEncoderNames[frontendName] {
		return frontendName, nil
	}

	// 检查前端名称映射
	if backendName, ok := frontendToBackendMap[frontendName]; ok {
		return backendName, nil
	}

	// 检查是否已经是有效的后端编码器名称
	// 反向查找：检查是否在映射值中存在
	for _, backend := range frontendToBackendMap {
		if backend == frontendName {
			return frontendName, nil
		}
	}

	// 不在映射表中的名称，原样返回（兼容未来扩展）
	return frontendName, nil
}

// GetSoftwareFallback 获取硬件编码器对应的软件降级编码器
// 参数:
//   - hardwareEncoder: 硬件编码器名称（如 "h264_nvenc"）
//
// 返回:
//   - 对应的软件编码器名称
//   - 如果没有降级方案则返回错误
func GetSoftwareFallback(hardwareEncoder string) (string, error) {
	if fallback, ok := softwareFallbackMap[hardwareEncoder]; ok {
		return fallback, nil
	}
	return "", fmt.Errorf("编码器 %s 没有对应的软件降级方案", hardwareEncoder)
}

// IsHardwareEncoder 检查编码器是否为硬件编码器
func IsHardwareEncoder(encoderName string) bool {
	return hardwareEncoderNames[encoderName]
}

// GetFrontendEncoderNames 获取所有支持的前端编码器名称列表
// 用于前端展示可用的编码器选项
func GetFrontendEncoderNames() []string {
	names := make([]string, 0, len(frontendToBackendMap))
	for name := range frontendToBackendMap {
		names = append(names, name)
	}
	return names
}
