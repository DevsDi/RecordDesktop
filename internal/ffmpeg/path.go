package ffmpeg

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

// GetFFmpegPath 获取 FFmpeg 可执行文件路径
// 查找优先级：
//  1. exe 同目录下的 ffmpeg/ffmpeg.exe（随发布包分发）
//  2. exe 同目录下的 ffmpeg.exe（直接放置）
//  3. 系统 PATH 中的 ffmpeg
//
// 都找不到时返回 "ffmpeg"（后续调用会报错并记录警告日志）
func GetFFmpegPath() string {
	// 1. 尝试 exe 同目录下的 ffmpeg 子目录
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		localPath := filepath.Join(exeDir, "ffmpeg", "ffmpeg.exe")
		if _, err := os.Stat(localPath); err == nil {
			return localPath
		}
		// 2. 尝试 exe 同目录下直接放置
		directPath := filepath.Join(exeDir, "ffmpeg.exe")
		if _, err := os.Stat(directPath); err == nil {
			return directPath
		}
	}
	// 3. 回退到系统 PATH
	if _, err := exec.LookPath("ffmpeg"); err == nil {
		return "ffmpeg"
	}
	// 4. 都找不到，返回默认值（后续调用会报错）
	log.Println("[FFmpeg] 警告: 未找到 ffmpeg，录制功能可能不可用")
	return "ffmpeg"
}
