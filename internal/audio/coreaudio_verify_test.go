package audio

import (
	"testing"
	"time"
)

// TestCoreAudioInitVerify 运行时验证 Core Audio 初始化修复
// 验证 Initialize 步骤1-6全部成功，GetService 不再返回 0x88890003
func TestCoreAudioInitVerify(t *testing.T) {
	c, err := NewCoreAudioCapture()
	if err != nil {
		t.Fatalf("NewCoreAudioCapture 失败: %v", err)
	}
	defer c.Close()

	if err := c.Initialize(); err != nil {
		t.Fatalf("Initialize 失败（GetService 可能仍返回 0x88890003）: %v", err)
	}

	f := c.GetFormat()
	if f == nil {
		t.Fatal("GetFormat 返回空")
	}
	t.Logf("初始化成功: %s, 缓冲区: %d帧", f, c.bufferSize)

	// 尝试启动捕获并读取一小段数据
	if err := c.StartCapture(); err != nil {
		t.Fatalf("StartCapture 失败: %v", err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		c.CaptureLoop(func(data []byte) {})
	}()

	// 读取约500ms的数据
	buf := make([]byte, f.ByteRate/10)
	var total int
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		n, err := c.ReadAudio(buf)
		if err != nil {
			t.Fatalf("ReadAudio 失败: %v", err)
		}
		total += n
		if total > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	c.StopCapture()
	<-done

	if total == 0 {
		t.Log("警告: 500ms内未读取到音频数据（可能系统无音频播放）")
	} else {
		t.Logf("成功读取到音频数据: %d 字节", total)
	}
}
