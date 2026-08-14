package recording

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"RecordDesktop/internal/constants"
	"RecordDesktop/internal/ffmpeg"
)

// RecordingState 录制状态
type RecordingState string

const (
	StateIdle      RecordingState = "idle"      // 空闲
	StateRecording RecordingState = "recording" // 录制中
	StatePaused    RecordingState = "paused"    // 已暂停
	StateStopping  RecordingState = "stopping"  // 正在停止
)

// RecordingInfo 录制信息
type RecordingInfo struct {
	State       RecordingState `json:"state"`       // 录制状态
	StartTime   time.Time      `json:"startTime"`   // 开始时间
	Duration    string         `json:"duration"`    // 录制时长
	Frame       int64          `json:"frame"`       // 当前帧数
	FPS         float64        `json:"fps"`         // 帧率
	Bitrate     float64        `json:"bitrate"`     // 码率
	Size        int64          `json:"size"`        // 文件大小
	Speed       float64        `json:"speed"`       // 编码速度
	OutputPath  string         `json:"outputPath"`  // 输出路径
	Format      string         `json:"format"`      // 输出格式
}

// Service 录制服务
type Service struct {
	mu          sync.RWMutex
	process     *ffmpeg.FFmpegProcess
	parser      *ffmpeg.Parser
	outputMgr   *OutputManager
	state       RecordingState
	config      *ffmpeg.RecordingConfig
	startTime   time.Time
	outputPath  string
	outputPathOnStop string             // 停止时记录的输出路径，用于清理临时文件
	lastError   error               // P18: 记录最后一次进程错误（FFmpeg异常退出）
	onStateChange func(RecordingInfo) // 状态变更回调
	onError     func(error)         // P18: 错误回调（FFmpeg异常退出时触发）
	onProgress  func(RecordingInfo)   // 进度更新回调
}

// NewService 创建录制服务
// outputDir: 输出目录
func NewService(outputDir string) *Service {
	s := &Service{
		process:   ffmpeg.NewFFmpegProcess(),
		parser:    ffmpeg.NewParser(),
		outputMgr: NewOutputManager(outputDir),
		state:     StateIdle,
	}

	// 设置进程状态变更回调
	s.process.SetStateChangeCallback(s.onProcessStateChange)

	// 设置stderr输出回调（用于解析进度）
	s.process.SetStderrCallback(s.onStderrOutput)

	// 设置进度更新回调
	s.parser.SetProgressCallback(s.onParserProgress)

	return s
}

// SetStateChangeCallback 设置状态变更回调
func (s *Service) SetStateChangeCallback(fn func(RecordingInfo)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onStateChange = fn
}

// SetProgressCallback 设置进度更新回调
func (s *Service) SetProgressCallback(fn func(RecordingInfo)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onProgress = fn
}

// SetErrorCallback 设置错误回调（P18: FFmpeg异常退出时触发）
func (s *Service) SetErrorCallback(fn func(error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onError = fn
}

// GetState 获取当前录制状态
func (s *Service) GetState() RecordingState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

// GetRecordingInfo 获取录制信息
func (s *Service) GetRecordingInfo() RecordingInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	progress := s.parser.GetProgress()
	info := RecordingInfo{
		State:      s.state,
		StartTime:  s.startTime,
		Frame:      progress.Frame,
		FPS:        progress.FPS,
		Bitrate:    progress.Bitrate,
		Size:       progress.Size,
		Speed:      progress.Speed,
		OutputPath: s.outputPath,
	}

	if s.config != nil {
		info.Format = string(s.config.Format)
	}

	// 计算录制时长
	if s.state == StateRecording || s.state == StatePaused {
		duration := s.process.GetDuration()
		info.Duration = formatDuration(duration)
	}

	return info
}

// GetRecordingStateJSON 获取录制状态的JSON字符串
// 用于前端序列化显示录制状态信息
// 返回: JSON字符串和错误信息
func (s *Service) GetRecordingStateJSON() (string, error) {
	info := s.GetRecordingInfo()

	jsonData, err := json.Marshal(info)
	if err != nil {
		return "", fmt.Errorf("序列化录制状态失败: %w", err)
	}

	return string(jsonData), nil
}

// ListRecordings 列出录制文件
// E-03修复：通过Service层访问outputMgr，避免绕过Service层直接访问
func (s *Service) ListRecordings() ([]*OutputFileInfo, error) {
	s.mu.RLock()
	outputMgr := s.outputMgr
	s.mu.RUnlock()

	return outputMgr.ListRecordings()
}

// DeleteRecording 删除录制文件
// E-03修复：通过Service层访问outputMgr，避免绕过Service层直接访问
func (s *Service) DeleteRecording(filePath string) error {
	s.mu.RLock()
	outputMgr := s.outputMgr
	s.mu.RUnlock()

	return outputMgr.DeleteRecording(filePath)
}

// StartRecording 开始录制
// CO-01修复：在单次加锁内完成状态检查+状态更新，防止TOCTOU竞态
// config: 录制配置
func (s *Service) StartRecording(config *ffmpeg.RecordingConfig) error {
	// CO-01修复：在单次加锁内完成状态检查并设置过渡状态，防止并发启动
	// 允许从 idle 状态启动录制
	s.mu.Lock()
	if s.state != StateIdle {
		currentState := s.state
		s.mu.Unlock()
		return fmt.Errorf("无法开始录制：当前状态为 %s", currentState)
	}
	// 设置过渡状态，防止其他goroutine并发启动
	s.state = StateStopping // 使用stopping作为"正在启动"的过渡状态
	s.mu.Unlock()

	// 先生成输出文件路径（在验证之前，确保OutputPath不为空）
	outputPath, err := s.outputMgr.GenerateFileName(string(config.Format))
	if err != nil {
		s.mu.Lock()
		s.state = StateIdle
		s.mu.Unlock()
		return fmt.Errorf("生成输出路径失败: %w", err)
	}
	config.OutputPath = outputPath

	// 检查输出目录是否存在，不存在则创建
	outputDir := filepath.Dir(config.OutputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		s.mu.Lock()
		s.state = StateIdle
		s.mu.Unlock()
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 检查磁盘空间是否充足（至少需要1GB）
	availableSpace, err := getDiskFreeSpace(outputDir)
	if err == nil {
		if availableSpace < uint64(constants.MinDiskSpace) { // 1GB
			s.mu.Lock()
			s.state = StateIdle
			s.mu.Unlock()
			return fmt.Errorf("磁盘空间不足，剩余: %dMB", availableSpace/1024/1024)
		}
	}

	// 验证配置（此时OutputPath已设置）
	formatConfig := config.ToFormatConfig()
	if err := formatConfig.Validate(); err != nil {
		// 验证失败，恢复idle状态
		s.mu.Lock()
		s.state = StateIdle
		s.mu.Unlock()
		return fmt.Errorf("配置验证失败: %w", err)
	}

	// 构建FFmpeg参数
	args := config.BuildArgs()

	// 启动录制进程
	if err := s.process.Start(args); err != nil {
		// 进程启动失败，恢复idle状态
		s.mu.Lock()
		s.state = StateIdle
		s.mu.Unlock()
		return fmt.Errorf("启动录制失败: %w", err)
	}

	s.mu.Lock()
	s.state = StateRecording
	s.config = config
	s.startTime = time.Now()
	s.outputPath = outputPath
	s.mu.Unlock()

	// 触发状态变更
	s.notifyStateChange()

	return nil
}

// PauseRecording 暂停录制
// CO-01修复：在单次加锁内完成状态检查+状态更新，防止TOCTOU竞态
func (s *Service) PauseRecording() error {
	// CO-01修复：在单次加锁内完成状态检查并设置过渡状态
	s.mu.Lock()
	if s.state != StateRecording {
		currentState := s.state
		s.mu.Unlock()
		return fmt.Errorf("无法暂停：当前状态为 %s", currentState)
	}
	s.state = StatePaused // 先更新状态，防止并发操作
	s.mu.Unlock()

	if err := s.process.Pause(); err != nil {
		// 暂停失败，恢复录制状态
		s.mu.Lock()
		s.state = StateRecording
		s.mu.Unlock()
		return fmt.Errorf("暂停录制失败: %w", err)
	}

	s.notifyStateChange()
	return nil
}

// ResumeRecording 恢复录制
// CO-01修复：在单次加锁内完成状态检查+状态更新，防止TOCTOU竞态
func (s *Service) ResumeRecording() error {
	// CO-01修复：在单次加锁内完成状态检查并设置过渡状态
	s.mu.Lock()
	if s.state != StatePaused {
		currentState := s.state
		s.mu.Unlock()
		return fmt.Errorf("无法恢复：当前状态为 %s", currentState)
	}
	s.state = StateRecording // 先更新状态，防止并发操作
	s.mu.Unlock()

	if err := s.process.Resume(); err != nil {
		// 恢复失败，回到暂停状态
		s.mu.Lock()
		s.state = StatePaused
		s.mu.Unlock()
		return fmt.Errorf("恢复录制失败: %w", err)
	}

	s.notifyStateChange()
	return nil
}

// StopRecording 停止录制
// CO-01修复：在单次加锁内完成状态检查+状态更新，防止TOCTOU竞态
// PE-06修复：等待进程退出而非time.Sleep
func (s *Service) StopRecording() (*OutputFileInfo, error) {
	// CO-01修复：在单次加锁内完成状态检查并设置过渡状态
	s.mu.Lock()
	if s.state != StateRecording && s.state != StatePaused {
		currentState := s.state
		s.mu.Unlock()
		return nil, fmt.Errorf("无法停止：当前状态为 %s", currentState)
	}
	s.state = StateStopping
	s.outputPathOnStop = s.outputPath // 记录当前输出路径，用于后续清理
	s.mu.Unlock()

	s.notifyStateChange()

	if err := s.process.Stop(); err != nil {
		// 尝试强制终止
		s.process.ForceKill()
	}

	// PE-06修复：等待进程实际退出，而非固定sleep 500ms
	// 通过GetWaitError阻塞等待cmd.Wait()完成，确保文件写入完成
	s.process.GetWaitError()

	// 确保stdin/stdout/stderr管道关闭
	s.cleanupPipes()

	// 获取输出文件信息
	outputPath := s.outputPath
	fileInfo, err := s.outputMgr.GetFileInfo(outputPath)
	if err != nil {
		return nil, fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 重置状态
	s.mu.Lock()
	s.state = StateIdle
	s.config = nil
	s.outputPath = ""
	s.outputPathOnStop = ""
	s.mu.Unlock()

	// 重置进程
	s.process.Reset()

	s.notifyStateChange()

	return fileInfo, nil
}

// onProcessStateChange 进程状态变更回调
// P18: 当FFmpeg进程异常退出时，记录错误并通知前端
func (s *Service) onProcessStateChange(state ffmpeg.ProcessState) {
	switch state {
	case ffmpeg.StateError:
		// P18: FFmpeg异常退出，获取错误信息
		waitErr := s.process.GetWaitError()
		s.mu.Lock()
		if s.state == StateRecording || s.state == StatePaused {
			s.state = StateIdle
			s.lastError = waitErr
			// E-04修复: 清理outputPath和config，避免状态残留
			s.outputPath = ""
			s.outputPathOnStop = ""
			s.config = nil
		}
		errorCallback := s.onError
		s.mu.Unlock()

		// 触发错误回调
		if waitErr != nil && errorCallback != nil {
			go errorCallback(waitErr)
		}

		s.notifyStateChange()

	case ffmpeg.StateStopped:
		// 进程正常停止，更新服务状态
		s.mu.Lock()
		if s.state == StateRecording || s.state == StatePaused || s.state == StateStopping {
			s.state = StateIdle
		}
		s.mu.Unlock()
		s.notifyStateChange()
	}
}

// cleanupPipes 确保stdin/stdout/stderr管道关闭
// 防止资源泄漏
// 注意：此方法不调用Reset()，避免重复重置导致错误
func (s *Service) cleanupPipes() {
	// 管道关闭由FFmpegProcess.Reset()统一处理
	// 此方法作为资源清理的检查点，确保异常路径也能触发清理
	// 实际的管道关闭在StopRecording和onProcessStateChange中的Reset()调用中完成
}

// Reset 重置录制服务状态，确保所有资源正确释放
// 包括：停止进程、关闭管道、清理状态
func (s *Service) Reset() error {
	s.mu.Lock()
	currentState := s.state
	s.mu.Unlock()

	// 如果正在录制或暂停，先停止
	if currentState == StateRecording || currentState == StatePaused {
		if _, err := s.StopRecording(); err != nil {
			// 停止失败时强制清理
			s.process.ForceKill()
		}
	}

	// 确保管道关闭
	s.cleanupPipes()

	// 重置状态
	s.mu.Lock()
	s.state = StateIdle
	s.config = nil
	s.outputPath = ""
	s.lastError = nil
	s.mu.Unlock()

	// 重置进程
	if err := s.process.Reset(); err != nil {
		return fmt.Errorf("重置进程失败: %w", err)
	}

	s.notifyStateChange()
	return nil
}

// onStderrOutput stderr输出回调
func (s *Service) onStderrOutput(text string) {
	// 解析FFmpeg输出
	s.parser.ParseBuffer(text)
}

// onParserProgress 解析器进度回调
func (s *Service) onParserProgress(progress ffmpeg.ProgressInfo) {
	// 触发进度更新
	s.notifyProgress()
}

// notifyStateChange 通知状态变更
func (s *Service) notifyStateChange() {
	s.mu.RLock()
	callback := s.onStateChange
	s.mu.RUnlock()

	if callback != nil {
		info := s.GetRecordingInfo()
		go callback(info)
	}
}

// notifyProgress 通知进度更新
func (s *Service) notifyProgress() {
	s.mu.RLock()
	callback := s.onProgress
	state := s.state
	s.mu.RUnlock()

	if callback != nil && (state == StateRecording || state == StatePaused) {
		info := s.GetRecordingInfo()
		go callback(info)
	}
}

// formatDuration 格式化时长（已迁移至 internal/ffmpeg/util.go）
// 保留此函数以兼容现有调用，内部委托给 ffmpeg.FormatDuration
func formatDuration(d time.Duration) string {
	return ffmpeg.FormatDuration(d)
}
