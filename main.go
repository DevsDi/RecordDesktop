package main

import (
	"embed"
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
	if err == windows.ERROR_ALREADY_EXISTS {
		return false // 已有实例在运行
	}
	if handle != 0 {
		runtime.KeepAlive(handle) // 防止被 GC 回收
	}
	return err == nil
}

// activateExistingWindow 激活已有的应用窗口
func activateExistingWindow() {
	hwnd := win.FindWindow(nil, syscall.StringToUTF16Ptr("RecordDesktop"))
	if hwnd != 0 {
		win.ShowWindow(hwnd, win.SW_RESTORE) // 如果最小化则恢复
		win.SetForegroundWindow(hwnd)        // 提到前台
	}
}

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var appIcon []byte

func main() {
	// 单实例检查
	if !checkSingleInstance() {
		activateExistingWindow()
		return
	}

	// 创建应用实例
	app, err := NewApp(appIcon)
	if err != nil {
		// E-01修复：NewApp()失败时，使用Windows MessageBox弹出错误对话框
		user32 := syscall.NewLazyDLL("user32.dll")
		proc := user32.NewProc("MessageBoxW")
		proc.Call(
			0,
			uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(err.Error()))),
			uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("RecordDesktop 启动失败"))),
			0x10, // MB_ICONERROR
		)
		return
	}

	// 创建Wails应用并配置选项
	err = wails.Run(&options.App{
		Title:    "RecordDesktop",
		Width:    constants.DefaultWindowWidth,
		Height:   constants.DefaultWindowHeight,
		MinWidth: constants.MinWindowWidth,
		MinHeight: constants.MinWindowHeight,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
