package audio

import (
	"encoding/binary"
	"fmt"
	"os"
)

// AudioFormat Go友好的音频格式描述
type AudioFormat struct {
	SampleRate    int    // 采样率（如48000）
	Channels      int    // 声道数（如2）
	BitsPerSample int    // 每样本位数（如16）
	BlockAlign    int    // 块对齐（声道数 * 每样本字节数）
	ByteRate      int    // 平均字节率（采样率 * 块对齐）
	FormatTag     uint16 // 音频格式标签：1=PCM, 3=IEEE_FLOAT（0xFFFE 需解析后归一化）
}

// BytesPerSample 获取每样本字节数
func (f *AudioFormat) BytesPerSample() int {
	return f.BitsPerSample / 8
}

// BytesPerFrame 获取每帧字节数（所有声道加起来）
func (f *AudioFormat) BytesPerFrame() int {
	return f.Channels * f.BytesPerSample()
}

// String 返回格式的可读描述
func (f *AudioFormat) String() string {
	return fmt.Sprintf("%dHz, %dch, %dbit", f.SampleRate, f.Channels, f.BitsPerSample)
}

// WAVWriter WAV文件写入器
// WAV文件格式：
// - RIFF头（12字节）
// - fmt子块（24字节）
// - data子块头（8字节）+ 音频数据
type WAVWriter struct {
	file     *os.File
	format   *AudioFormat
	dataSize uint32 // 已写入的音频数据大小
	isOpen   bool
}

// NewWAVWriter 创建WAV文件写入器
// path: 输出文件路径
// format: 音频格式
func NewWAVWriter(path string, format *AudioFormat) (*WAVWriter, error) {
	if format == nil {
		return nil, fmt.Errorf("音频格式不能为空")
	}

	file, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("创建WAV文件失败: %w", err)
	}

	w := &WAVWriter{
		file:   file,
		format: format,
		isOpen: true,
	}

	// 写入WAV头（占位，关闭时更新大小）
	if err := w.writeHeader(); err != nil {
		file.Close()
		return nil, fmt.Errorf("写入WAV头失败: %w", err)
	}

	return w, nil
}

// Write 写入音频数据
func (w *WAVWriter) Write(data []byte) error {
	if !w.isOpen {
		return fmt.Errorf("WAV文件已关闭")
	}

	n, err := w.file.Write(data)
	if err != nil {
		return fmt.Errorf("写入音频数据失败: %w", err)
	}

	w.dataSize += uint32(n)
	return nil
}

// Close 关闭文件并更新WAV头中的大小信息
func (w *WAVWriter) Close() error {
	if !w.isOpen {
		return nil
	}

	// 更新WAV头中的大小信息
	if err := w.updateHeader(); err != nil {
		w.file.Close()
		w.isOpen = false
		return fmt.Errorf("更新WAV头失败: %w", err)
	}

	w.isOpen = false
	return w.file.Close()
}

// GetDataSize 获取已写入的音频数据大小
func (w *WAVWriter) GetDataSize() uint32 {
	return w.dataSize
}

// writeHeader 写入WAV文件头（占位）
func (w *WAVWriter) writeHeader() error {
	f := w.format

	// RIFF头
	riff := make([]byte, 4)
	copy(riff, "RIFF")
	if err := binary.Write(w.file, binary.LittleEndian, riff); err != nil {
		return err
	}

	// 文件大小（占位，关闭时更新）
	if err := binary.Write(w.file, binary.LittleEndian, uint32(0)); err != nil {
		return err
	}

	// WAVE标识
	wave := make([]byte, 4)
	copy(wave, "WAVE")
	if err := binary.Write(w.file, binary.LittleEndian, wave); err != nil {
		return err
	}

	// fmt子块
	fmtID := make([]byte, 4)
	copy(fmtID, "fmt ")
	if err := binary.Write(w.file, binary.LittleEndian, fmtID); err != nil {
		return err
	}

	// fmt子块大小（PCM格式固定16字节）
	if err := binary.Write(w.file, binary.LittleEndian, uint32(16)); err != nil {
		return err
	}

	// 音频格式标签（1=PCM, 3=IEEE_FLOAT）
	if err := binary.Write(w.file, binary.LittleEndian, uint16(f.FormatTag)); err != nil {
		return err
	}

	// 声道数
	if err := binary.Write(w.file, binary.LittleEndian, uint16(f.Channels)); err != nil {
		return err
	}

	// 采样率
	if err := binary.Write(w.file, binary.LittleEndian, uint32(f.SampleRate)); err != nil {
		return err
	}

	// 平均字节率
	if err := binary.Write(w.file, binary.LittleEndian, uint32(f.ByteRate)); err != nil {
		return err
	}

	// 块对齐
	if err := binary.Write(w.file, binary.LittleEndian, uint16(f.BlockAlign)); err != nil {
		return err
	}

	// 每样本位数
	if err := binary.Write(w.file, binary.LittleEndian, uint16(f.BitsPerSample)); err != nil {
		return err
	}

	// data子块
	dataID := make([]byte, 4)
	copy(dataID, "data")
	if err := binary.Write(w.file, binary.LittleEndian, dataID); err != nil {
		return err
	}

	// data子块大小（占位，关闭时更新）
	if err := binary.Write(w.file, binary.LittleEndian, uint32(0)); err != nil {
		return err
	}

	return nil
}

// updateHeader 更新WAV头中的文件大小和数据大小
func (w *WAVWriter) updateHeader() error {
	// 计算文件总大小（不含RIFF标识和大小字段本身，共8字节）
	fileSize := uint32(36) + w.dataSize // 36 = WAVE + fmt子块(8+16) + data子块头(8)

	// 更新RIFF文件大小（偏移4字节）
	if _, err := w.file.Seek(4, 0); err != nil {
		return err
	}
	if err := binary.Write(w.file, binary.LittleEndian, fileSize); err != nil {
		return err
	}

	// 更新data子块大小（偏移40字节）
	if _, err := w.file.Seek(40, 0); err != nil {
		return err
	}
	if err := binary.Write(w.file, binary.LittleEndian, w.dataSize); err != nil {
		return err
	}

	return nil
}
