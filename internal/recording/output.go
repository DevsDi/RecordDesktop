package recording

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// OutputFileInfo 输出文件信息
type OutputFileInfo struct {
	FileName    string    `json:"fileName"`    // 文件名
	FilePath    string    `json:"filePath"`    // 文件完整路径
	FileSize    int64     `json:"fileSize"`    // 文件大小（字节）
	Format      string    `json:"format"`      // 文件格式
	CreatedAt   time.Time `json:"createdAt"`   // 创建时间
	Duration    string    `json:"duration"`    // 录制时长
	IsAvailable bool      `json:"isAvailable"` // 文件是否可用
}

// OutputManager 输出文件管理器
// CO-02修复：添加sync.RWMutex保护并发访问
type OutputManager struct {
	mu               sync.RWMutex // 读写锁，保护outputDir和fileNameTemplate
	outputDir        string       // 输出目录
	fileNameTemplate string       // 文件名模板，支持 {date} {time} {index} 占位符
}

// NewOutputManager 创建输出文件管理器
// outputDir: 输出目录路径
func NewOutputManager(outputDir string) *OutputManager {
	return &OutputManager{
		outputDir: outputDir,
	}
}

// GetOutputDir 获取输出目录
func (m *OutputManager) GetOutputDir() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.outputDir
}

// SetOutputDir 设置输出目录
func (m *OutputManager) SetOutputDir(dir string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.outputDir = dir
}

// SetFileNameTemplate 设置文件名模板
// 支持占位符：{date}（日期，如2006-01-02）、{time}（时间，如15-04-05）、{index}（序号）
func (m *OutputManager) SetFileNameTemplate(template string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fileNameTemplate = template
}

// EnsureOutputDir 确保输出目录存在
func (m *OutputManager) EnsureOutputDir() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ensureOutputDirLocked()
}

// ensureOutputDirLocked 内部方法，调用方需已持有锁
func (m *OutputManager) ensureOutputDirLocked() error {
	if m.outputDir == "" {
		// 使用默认的用户视频目录
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("获取用户目录失败: %w", err)
		}
		m.outputDir = filepath.Join(homeDir, "Videos", "RecordDesktop")
	}

	// 创建目录
	err := os.MkdirAll(m.outputDir, 0755)
	if err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	return nil
}

// GenerateFileName 生成输出文件名
// BUG-02修复：支持从设置中读取文件名模板，统一文件名格式
// CO-02修复：添加锁保护
// format: 文件格式（mp4, mkv）
// 返回: 文件完整路径
func (m *OutputManager) GenerateFileName(format string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 确保输出目录存在（使用内部方法，避免重复加锁）
	if err := m.ensureOutputDirLocked(); err != nil {
		return "", err
	}

	now := time.Now()
	var fileName string

	if m.fileNameTemplate != "" {
		// 使用用户自定义模板
		fileName = m.fileNameTemplate
		fileName = strings.ReplaceAll(fileName, "{date}", now.Format("2006-01-02"))
		fileName = strings.ReplaceAll(fileName, "{time}", now.Format("15-04-05"))
		// {index}占位符在去重时处理
	} else {
		// 使用默认模板：RecordDesktop_{date}_{time}
		fileName = fmt.Sprintf("RecordDesktop_%s_%s", now.Format("2006-01-02"), now.Format("15-04-05"))
	}

	// 拼接扩展名
	fileName = fmt.Sprintf("%s.%s", fileName, format)

	// 检查文件是否已存在，如果存在则添加序号
	filePath := filepath.Join(m.outputDir, fileName)
	counter := 1
	for {
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			break
		}
		// 添加序号避免文件名冲突
		if m.fileNameTemplate != "" && strings.Contains(m.fileNameTemplate, "{index}") {
			// 模板中包含{index}占位符，替换它
			fileName = m.fileNameTemplate
			fileName = strings.ReplaceAll(fileName, "{date}", now.Format("2006-01-02"))
			fileName = strings.ReplaceAll(fileName, "{time}", now.Format("15-04-05"))
			fileName = strings.ReplaceAll(fileName, "{index}", fmt.Sprintf("%d", counter))
			fileName = fmt.Sprintf("%s.%s", fileName, format)
		} else {
			// 默认添加序号后缀
			fileName = fmt.Sprintf("RecordDesktop_%s_%s_%d.%s", now.Format("2006-01-02"), now.Format("15-04-05"), counter, format)
		}
		filePath = filepath.Join(m.outputDir, fileName)
		counter++
	}

	return filePath, nil
}

// GetFileInfo 获取文件信息
func (m *OutputManager) GetFileInfo(filePath string) (*OutputFileInfo, error) {
	// 获取文件信息
	info, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return &OutputFileInfo{
				FilePath:    filePath,
				IsAvailable: false,
			}, nil
		}
		return nil, fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 获取文件扩展名
	ext := filepath.Ext(filePath)
	format := ""
	if len(ext) > 1 {
		format = ext[1:] // 去掉点号
	}

	return &OutputFileInfo{
		FileName:    info.Name(),
		FilePath:    filePath,
		FileSize:    info.Size(),
		Format:      format,
		CreatedAt:   info.ModTime(),
		IsAvailable: true,
	}, nil
}

// ListRecordings 列出录制文件
// CO-02修复：添加锁保护
// EH-02修复：entry.Info()错误不再静默跳过，添加日志
func (m *OutputManager) ListRecordings() ([]*OutputFileInfo, error) {
	// 确保输出目录存在
	if err := m.EnsureOutputDir(); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// 读取目录
	entries, err := os.ReadDir(m.outputDir)
	if err != nil {
		return nil, fmt.Errorf("读取输出目录失败: %w", err)
	}

	var recordings []*OutputFileInfo
	for _, entry := range entries {
		// 跳过目录
		if entry.IsDir() {
			continue
		}

		// 检查文件扩展名
		ext := filepath.Ext(entry.Name())
		if ext != ".mp4" && ext != ".mkv" {
			continue
		}

		// EH-02修复：获取文件信息，记录错误而非静默跳过
		info, err := entry.Info()
		if err != nil {
			log.Printf("[输出管理] 获取文件信息失败: %s, 错误: %v", entry.Name(), err)
			continue
		}

		format := ""
		if len(ext) > 1 {
			format = ext[1:]
		}

		recordings = append(recordings, &OutputFileInfo{
			FileName:    entry.Name(),
			FilePath:    filepath.Join(m.outputDir, entry.Name()),
			FileSize:    info.Size(),
			Format:      format,
			CreatedAt:   info.ModTime(),
			IsAvailable: true,
		})
	}

	return recordings, nil
}

// DeleteRecording 删除录制文件
func (m *OutputManager) DeleteRecording(filePath string) error {
	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("文件不存在: %s", filePath)
	}

	// 安全检查：解析符号链接后再进行路径比较，防止符号链接路径遍历攻击
	// 攻击者可能在输出目录内创建指向系统关键文件的符号链接，绕过路径检查删除任意文件
	// 使用 filepath.EvalSymlinks 获取真实路径后再比较

	// 获取输出目录的真实路径（解析符号链接）
	realOutputDir, err := filepath.EvalSymlinks(m.outputDir)
	if err != nil {
		// 如果解析符号链接失败（如路径不存在），回退到使用绝对路径
		absOutputDir, err := filepath.Abs(m.outputDir)
		if err != nil {
			return fmt.Errorf("获取输出目录绝对路径失败: %w", err)
		}
		realOutputDir = absOutputDir
	}

	// 获取文件的真实路径（解析符号链接）
	realFilePath, err := filepath.EvalSymlinks(filePath)
	if err != nil {
		// 如果解析符号链接失败（如路径不存在），回退到使用绝对路径
		absFilePath, err := filepath.Abs(filePath)
		if err != nil {
			return fmt.Errorf("获取文件绝对路径失败: %w", err)
		}
		realFilePath = absFilePath
	}

	// 确保文件在输出目录内（使用真实路径比较，防止符号链接绕过）
	if filepath.Dir(realFilePath) != realOutputDir {
		return fmt.Errorf("文件不在输出目录内，拒绝删除")
	}

	// 删除文件
	err = os.Remove(filePath)
	if err != nil {
		return fmt.Errorf("删除文件失败: %w", err)
	}

	return nil
}

// FormatFileSize 已迁移至 internal/ffmpeg/util.go，其他文件统一引用 ffmpeg.FormatFileSize
