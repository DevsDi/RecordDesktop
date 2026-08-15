package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// FileService 文件操作服务
// 封装文件打开、文件夹浏览等系统操作
type FileService struct {
	ctx context.Context
}

// NewFileService 创建文件服务实例
func NewFileService() *FileService {
	return &FileService{}
}

// SetContext 设置Wails上下文（用于文件夹选择对话框）
func (s *FileService) SetContext(ctx context.Context) {
	s.ctx = ctx
}

// OpenFile 使用系统默认程序打开文件
func (s *FileService) OpenFile(filePath string) error {
	log.Printf("[应用] 打开文件: %s", filePath)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("文件不存在: %s", filePath)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", filePath)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	case "darwin":
		cmd = exec.Command("open", filePath)
	default:
		cmd = exec.Command("xdg-open", filePath)
	}

	return cmd.Start()
}

// OpenFolder 打开文件所在文件夹
func (s *FileService) OpenFolder(filePath string) error {
	log.Printf("[应用] 打开文件夹: %s", filePath)

	dir := filePath
	info, err := os.Stat(filePath)
	if err == nil && !info.IsDir() {
		dir = filepath.Dir(filePath)
	}

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("目录不存在: %s", dir)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}

	return cmd.Start()
}

// SelectFolder 打开文件夹选择对话框，返回选择的路径
func (s *FileService) SelectFolder() (string, error) {
	log.Printf("[应用] 打开文件夹选择对话框")

	folder, err := wailsRuntime.OpenDirectoryDialog(s.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择录制文件保存路径",
	})
	if err != nil {
		return "", fmt.Errorf("选择文件夹失败: %w", err)
	}

	if folder != "" {
		log.Printf("[应用] 用户选择保存路径: %s", folder)
	}

	return folder, nil
}
