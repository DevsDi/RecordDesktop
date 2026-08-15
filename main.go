package main

import (
	"embed"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"RecordDesktop/internal/constants"

	"github.com/lxn/win"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"golang.org/x/sys/windows"
)

// checkSingleInstance 检查是否已有实例运行
// 返回 true 表示可以继续运行，false 表示已有实例在运行
func checkSingleInstance() bool {
	mutexName, _ := windows.UTF16PtrFromString("Global\\RecordDesktop_Mutex")
	handle, err := windows.CreateMutex(nil, false, mutexName)

	// err == nil 表示成功创建互斥体，可以运行
	if err == nil {
		if handle != 0 {
			runtime.KeepAlive(handle) // 防止被 GC 回收
		}
		return true
	}

	// ERROR_ALREADY_EXISTS 表示已有实例在运行
	if err == windows.ERROR_ALREADY_EXISTS {
		return false
	}

	// 其他错误（如权限错误）记录日志，但不阻止启动
	println("警告: CreateMutex 返回非致命错误:", err.Error())
	if handle != 0 {
		runtime.KeepAlive(handle)
	}
	return true // 允许运行，不阻止启动
}

// activateExistingWindow 激活已有的应用窗口
func activateExistingWindow() {
	hwnd := win.FindWindow(nil, syscall.StringToUTF16Ptr("RecordDesktop"))
	if hwnd != 0 {
		win.ShowWindow(hwnd, win.SW_RESTORE) // 如果最小化则恢复
		win.SetForegroundWindow(hwnd)        // 提到前台
	}
}

// showErrorMessageBox 显示错误消息对话框
// title: 对话框标题
// message: 错误消息内容
func showErrorMessageBox(title, message string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	proc.Call(
		0,
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(message))),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(title))),
		0x10, // MB_ICONERROR
	)
}

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 初始化日志文件（同时输出到文件和控制台）
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	logDir := filepath.Join(exeDir, "logs")
	os.MkdirAll(logDir, 0755)
	logFile, err := os.OpenFile(
		filepath.Join(logDir, "recorddesktop.log"),
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		0644,
	)
	if err == nil {
		log.SetOutput(io.MultiWriter(os.Stdout, logFile))
		defer logFile.Close()
	}
	log.Println("[应用] 日志文件已初始化:", filepath.Join(logDir, "recorddesktop.log"))

	// 单实例检查
	if !checkSingleInstance() {
		activateExistingWindow()
		return
	}

	// 创建应用实例
	app, err := NewApp()
	if err != nil {
		// E-01修复：NewApp()失败时，使用Windows MessageBox弹出错误对话框
		showErrorMessageBox("RecordDesktop 启动失败", err.Error())
		return
	}

	// 创建Wails应用并配置选项
	// 通过设置 MaxWidth/MaxHeight 等于 Width/Height 来固定窗口大小，禁止用户拖拽调整
	err = wails.Run(&options.App{
		Title:     "RecordDesktop",
		Width:     constants.DefaultWindowWidth,
		Height:    constants.DefaultWindowHeight,
		MinWidth:  constants.DefaultWindowWidth,  // 最小宽度等于默认宽度
		MinHeight: constants.DefaultWindowHeight, // 最小高度等于默认高度
		MaxWidth:  constants.DefaultWindowWidth,  // 最大宽度等于默认宽度，固定窗口宽度
		MaxHeight: constants.DefaultWindowHeight, // 最大高度等于默认高度，固定窗口高度
		AlwaysOnTop: true,                         // 窗口始终置顶显示
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 255},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		showErrorMessageBox("RecordDesktop 运行错误", err.Error())
	}
}
