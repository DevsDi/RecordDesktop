package capture

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"

	"github.com/kbinani/screenshot"
)

// ScreenshotResult 截图结果
type ScreenshotResult struct {
	Base64Image string `json:"base64Image"` // Base64编码的PNG图像
	Width       int    `json:"width"`       // 图像宽度
	Height      int    `json:"height"`      // 图像高度
}

// CaptureFullScreenScreenshot 截取全屏截图并返回Base64编码
func CaptureFullScreenScreenshot() (*ScreenshotResult, error) {
	n := screenshot.NumActiveDisplays()
	if n == 0 {
		return nil, fmt.Errorf("未检测到活动显示器")
	}

	// 截取主显示器
	bounds := screenshot.GetDisplayBounds(0)
	// 多显示器时计算总边界
	for i := 1; i < n; i++ {
		bounds = bounds.Union(screenshot.GetDisplayBounds(i))
	}

	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		return nil, fmt.Errorf("截图失败: %w", err)
	}

	// 编码为PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("PNG编码失败: %w", err)
	}

	// 转为Base64
	base64Str := base64.StdEncoding.EncodeToString(buf.Bytes())

	return &ScreenshotResult{
		Base64Image: base64Str,
		Width:       img.Bounds().Dx(),
		Height:      img.Bounds().Dy(),
	}, nil
}
