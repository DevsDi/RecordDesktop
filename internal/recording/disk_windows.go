//go:build windows
// +build windows

package recording

import (
	"fmt"
	"syscall"
	"unsafe"
)

// GetDiskFreeSpace 获取磁盘可用空间（字节）
// path: 目标路径（如目录或文件所在目录）
// 返回: 可用空间字节数，错误信息
func GetDiskFreeSpace(path string) (uint64, error) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getDiskFreeSpaceExW := kernel32.NewProc("GetDiskFreeSpaceExW")

	// 将路径转换为 UTF-16 指针
	pathPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, fmt.Errorf("路径转换失败: %w", err)
	}

	var freeBytesAvailable int64
	var totalBytes int64
	var totalFreeBytes int64

	// 调用 Windows API 获取磁盘空间信息
	ret, _, err := getDiskFreeSpaceExW.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		uintptr(unsafe.Pointer(&freeBytesAvailable)),
		uintptr(unsafe.Pointer(&totalBytes)),
		uintptr(unsafe.Pointer(&totalFreeBytes)),
	)

	if ret == 0 {
		return 0, fmt.Errorf("获取磁盘空间失败: %w", err)
	}

	return uint64(freeBytesAvailable), nil
}

// getDiskFreeSpace 内部使用的磁盘空间获取函数（保留向后兼容）
func getDiskFreeSpace(path string) (uint64, error) {
	return GetDiskFreeSpace(path)
}
