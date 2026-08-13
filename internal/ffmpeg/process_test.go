package ffmpeg

import (
	"testing"
)

// TestProcessCreate 测试创建FFmpeg进程管理器
func TestProcessCreate(t *testing.T) {
	// 创建新的进程管理器
	p := NewFFmpegProcess()

	// 验证初始状态为空闲
	if p.GetState() != StateIdle {
		t.Errorf("初始状态应为idle，实际为: %s", p.GetState())
	}

	// 验证初始PID为0
	if p.GetPID() != 0 {
		t.Errorf("初始PID应为0，实际为: %d", p.GetPID())
	}
}

// TestProcessState 测试进程状态枚举和字符串转换
func TestProcessState(t *testing.T) {
	// 测试所有状态的字符串表示
	tests := []struct {
		state    ProcessState
		expected string
	}{
		{StateIdle, "idle"},
		{StateRecording, "recording"},
		{StatePaused, "paused"},
		{StateStopping, "stopping"},
		{StateStopped, "stopped"},
		{StateError, "error"},
	}

	for _, tt := range tests {
		result := tt.state.String()
		if result != tt.expected {
			t.Errorf("ProcessState(%d).String() = %q, 期望 %q", tt.state, result, tt.expected)
		}
	}

	// 测试未知状态
	unknownState := ProcessState(999)
	result := unknownState.String()
	if result != "unknown" {
		t.Errorf("未知状态应返回 \"unknown\"，实际为: %s", result)
	}
}

// TestProcessGetState 测试获取进程状态（含回调）
func TestProcessGetState(t *testing.T) {
	p := NewFFmpegProcess()

	// 测试初始状态
	if p.GetState() != StateIdle {
		t.Errorf("初始状态应为idle，实际为: %s", p.GetState())
	}

	// 测试设置状态变更回调（不触发，仅验证不panic）
	callbackCalled := false
	p.SetStateChangeCallback(func(state ProcessState) {
		callbackCalled = true
	})

	// 回调不应在设置时被调用
	if callbackCalled {
		t.Error("设置回调时不应触发回调")
	}

	// 测试设置stderr回调（不触发，仅验证不panic）
	p.SetStderrCallback(func(text string) {
		// 空回调，仅验证设置成功
	})

	// 验证状态未变
	if p.GetState() != StateIdle {
		t.Errorf("设置回调后状态应仍为idle，实际为: %s", p.GetState())
	}
}

// TestProcessResetFromIdle 测试从空闲状态重置进程
func TestProcessResetFromIdle(t *testing.T) {
	p := NewFFmpegProcess()

	// 从idle状态应可以重置
	err := p.Reset()
	if err != nil {
		t.Fatalf("从idle状态重置不应失败: %v", err)
	}

	// 重置后状态应为idle
	if p.GetState() != StateIdle {
		t.Errorf("重置后状态应为idle，实际为: %s", p.GetState())
	}

	// 重置后PID应为0
	if p.GetPID() != 0 {
		t.Errorf("重置后PID应为0，实际为: %d", p.GetPID())
	}
}

// TestProcessResetFromStopped 测试从停止状态重置进程
func TestProcessResetFromStopped(t *testing.T) {
	p := NewFFmpegProcess()

	// 模拟Stopped状态
	p.setState(StateStopped)

	// 从stopped状态应可以重置
	err := p.Reset()
	if err != nil {
		t.Fatalf("从stopped状态重置不应失败: %v", err)
	}

	// 重置后状态应为idle
	if p.GetState() != StateIdle {
		t.Errorf("重置后状态应为idle，实际为: %s", p.GetState())
	}
}

// TestProcessResetFromError 测试从错误状态重置进程
func TestProcessResetFromError(t *testing.T) {
	p := NewFFmpegProcess()

	// 模拟Error状态
	p.setState(StateError)

	// 从error状态应可以重置
	err := p.Reset()
	if err != nil {
		t.Fatalf("从error状态重置不应失败: %v", err)
	}

	// 重置后状态应为idle
	if p.GetState() != StateIdle {
		t.Errorf("重置后状态应为idle，实际为: %s", p.GetState())
	}
}

// TestProcessResetFromRecording 测试从录制中状态重置进程（应失败）
func TestProcessResetFromRecording(t *testing.T) {
	p := NewFFmpegProcess()

	// 模拟Recording状态
	p.setState(StateRecording)

	// 从recording状态不应能重置
	err := p.Reset()
	if err == nil {
		t.Error("从recording状态重置应返回错误")
	}
}

// TestProcessGetDuration 测试获取录制时长
func TestProcessGetDuration(t *testing.T) {
	p := NewFFmpegProcess()

	// 空闲状态时长应为0
	dur := p.GetDuration()
	if dur != 0 {
		t.Errorf("空闲状态时长应为0，实际为: %v", dur)
	}
}

// TestProcessStopFromIdle 测试从空闲状态停止（应失败）
func TestProcessStopFromIdle(t *testing.T) {
	p := NewFFmpegProcess()

	// 从idle状态停止应返回错误
	err := p.Stop()
	if err == nil {
		t.Error("从idle状态停止应返回错误")
	}
}

// TestProcessPauseFromIdle 测试从空闲状态暂停（应失败）
func TestProcessPauseFromIdle(t *testing.T) {
	p := NewFFmpegProcess()

	// 从idle状态暂停应返回错误
	err := p.Pause()
	if err == nil {
		t.Error("从idle状态暂停应返回错误")
	}
}

// TestProcessResumeFromIdle 测试从空闲状态恢复（应失败）
func TestProcessResumeFromIdle(t *testing.T) {
	p := NewFFmpegProcess()

	// 从idle状态恢复应返回错误
	err := p.Resume()
	if err == nil {
		t.Error("从idle状态恢复应返回错误")
	}
}

// TestProcessForceKillNoProcess 测试强制终止不存在的进程
func TestProcessForceKillNoProcess(t *testing.T) {
	p := NewFFmpegProcess()

	// 没有进程时强制终止应返回错误
	err := p.ForceKill()
	if err == nil {
		t.Error("无进程时强制终止应返回错误")
	}
}
