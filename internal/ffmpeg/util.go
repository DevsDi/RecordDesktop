package ffmpeg

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// sanitizeWindowTitle 清理窗口标题中的特殊字符，防止FFmpeg命令注入
// 移除 shell 元字符和 FFmpeg 参数分隔符，只保留安全字符
func sanitizeWindowTitle(title string) string {
	// 定义危险字符正则：shell 元字符、引号、分隔符等
	dangerousChars := regexp.MustCompile(`[;&|` + "`" + `$(){}#!<>"'\\~]`)
	sanitized := dangerousChars.ReplaceAllString(title, "")
	// 去除首尾空白
	return strings.TrimSpace(sanitized)
}

// SanitizeDeviceName 清理音频设备名称中的特殊字符，防止FFmpeg dshow命令注入
// 设备名称中可能包含括号、引号等特殊字符，需要确保这些字符不会被解释为命令分隔符
func SanitizeDeviceName(name string) string {
	// 移除可能导致命令注入的危险字符，保留设备名称中常见的安全字符（括号、连字符、空格等）
	dangerousChars := regexp.MustCompile(`[;&|` + "`" + `$#!<>"'\\~]`)
	sanitized := dangerousChars.ReplaceAllString(name, "")
	return strings.TrimSpace(sanitized)
}

// FormatDuration 格式化时长为 HH:MM:SS 格式
func FormatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

// FormatFileSize 格式化文件大小为人类可读格式
func FormatFileSize(bytes int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)

	switch {
	case bytes >= GB:
		return strconv.FormatFloat(float64(bytes)/float64(GB), 'f', 2, 64) + " GB"
	case bytes >= MB:
		return strconv.FormatFloat(float64(bytes)/float64(MB), 'f', 2, 64) + " MB"
	case bytes >= KB:
		return strconv.FormatFloat(float64(bytes)/float64(KB), 'f', 2, 64) + " KB"
	default:
		return strconv.FormatInt(bytes, 10) + " B"
	}
}
