package ffmpeg

import (
	"context"
	"fmt"
	"io"
	"log"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ProcessState 表示FFmpeg进程状态
type ProcessState int

const (
	StateIdle       ProcessState = iota // 空闲
	StateRecording                      // 录制中
	StatePaused                         // 已暂停
	StateStopping                       // 正在停止
	StateStopped                        // 已停止
	StateError                          // 错误
)

// String 返回状态的字符串表示
func (s ProcessState) String() string {
	switch s {
	case StateIdle:
		return "idle"
	case StateRecording:
		return "recording"
	case StatePaused:
		return "paused"
	case StateStopping:
		return "stopping"
	case StateStopped:
		return "stopped"
	case StateError:
		return "error"
	default:
		return "unknown"
	}
}

// FFmpegProcess FFmpeg子进程管理器
type FFmpegProcess struct {
	mu          sync.RWMutex        // 读写锁
	cmd         *exec.Cmd           // FFmpeg命令
	state       ProcessState        // 当前状态
	startTime   time.Time           // 开始时间
	pauseTime   time.Time           // 暂停时间
	pauseDuration time.Duration     // 累计暂停时长
	stderrPipe  io.ReadCloser       // stderr管道
	stdinPipe   io.WriteCloser      // stdin管道（用于发送'q'停止命令）
	stderrBuf   []byte              // stderr缓冲区
	onStateChange func(ProcessState) // 状态变更回调
	onStderr    func(string)        // stderr输出回调
	pid         int                 // 进程ID
	waitDone    chan struct{}        // cmd.Wait() 完成信号通道（关闭表示已结束）
	waitErr     error               // cmd.Wait() 返回的错误（waitDone关闭后可安全读取）
	waitOnce    sync.Once           // 保护 cmd.Wait() 只被调用一次，避免重复调用导致 panic
	stderrCtx   context.Context     // PE-03: readStderr goroutine的context
	stderrCancel context.CancelFunc // PE-03: 取消readStderr goroutine
	lastStderrLines []string        // 保存最后的stderr输出，用于错误诊断
	stderrReceived  chan struct{}    // 第一次收到stderr输出时关闭，用于启动超时检测
}

// NewFFmpegProcess 创建新的FFmpeg进程管理器
func NewFFmpegProcess() *FFmpegProcess {
	return &FFmpegProcess{
		state:      StateIdle,
		waitDone:   make(chan struct{}),
	}
}

// SetStateChangeCallback 设置状态变更回调
func (p *FFmpegProcess) SetStateChangeCallback(fn func(ProcessState)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.onStateChange = fn
}

// SetStderrCallback 设置stderr输出回调
func (p *FFmpegProcess) SetStderrCallback(fn func(string)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.onStderr = fn
}

// GetState 获取当前状态
func (p *FFmpegProcess) GetState() ProcessState {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.state
}

// GetPID 获取进程ID
func (p *FFmpegProcess) GetPID() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.pid
}

// IsAlive 检查FFmpeg进程是否存活
// 通过检查进程状态和waitDone通道判断进程是否仍在运行
// 返回true表示进程正在运行（录制中或暂停状态）
func (p *FFmpegProcess) IsAlive() bool {
	p.mu.RLock()
	state := p.state
	p.mu.RUnlock()

	// 只有录制中或暂停状态才认为进程存活
	if state != StateRecording && state != StatePaused {
		return false
	}

	// 非阻塞检查waitDone通道，如果已关闭说明进程已退出
	select {
	case <-p.waitDone:
		return false // 进程已退出
	default:
		return true // 进程仍在运行
	}
}

// WaitDone 返回waitDone通道，用于外部监听进程退出
// 适用于录制中定期检查进程状态的场景
func (p *FFmpegProcess) WaitDone() <-chan struct{} {
	return p.waitDone
}

// GetDuration 获取录制时长（扣除暂停时间）
func (p *FFmpegProcess) GetDuration() time.Duration {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.state == StateIdle || p.state == StateStopped {
		return 0
	}

	elapsed := time.Since(p.startTime) - p.pauseDuration
	if p.state == StatePaused {
		elapsed -= time.Since(p.pauseTime)
	}
	return elapsed
}

// setState 设置状态并触发回调
func (p *FFmpegProcess) setState(state ProcessState) {
	p.mu.Lock()
	oldState := p.state
	p.state = state
	callback := p.onStateChange
	p.mu.Unlock()

	// 状态变更时触发回调
	if oldState != state && callback != nil {
		go callback(state)
	}
}

// Start 启动FFmpeg录制进程
// args: FFmpeg命令行参数
func (p *FFmpegProcess) Start(args []string) error {
	p.mu.Lock()
	// 允许从 idle、stopped、error 状态启动（error 表示上次录制失败，可以重试）
	if p.state != StateIdle && p.state != StateStopped && p.state != StateError {
		p.mu.Unlock()
		return fmt.Errorf("无法启动：当前状态为 %s", p.state)
	}
	p.mu.Unlock()

	// 创建FFmpeg命令（优先使用本地目录的 ffmpeg，回退到 PATH）
	cmd := exec.Command(GetFFmpegPath(), args...)

	// 记录FFmpeg命令用于调试
	log.Printf("[FFmpeg] 执行命令: ffmpeg %s", strings.Join(args, " "))

	// 设置stderr管道用于解析进度信息
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("创建stderr管道失败: %w", err)
	}

	// 设置stdin管道（用于发送'q'命令优雅停止FFmpeg）
	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("创建stdin管道失败: %w", err)
	}

	// 设置stdout为null（不需要stdout输出）
	cmd.Stdout = nil

	// 设置进程组，便于后续终止子进程
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}

	// PE-03修复：创建context用于取消readStderr goroutine
	stderrCtx, stderrCancel := context.WithCancel(context.Background())

	p.mu.Lock()
	p.cmd = cmd
	p.stderrPipe = stderrPipe
	p.stdinPipe = stdinPipe
	p.startTime = time.Now()
	p.pauseDuration = 0
	p.stderrCtx = stderrCtx
	p.stderrCancel = stderrCancel
	p.stderrReceived = make(chan struct{}) // 初始化启动检测通道
	p.mu.Unlock()

	// 启动进程
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动FFmpeg失败: %w", err)
	}

	p.mu.Lock()
	p.pid = cmd.Process.Pid
	p.mu.Unlock()

	p.setState(StateRecording)

	// 启动stderr读取goroutine
	go p.readStderr()

	// 启动后监控是否真正开始输出
	go func() {
		// 等待第一次 stderr 输出，最多等待10秒
		select {
		case <-p.stderrReceived:
			// 收到 stderr 输出，FFmpeg 正常运行
			return
		case <-time.After(10 * time.Second):
			// 10秒无输出，判定为卡死
			log.Printf("[FFmpeg] 启动超时：10秒内未收到任何输出，可能卡在初始化")
			p.ForceKill()
		}
	}()

	// 启动进程监控goroutine
	go p.monitorProcess()

	return nil
}

// readStderr 读取stderr输出
// PE-03修复：增加context取消机制，防止goroutine泄漏
func (p *FFmpegProcess) readStderr() {
	p.mu.RLock()
	pipe := p.stderrPipe
	ctx := p.stderrCtx
	p.mu.RUnlock()

	if pipe == nil || ctx == nil {
		return
	}

	buf := make([]byte, 4096)
	stderrSignaled := false // 是否已通知stderrReceived
	for {
		select {
		case <-ctx.Done():
			// context已取消，退出goroutine避免泄漏
			return
		default:
		}

		n, err := pipe.Read(buf)
		if n > 0 {
			text := string(buf[:n])

			// 第一次收到stderr输出时，通知启动超时检测
			if !stderrSignaled {
				stderrSignaled = true
				p.closeStderrReceived()
			}

			// 记录FFmpeg stderr输出用于调试
			log.Printf("[FFmpeg stderr] %s", text)

			// 保存最后的stderr输出用于错误诊断（最多保留10行）
			p.mu.Lock()
			p.lastStderrLines = append(p.lastStderrLines, text)
			if len(p.lastStderrLines) > 10 {
				p.lastStderrLines = p.lastStderrLines[1:]
			}
			p.mu.Unlock()

			p.mu.RLock()
			callback := p.onStderr
			p.mu.RUnlock()

			if callback != nil {
				callback(text)
			}
		}
		if err != nil {
			break
		}
	}
}

// monitorProcess 监控进程退出
// 通过 waitOnce 确保 waitDone 通道只关闭一次，结果通过 waitDone 通道通知其他等待方
func (p *FFmpegProcess) monitorProcess() {
	p.mu.RLock()
	cmd := p.cmd
	p.mu.RUnlock()

	if cmd == nil {
		p.closeWaitDone()
		return
	}

	// cmd.Wait() 必须被调用一次（Go 的要求：每个成功启动的 Cmd 只能 Wait 一次）
	// 即使 ForceKill 已关闭 waitDone，此处仍需调用 cmd.Wait() 以回收进程资源
	p.waitErr = cmd.Wait()

	// 安全关闭 waitDone 通道，使用 waitOnce 防止与 ForceKill 重复关闭
	p.closeWaitDone()

	// 关闭 stderr 管道，使 readStderr goroutine 中的 pipe.Read() 退出阻塞
	p.mu.Lock()
	if p.stderrPipe != nil {
		p.stderrPipe.Close()
		p.stderrPipe = nil
	}
	p.mu.Unlock()

	p.mu.RLock()
	currentState := p.state
	p.mu.RUnlock()

	// 如果是正在停止状态，说明是正常退出（由 Stop 触发）
	if currentState == StateStopping {
		p.setState(StateStopped)
		return
	}

	// 如果是录制中或暂停状态退出，说明是异常退出
	if currentState == StateRecording || currentState == StatePaused {
		if p.waitErr != nil {
			// 记录最后的stderr输出用于错误诊断
			p.mu.RLock()
			lastStderr := strings.Join(p.lastStderrLines, "\n")
			p.mu.RUnlock()
			if lastStderr != "" {
				log.Printf("[FFmpeg] 录制失败，最后输出:\n%s", lastStderr)
			}
			p.setState(StateError)
		} else {
			p.setState(StateStopped)
		}
	}
}

// Pause 暂停录制（发送SIGSTOP信号）
func (p *FFmpegProcess) Pause() error {
	p.mu.Lock()
	if p.state != StateRecording {
		p.mu.Unlock()
		return fmt.Errorf("无法暂停：当前状态为 %s", p.state)
	}
	cmd := p.cmd
	p.pauseTime = time.Now()
	p.mu.Unlock()

	if cmd == nil || cmd.Process == nil {
		return fmt.Errorf("进程不存在")
	}

	// Windows下使用DebugActiveProcess暂停进程
	// 通过发送CTRL_BREAK_EVENT到进程组来模拟暂停效果
	// 注意：Windows下FFmpeg没有原生SIGSTOP，使用进程挂起方式
	err := suspendProcess(cmd.Process.Pid)
	if err != nil {
		return fmt.Errorf("暂停进程失败: %w", err)
	}

	p.setState(StatePaused)
	return nil
}

// Resume 恢复录制
func (p *FFmpegProcess) Resume() error {
	p.mu.Lock()
	if p.state != StatePaused {
		p.mu.Unlock()
		return fmt.Errorf("无法恢复：当前状态为 %s", p.state)
	}
	pid := p.pid
	p.pauseDuration += time.Since(p.pauseTime)
	p.mu.Unlock()

	// 恢复进程执行
	err := resumeProcess(pid)
	if err != nil {
		return fmt.Errorf("恢复进程失败: %w", err)
	}

	p.setState(StateRecording)
	return nil
}

// Stop 停止录制（发送'q'命令优雅退出FFmpeg）
func (p *FFmpegProcess) Stop() error {
	p.mu.Lock()
	if p.state != StateRecording && p.state != StatePaused {
		p.mu.Unlock()
		return fmt.Errorf("无法停止：当前状态为 %s", p.state)
	}
	cmd := p.cmd
	pid := p.pid
	stdinPipe := p.stdinPipe
	currentState := p.state
	p.mu.Unlock()

	if cmd == nil || cmd.Process == nil {
		return fmt.Errorf("进程不存在")
	}

	// 如果是暂停状态，先恢复进程，否则无法接收命令
	if currentState == StatePaused {
		resumeProcess(pid)
	}

	// 设置为正在停止状态
	p.setState(StateStopping)

	// 通过stdin发送'q'命令让FFmpeg优雅退出
	// FFmpeg会完成当前帧的写入后退出，确保MP4文件完整
	if stdinPipe != nil {
		writeDone := make(chan error, 1)
		go func() {
			_, err := stdinPipe.Write([]byte("q\n"))
			writeDone <- err
		}()

		select {
		case err := <-writeDone:
			if err != nil {
				log.Printf("[FFmpeg] 发送'q'命令失败: %v，尝试强制终止", err)
				return p.ForceKill()
			}
			// 关闭stdin管道
			stdinPipe.Close()
		case <-time.After(3 * time.Second):
			log.Printf("[FFmpeg] 发送'q'命令超时，尝试强制终止")
			stdinPipe.Close()
			return p.ForceKill()
		}
	} else {
		// 没有stdin管道，强制终止
		return p.ForceKill()
	}

	// 等待进程退出，最多等待5秒
	// 通过 waitDone 通道等待 monitorProcess 中 cmd.Wait() 的结果
	// 避免在 Stop() 中重复调用 cmd.Wait()，防止 goroutine 泄漏
	select {
	case <-p.waitDone:
		// 进程已退出，状态由 monitorProcess 负责更新
		return nil
	case <-time.After(5 * time.Second):
		// 超时后强制终止
		return p.ForceKill()
	}
}

// ForceKill 强制终止进程
func (p *FFmpegProcess) ForceKill() error {
	p.mu.Lock()
	cmd := p.cmd
	pid := p.pid
	// PE-03修复：取消readStderr goroutine的context，防止泄漏
	stderrCancel := p.stderrCancel
	p.mu.Unlock()

	if cmd == nil || cmd.Process == nil {
		// 确保关闭 waitDone 通道，避免状态永远卡在"停止中"
		p.closeWaitDone()
		return fmt.Errorf("进程不存在")
	}

	// 取消readStderr context
	if stderrCancel != nil {
		stderrCancel()
	}

	// 关闭 stderr 管道，防止 readStderr goroutine 泄漏
	p.mu.Lock()
	if p.stderrPipe != nil {
		p.stderrPipe.Close()
		p.stderrPipe = nil
	}
	p.mu.Unlock()

	// 终止进程及其所有子进程
	err := killProcessTree(pid)
	if err != nil {
		// 尝试直接kill
		err = cmd.Process.Kill()
		if err != nil {
			// 即使 kill 失败，也要确保 waitDone 关闭，避免状态永远卡在"停止中"
			p.closeWaitDone()
			return fmt.Errorf("强制终止进程失败: %w", err)
		}
	}

	// 不在此处设置 StateStopped，由 monitorProcess 在 cmd.Wait() 返回后统一处理状态变更
	// 避免 setState(StateStopped) 被重复调用
	return nil
}

// closeWaitDone 安全关闭 waitDone 通道，通过 waitOnce 确保只关闭一次
func (p *FFmpegProcess) closeWaitDone() {
	p.waitOnce.Do(func() {
		close(p.waitDone)
	})
}

// closeStderrReceived 安全关闭 stderrReceived 通道，通知启动超时检测 FFmpeg 已正常输出
func (p *FFmpegProcess) closeStderrReceived() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stderrReceived != nil {
		close(p.stderrReceived)
		p.stderrReceived = nil // 防止重复关闭
	}
}

// GetWaitError 获取进程退出时的错误信息
// 用于 P18 - FFmpeg异常退出时获取具体错误原因
// 只有在进程退出后（waitDone 通道关闭）才可安全调用
func (p *FFmpegProcess) GetWaitError() error {
	// 等待进程退出完成
	<-p.waitDone
	return p.waitErr
}

// Reset 重置进程状态，准备下一次录制
func (p *FFmpegProcess) Reset() error {
	p.mu.Lock()
	if p.state != StateStopped && p.state != StateError && p.state != StateIdle {
		p.mu.Unlock()
		return fmt.Errorf("无法重置：当前状态为 %s", p.state)
	}

	// PE-03修复：取消readStderr goroutine的context，防止泄漏
	if p.stderrCancel != nil {
		p.stderrCancel()
	}

	p.cmd = nil
	p.pid = 0
	p.stderrPipe = nil
	p.stderrBuf = nil
	p.startTime = time.Time{}
	p.pauseTime = time.Time{}
	p.pauseDuration = 0
	p.waitDone = make(chan struct{}) // 重置等待通道，供下次录制使用
	p.waitOnce = sync.Once{}         // 重置 Once，允许下次录制调用 cmd.Wait()
	p.waitErr = nil                  // 清除上次的错误
	p.stderrCtx = nil
	p.stderrCancel = nil
	p.lastStderrLines = nil          // 清除上次的stderr输出
	p.stderrReceived = nil           // 清除启动检测通道
	p.mu.Unlock()

	p.setState(StateIdle)
	return nil
}
