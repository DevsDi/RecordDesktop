package ffmpeg

import (
	"fmt"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"
)

var (
	modkernel32    = syscall.NewLazyDLL("kernel32.dll")
	modntdll       = syscall.NewLazyDLL("ntdll.dll")
	procOpenThread = modkernel32.NewProc("OpenThread")
	procSuspendThread = modkernel32.NewProc("SuspendThread")
	procResumeThread  = modkernel32.NewProc("ResumeThread")
	procCloseHandle   = modkernel32.NewProc("CloseHandle")
	procCreateToolhelp32Snapshot = modkernel32.NewProc("CreateToolhelp32Snapshot")
	procThread32First = modkernel32.NewProc("Thread32First")
	procThread32Next  = modkernel32.NewProc("Thread32Next")
)

const (
	THREAD_SUSPEND_RESUME = 0x0002
	THREAD_ALL_ACCESS     = 0x1F03FF
	TH32CS_SNAPTHREAD    = 0x00000004
)

// ThreadEntry32 Windows线程条目结构
type ThreadEntry32 struct {
	Size           uint32
	Usage          uint32
	ThreadID       uint32
	OwnerProcessID uint32
	BasePri        int32
	DeltaPri       int32
	Flags          uint32
}

// suspendProcess 挂起Windows进程的所有线程
// 如果任何线程挂起失败，会自动恢复已成功挂起的线程，避免进程处于部分挂起的不一致状态
func suspendProcess(pid int) error {
	// 获取进程的所有线程快照
	snapshot, _, err := procCreateToolhelp32Snapshot.Call(TH32CS_SNAPTHREAD, 0)
	if snapshot == 0 {
		return fmt.Errorf("创建线程快照失败: %v", err)
	}
	defer procCloseHandle.Call(snapshot)

	var te32 ThreadEntry32
	te32.Size = uint32(unsafe.Sizeof(te32))

	// 遍历所有线程
	ret, _, _ := procThread32First.Call(snapshot, uintptr(unsafe.Pointer(&te32)))
	if ret == 0 {
		return fmt.Errorf("获取第一个线程失败")
	}

	// 记录已成功挂起的线程句柄，用于失败时恢复
	var suspendedThreads []uintptr
	var firstErr error

	for {
		// 找到属于目标进程的线程
		if te32.OwnerProcessID == uint32(pid) {
			// 打开线程
			thread, _, err := procOpenThread.Call(
				THREAD_SUSPEND_RESUME,
				0,
				uintptr(te32.ThreadID),
			)
			if thread == 0 {
				// 打开线程失败，记录第一个错误，不立即返回
				if firstErr == nil {
					firstErr = fmt.Errorf("打开线程失败: %v", err)
				}
			} else {
				// 挂起线程
				ret, _, _ := procSuspendThread.Call(thread)
				if ret == 0xFFFFFFFF {
					// 挂起失败，记录错误并关闭句柄
					procCloseHandle.Call(thread)
					if firstErr == nil {
						firstErr = fmt.Errorf("挂起线程失败")
					}
				} else {
					// 挂起成功，记录句柄用于可能的恢复操作
					suspendedThreads = append(suspendedThreads, thread)
				}
			}
		}

		// 获取下一个线程
		ret, _, _ := procThread32Next.Call(snapshot, uintptr(unsafe.Pointer(&te32)))
		if ret == 0 {
			break
		}
	}

	// 如果有任何线程挂起失败，恢复所有已成功挂起的线程
	if firstErr != nil {
		for _, thread := range suspendedThreads {
			procResumeThread.Call(thread)
			procCloseHandle.Call(thread)
		}
		return firstErr
	}

	// 全部挂起成功，关闭所有句柄
	for _, thread := range suspendedThreads {
		procCloseHandle.Call(thread)
	}

	return nil
}

// resumeProcess 恢复Windows进程的所有线程
func resumeProcess(pid int) error {
	// 获取进程的所有线程快照
	snapshot, _, err := procCreateToolhelp32Snapshot.Call(TH32CS_SNAPTHREAD, 0)
	if snapshot == 0 {
		return fmt.Errorf("创建线程快照失败: %v", err)
	}
	defer procCloseHandle.Call(snapshot)

	var te32 ThreadEntry32
	te32.Size = uint32(unsafe.Sizeof(te32))

	// 遍历所有线程
	ret, _, _ := procThread32First.Call(snapshot, uintptr(unsafe.Pointer(&te32)))
	if ret == 0 {
		return fmt.Errorf("获取第一个线程失败")
	}

	for {
		// 找到属于目标进程的线程
		if te32.OwnerProcessID == uint32(pid) {
			// 打开线程
			thread, _, err := procOpenThread.Call(
				THREAD_SUSPEND_RESUME,
				0,
				uintptr(te32.ThreadID),
			)
			if thread == 0 {
				return fmt.Errorf("打开线程失败: %v", err)
			}

			// 恢复线程
			ret, _, _ := procResumeThread.Call(thread)
			if ret == 0xFFFFFFFF {
				procCloseHandle.Call(thread)
				return fmt.Errorf("恢复线程失败")
			}

			procCloseHandle.Call(thread)
		}

		// 获取下一个线程
		ret, _, _ := procThread32Next.Call(snapshot, uintptr(unsafe.Pointer(&te32)))
		if ret == 0 {
			break
		}
	}

	return nil
}

// killProcessTree 终止进程树（包括所有子进程）
// 使用 exec.Command 直接调用 taskkill，避免通过 cmd /C shell 解释，防止命令注入
// EH-06修复：错误信息包含PID上下文，便于诊断
func killProcessTree(pid int) error {
	cmd := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(pid))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("终止进程树失败 (PID: %d): %w", pid, err)
	}
	return nil
}

// runCommand 运行系统命令
// 使用 exec.Command 直接调用，避免通过 cmd /C shell 解释
func runCommand(command string) error {
	// 注意：此函数已弃用，新代码应直接使用 exec.Command
	// 保留仅为向后兼容
	return fmt.Errorf("runCommand 已弃用，请使用 exec.Command 直接调用")
}
