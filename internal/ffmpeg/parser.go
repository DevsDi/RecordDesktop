package ffmpeg

import (
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ProgressInfo FFmpeg进度信息
type ProgressInfo struct {
	Frame       int64         // 当前帧数
	FPS         float64       // 帧率
	Bitrate     float64       // 码率 (kbits/s)
	Size        int64         // 输出文件大小 (KB)
	Time        time.Duration // 已录制时长
	Speed       float64       // 编码速度 (x)
	IsRecording bool          // 是否正在录制
}

// Parser FFmpeg输出解析器
type Parser struct {
	mu         sync.RWMutex
	progress   ProgressInfo
	onProgress func(ProgressInfo) // 进度更新回调

	// 正则表达式
	frameRe  *regexp.Regexp // 匹配frame=
	fpsRe    *regexp.Regexp // 匹配fps=
	bitrateRe *regexp.Regexp // 匹配bitrate=
	sizeRe   *regexp.Regexp // 匹配size=
	timeRe   *regexp.Regexp // 匹配time=
	speedRe  *regexp.Regexp // 匹配speed=
}

// NewParser 创建新的解析器
func NewParser() *Parser {
	p := &Parser{
		// 匹配 FFmpeg 输出的进度信息
		// 示例: frame=  120 fps= 30 q=-1.0 size=    1024kB time=00:00:04.00 bitrate= 2048.0kbits/s speed=1.00x
		frameRe:   regexp.MustCompile(`frame=\s*(\d+)`),
		fpsRe:     regexp.MustCompile(`fps=\s*([\d.]+)`),
		bitrateRe: regexp.MustCompile(`bitrate=\s*([\d.]+)kbits/s`),
		sizeRe:    regexp.MustCompile(`size=\s*(\d+)kB`),
		timeRe:    regexp.MustCompile(`time=(\d{2}):(\d{2}):(\d{2})\.(\d{2})`),
		speedRe:   regexp.MustCompile(`speed=\s*([\d.]+)x`),
	}
	return p
}

// SetProgressCallback 设置进度更新回调
func (p *Parser) SetProgressCallback(fn func(ProgressInfo)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.onProgress = fn
}

// GetProgress 获取当前进度信息
func (p *Parser) GetProgress() ProgressInfo {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.progress
}

// ParseLine 解析FFmpeg输出的一行
func (p *Parser) ParseLine(line string) {
	// FFmpeg进度输出通常包含这些关键字段
	// 检查是否包含进度信息
	if !p.isProgressLine(line) {
		return
	}

	info := p.parseProgressLine(line)
	info.IsRecording = true

	p.mu.Lock()
	p.progress = info
	callback := p.onProgress
	p.mu.Unlock()

	// 触发回调
	if callback != nil {
		go callback(info)
	}
}

// ParseBuffer 解析缓冲区中的数据
// FFmpeg的输出可能不按行分割，需要缓冲处理
func (p *Parser) ParseBuffer(data string) []string {
	lines := strings.Split(data, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			p.ParseLine(line)
		}
	}
	return lines
}

// isProgressLine 检查是否是进度行
func (p *Parser) isProgressLine(line string) bool {
	// 进度行通常包含 frame= 和 fps=
	return strings.Contains(line, "frame=") && strings.Contains(line, "fps=")
}

// parseProgressLine 解析进度行
func (p *Parser) parseProgressLine(line string) ProgressInfo {
	var info ProgressInfo

	// 解析frame
	if matches := p.frameRe.FindStringSubmatch(line); len(matches) > 1 {
		val, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil {
			log.Printf("[FFmpeg解析器] 解析frame值失败: %s, 错误: %v", matches[1], err)
		} else {
			info.Frame = val
		}
	}

	// 解析fps
	if matches := p.fpsRe.FindStringSubmatch(line); len(matches) > 1 {
		val, err := strconv.ParseFloat(matches[1], 64)
		if err != nil {
			log.Printf("[FFmpeg解析器] 解析fps值失败: %s, 错误: %v", matches[1], err)
		} else {
			info.FPS = val
		}
	}

	// 解析bitrate
	if matches := p.bitrateRe.FindStringSubmatch(line); len(matches) > 1 {
		val, err := strconv.ParseFloat(matches[1], 64)
		if err != nil {
			log.Printf("[FFmpeg解析器] 解析bitrate值失败: %s, 错误: %v", matches[1], err)
		} else {
			info.Bitrate = val
		}
	}

	// 解析size
	if matches := p.sizeRe.FindStringSubmatch(line); len(matches) > 1 {
		val, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil {
			log.Printf("[FFmpeg解析器] 解析size值失败: %s, 错误: %v", matches[1], err)
		} else {
			info.Size = val
		}
	}

	// 解析time (HH:MM:SS.cc)
	if matches := p.timeRe.FindStringSubmatch(line); len(matches) > 4 {
		hours, err1 := strconv.Atoi(matches[1])
		minutes, err2 := strconv.Atoi(matches[2])
		seconds, err3 := strconv.Atoi(matches[3])
		centis, err4 := strconv.Atoi(matches[4])
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			log.Printf("[FFmpeg解析器] 解析time值失败: %s:%s:%s.%s", matches[1], matches[2], matches[3], matches[4])
		} else {
			info.Time = time.Duration(hours)*time.Hour +
				time.Duration(minutes)*time.Minute +
				time.Duration(seconds)*time.Second +
				time.Duration(centis)*10*time.Millisecond
		}
	}

	// 解析speed
	if matches := p.speedRe.FindStringSubmatch(line); len(matches) > 1 {
		val, err := strconv.ParseFloat(matches[1], 64)
		if err != nil {
			log.Printf("[FFmpeg解析器] 解析speed值失败: %s, 错误: %v", matches[1], err)
		} else {
			info.Speed = val
		}
	}

	return info
}

// ParseFileSize 解析文件大小字符串
// 支持格式: "1024kB", "10MB", "1.5GB"
func ParseFileSize(s string) int64 {
	s = strings.TrimSpace(s)
	var multiplier int64 = 1

	if strings.HasSuffix(s, "kB") {
		multiplier = 1024
		s = strings.TrimSuffix(s, "kB")
	} else if strings.HasSuffix(s, "MB") {
		multiplier = 1024 * 1024
		s = strings.TrimSuffix(s, "MB")
	} else if strings.HasSuffix(s, "GB") {
		multiplier = 1024 * 1024 * 1024
		s = strings.TrimSuffix(s, "GB")
	} else if strings.HasSuffix(s, "B") {
		s = strings.TrimSuffix(s, "B")
	}

	value, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return int64(value * float64(multiplier))
}

// FormatDuration 和 FormatFileSize 已迁移至 util.go，其他文件统一引用 util.go
