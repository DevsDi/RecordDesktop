package audio

import (
	"fmt"
	"log"
	"sync"
	"syscall"
	"time"
	"unsafe"

	ole "github.com/go-ole/go-ole"
)

// ============================================================
// Windows Core Audio API 常量
// ============================================================

const (
	// EDataFlow 音频数据流方向
	eRender  = 0 // 音频渲染（输出设备，如扬声器）
	eCapture = 1 // 音频捕获（输入设备，如麦克风）

	// ERole 设备角色
	eConsole        = 0 // 控制台（游戏、系统声音）
	eMultimedia     = 1 // 多媒体（音乐、电影）
	eCommunications = 2 // 通信（语音聊天）

	// AUDCLNT_SHAREMODE 音频客户端共享模式
	audclntShareModeShared = 0 // 共享模式（与其他应用共享设备）

	// AUDCLNT_STREAMFLAGS 音频流标志
	audclntStreamFlagsLoopback = 0x00020000 // Loopback模式（捕获渲染设备的输出）

	// 时间单位：100纳秒
	reftimesPerSec  = 10000000 // 1秒 = 10,000,000 * 100ns
	reftimesPerMsec = 10000    // 1毫秒 = 10,000 * 100ns

	// CLSCTX COM服务器上下文
	clsctxAll = 0x17 // 所有上下文
)

// ============================================================
// COM 接口 GUID
// ============================================================

var (
	// CLSID_MMDeviceEnumerator 多媒体设备枚举器类ID
	clsidMMDeviceEnumerator = ole.NewGUID("{BCDE0395-E52F-467C-8E3D-C4579291692E}")

	// IID_IMMDeviceEnumerator 多媒体设备枚举器接口ID
	iidIMMDeviceEnumerator = ole.NewGUID("{A95664D2-9614-4F35-A746-DE8DB63617E6}")

	// IID_IAudioClient 音频客户端接口ID
	iidIAudioClient = ole.NewGUID("{1CB9AD4C-DBFA-4c32-B178-C2F568A703B2}")

	// IID_IAudioCaptureClient 音频捕获客户端接口ID
	iidIAudioCaptureClient = ole.NewGUID("{C8ADBD64-E71E-48a0-A4DE-185C395CD317}")
)

// ============================================================
// DLL 过程定义
// ============================================================

var (
	modole32             = syscall.NewLazyDLL("ole32.dll")
	procCoInitializeEx   = modole32.NewProc("CoInitializeEx")
	procCoCreateInstance = modole32.NewProc("CoCreateInstance")
	procCoTaskMemFree    = modole32.NewProc("CoTaskMemFree")
)

// ============================================================
// COM vtable 结构定义
// Windows COM 接口通过 vtable（虚函数表）调用方法
// vtable 中的函数指针顺序由接口定义决定
// ============================================================

// iUnknownVtbl IUnknown 基础接口 vtable
// 所有 COM 接口都继承自 IUnknown
type iUnknownVtbl struct {
	pQueryInterface uintptr // 查询接口
	pAddRef         uintptr // 增加引用计数
	pRelease        uintptr // 释放对象
}

// iMMDeviceEnumeratorVtbl IMMDeviceEnumerator 接口 vtable
// 用于枚举音频设备和获取默认设备
type iMMDeviceEnumeratorVtbl struct {
	iUnknownVtbl
	pEnumAudioEndpoints             uintptr // 枚举音频端点
	pGetDefaultAudioEndpoint        uintptr // 获取默认音频端点
	pGetDevice                      uintptr // 获取指定设备
	pRegisterEndpointNotification   uintptr // 注册端点通知
	pUnregisterEndpointNotification uintptr // 注销端点通知
}

// iMMDeviceVtbl IMMDevice 接口 vtable
// 代表一个音频设备
type iMMDeviceVtbl struct {
	iUnknownVtbl
	pActivate          uintptr // 激活接口（获取 IAudioClient 等）
	pOpenPropertyStore uintptr // 打开属性存储
	pGetId             uintptr // 获取设备ID
	pGetState          uintptr // 获取设备状态
}

// iAudioClientVtbl IAudioClient 接口 vtable
// 管理音频流的生命周期
type iAudioClientVtbl struct {
	iUnknownVtbl
	pInitialize        uintptr // 初始化音频流
	pGetBufferSize     uintptr // 获取缓冲区大小
	pGetStreamLatency  uintptr // 获取流延迟
	pGetCurrentPadding uintptr // 获取当前填充量
	pIsFormatSupported uintptr // 检查格式是否支持
	pGetMixFormat      uintptr // 获取混音格式
	pGetDevicePeriod   uintptr // 获取设备周期
	pStart             uintptr // 开始音频流
	pStop              uintptr // 停止音频流
	pReset             uintptr // 重置音频流
	pSetEventHandle    uintptr // 设置事件句柄
	pGetService        uintptr // 获取服务（如 IAudioCaptureClient）
}

// iAudioCaptureClientVtbl IAudioCaptureClient 接口 vtable
// 用于读取捕获的音频数据
type iAudioCaptureClientVtbl struct {
	iUnknownVtbl
	pGetBuffer         uintptr // 获取音频缓冲区
	pReleaseBuffer     uintptr // 释放音频缓冲区
	pGetNextPacketSize uintptr // 获取下一个包的大小
}

// ============================================================
// COM 对象包装类型
// 这些类型与 Windows COM 对象的内存布局匹配
// ============================================================

type mmDeviceEnumerator struct {
	lpVtbl *iMMDeviceEnumeratorVtbl
}

type mmDevice struct {
	lpVtbl *iMMDeviceVtbl
}

type audioClient struct {
	lpVtbl *iAudioClientVtbl
}

type audioCaptureClient struct {
	lpVtbl *iAudioCaptureClientVtbl
}

// waveformatex WAVEFORMATEX 结构的 Go 映射
// 与 Windows WAVEFORMATEX 结构内存布局完全匹配
type waveformatex struct {
	FormatTag      uint16 // 音频格式标签（1=PCM, 3=IEEE_FLOAT）
	Channels       uint16 // 声道数
	SamplesPerSec  uint32 // 采样率
	AvgBytesPerSec uint32 // 平均字节率
	BlockAlign     uint16 // 块对齐
	BitsPerSample  uint16 // 每样本位数
	CbSize         uint16 // 扩展信息大小
}

// waveformatextensible WAVEFORMATEXTENSIBLE（40字节）Go 映射
// 与 Windows WAVEFORMATEXTENSIBLE 结构内存布局完全匹配
// 注意：不能用 waveformatex 类型表示前18字节
// （Go 中 uint32 按4字节对齐，waveformatex 会被填充为20字节，
// 导致 Samples/dwChannelMask/SubFormat 偏移全部错误），
// 必须用 [18]byte 保持 C 标准布局（无填充）。
type waveformatextensible struct {
	Format        [18]byte // 前18字节（WAVEFORMATEX，C 标准无填充）
	Samples       uint16   // wValidBitsPerSample（offset 18）
	dwChannelMask uint32   // 声道掩码（offset 20）
	SubFormat     [16]byte // 子格式 GUID（offset 24）
}

// ============================================================
// CoreAudioCapture 核心音频捕获结构
// ============================================================

// CoreAudioCapture Windows Core Audio API 音频捕获
// 使用 WASAPI loopback 模式捕获系统音频输出
// 所有 Windows Vista 及以上版本都支持
type CoreAudioCapture struct {
	mu sync.Mutex

	// COM 对象
	deviceEnumerator *mmDeviceEnumerator // 设备枚举器
	device           *mmDevice           // 默认渲染设备
	audioClient      *audioClient        // 音频客户端
	captureClient    *audioCaptureClient // 捕获客户端

	// 音频格式
	format *AudioFormat // Go友好的音频格式
	wfxPtr uintptr      // WAVEFORMATEX 指针（需要在关闭时释放）

	// 状态
	bufferSize     uint32 // 音频缓冲区大小（帧数）
	isCapturing    bool   // 是否正在捕获
	isInitialized  bool   // 是否已初始化
	comInitialized bool   // COM 是否已初始化

	// 控制
	stopCh chan struct{} // 停止信号通道
}

// NewCoreAudioCapture 创建新的 Core Audio 捕获实例
// 自动初始化 COM 库
func NewCoreAudioCapture() (*CoreAudioCapture, error) {
	c := &CoreAudioCapture{}

	// 初始化 COM（多线程模式）
	// COINIT_MULTITHREADED = 0x0
	hr, _, _ := syscall.Syscall6(
		procCoInitializeEx.Addr(),
		2,            // 参数数量
		0,            // a1: pvReserved
		uintptr(0x0), // a2: COINIT_MULTITHREADED
		0, 0, 0, 0,   // 占位
	)
	if hr != 0 && hr != 0x80010106 { // S_FALSE 表示已初始化，也是成功
		return nil, fmt.Errorf("COM初始化失败: HRESULT 0x%08X", hr)
	}
	c.comInitialized = true

	return c, nil
}

// Initialize 初始化音频捕获
// 获取默认音频渲染设备并准备 loopback 捕获
// 完成所有 COM 初始化步骤：设备枚举 → 设备激活 → 格式获取 → 音频客户端初始化 → 捕获客户端
func (c *CoreAudioCapture) Initialize() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.isInitialized {
		return fmt.Errorf("CoreAudio已初始化，不能重复初始化")
	}

	// 步骤1: 创建设备枚举器
	log.Printf("[CoreAudio] 步骤1: 创建设备枚举器")
	if err := c.createDeviceEnumerator(); err != nil {
		return fmt.Errorf("创建设备枚举器失败: %w", err)
	}

	// 步骤2: 获取默认渲染设备（扬声器/耳机）
	log.Printf("[CoreAudio] 步骤2: 获取默认渲染设备")
	if err := c.getDefaultRenderDevice(); err != nil {
		return fmt.Errorf("获取默认渲染设备失败: %w", err)
	}

	// 步骤3: 激活 IAudioClient 接口
	log.Printf("[CoreAudio] 步骤3: 激活 IAudioClient")
	if err := c.activateAudioClient(); err != nil {
		return fmt.Errorf("激活音频客户端失败: %w", err)
	}

	// 步骤4: 获取混音格式
	log.Printf("[CoreAudio] 步骤4: 获取混音格式")
	if err := c.getMixFormat(); err != nil {
		return fmt.Errorf("获取混音格式失败: %w", err)
	}

	// 步骤5: 初始化 IAudioClient（关键步骤！）
	// 使用 Loopback 标志初始化音频客户端，确保在 GetService 之前完成
	log.Printf("[CoreAudio] 步骤5: 初始化 IAudioClient (flags=0x%x)", audclntStreamFlagsLoopback)
	if err := c.initLoopback(); err != nil {
		return fmt.Errorf("初始化loopback失败: %w", err)
	}

	// 步骤6: 获取 IAudioCaptureClient
	// 必须在 IAudioClient.Initialize 之后调用
	log.Printf("[CoreAudio] 步骤6: 获取 IAudioCaptureClient")
	if err := c.getAudioCaptureClient(); err != nil {
		return fmt.Errorf("获取捕获客户端失败: %w", err)
	}

	c.isInitialized = true
	log.Printf("[CoreAudio] 初始化成功: %s, 缓冲区: %d帧", c.format, c.bufferSize)
	return nil
}

// GetFormat 获取音频格式信息
func (c *CoreAudioCapture) GetFormat() *AudioFormat {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.format == nil {
		return nil
	}
	// 返回副本
	f := *c.format
	return &f
}

// StartCapture 开始捕获系统音频（loopback模式）
// 必须先调用 Initialize（已完成 IAudioClient 初始化和获取捕获客户端）
func (c *CoreAudioCapture) StartCapture() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.isInitialized {
		return fmt.Errorf("CoreAudio未初始化，请先调用Initialize")
	}
	if c.isCapturing {
		return fmt.Errorf("已在捕获中，不能重复启动")
	}

	// 启动音频流
	// IAudioClient 已在 Initialize 中初始化，捕获客户端也已获取
	log.Printf("[CoreAudio] 启动音频流 (缓冲区: %d帧)", c.bufferSize)
	hr, _, _ := syscall.Syscall6(
		c.audioClient.lpVtbl.pStart,
		1,                                      // 参数数量
		uintptr(unsafe.Pointer(c.audioClient)), // a1: This
		0, 0, 0, 0, 0,                          // 占位
	)
	if hr != 0 {
		return fmt.Errorf("启动音频流失败: HRESULT 0x%08X", hr)
	}

	c.isCapturing = true
	c.stopCh = make(chan struct{})
	log.Printf("[CoreAudio] 开始捕获系统音频")
	return nil
}

// StopCapture 停止捕获音频
func (c *CoreAudioCapture) StopCapture() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.isCapturing {
		return
	}

	// 发送停止信号
	close(c.stopCh)

	// 停止音频流
	if c.audioClient != nil {
		hr, _, _ := syscall.Syscall6(
			c.audioClient.lpVtbl.pStop,
			1,                                      // 参数数量
			uintptr(unsafe.Pointer(c.audioClient)), // a1: This
			0, 0, 0, 0, 0,                          // 占位
		)
		if hr != 0 {
			log.Printf("[CoreAudio] 停止音频流失败: HRESULT 0x%08X", hr)
		}

		// 重置音频流
		syscall.Syscall6(
			c.audioClient.lpVtbl.pReset,
			1,                                      // 参数数量
			uintptr(unsafe.Pointer(c.audioClient)), // a1: This
			0, 0, 0, 0, 0,                          // 占位
		)
	}

	// 释放捕获客户端
	if c.captureClient != nil {
		c.releaseCOM(
			unsafe.Pointer(c.captureClient),
			(*iUnknownVtbl)(unsafe.Pointer(c.captureClient.lpVtbl)),
		)
		c.captureClient = nil
	}

	c.isCapturing = false
	log.Printf("[CoreAudio] 停止捕获系统音频")
}

// Close 关闭并释放所有资源
func (c *CoreAudioCapture) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 停止捕获（如果正在捕获）
	if c.isCapturing {
		if c.audioClient != nil {
			syscall.Syscall6(
				c.audioClient.lpVtbl.pStop,
				1,                                      // 参数数量
				uintptr(unsafe.Pointer(c.audioClient)), // a1: This
				0, 0, 0, 0, 0,                          // 占位
			)
		}
		c.isCapturing = false
	}

	// 释放 COM 对象（按创建的逆序释放）
	if c.captureClient != nil {
		c.releaseCOM(
			unsafe.Pointer(c.captureClient),
			(*iUnknownVtbl)(unsafe.Pointer(c.captureClient.lpVtbl)),
		)
		c.captureClient = nil
	}

	if c.audioClient != nil {
		c.releaseCOM(
			unsafe.Pointer(c.audioClient),
			(*iUnknownVtbl)(unsafe.Pointer(c.audioClient.lpVtbl)),
		)
		c.audioClient = nil
	}

	if c.device != nil {
		c.releaseCOM(
			unsafe.Pointer(c.device),
			(*iUnknownVtbl)(unsafe.Pointer(c.device.lpVtbl)),
		)
		c.device = nil
	}

	if c.deviceEnumerator != nil {
		c.releaseCOM(
			unsafe.Pointer(c.deviceEnumerator),
			(*iUnknownVtbl)(unsafe.Pointer(c.deviceEnumerator.lpVtbl)),
		)
		c.deviceEnumerator = nil
	}

	// 释放 WAVEFORMATEX 内存
	if c.wfxPtr != 0 {
		procCoTaskMemFree.Call(c.wfxPtr)
		c.wfxPtr = 0
	}

	c.format = nil
	c.isInitialized = false

	// 反初始化 COM
	if c.comInitialized {
		ole.CoUninitialize()
		c.comInitialized = false
	}

	log.Printf("[CoreAudio] 资源已全部释放")
}

// ============================================================
// 内部方法 - COM 对象创建和初始化
// ============================================================

// createDeviceEnumerator 创建多媒体设备枚举器
func (c *CoreAudioCapture) createDeviceEnumerator() error {
	var enumerator *mmDeviceEnumerator

	hr, _, _ := syscall.Syscall6(
		procCoCreateInstance.Addr(),
		5, // 参数数量
		uintptr(unsafe.Pointer(clsidMMDeviceEnumerator)), // a1: rclsid
		0,                  // a2: pUnkOuter
		uintptr(clsctxAll), // a3: dwClsContext
		uintptr(unsafe.Pointer(iidIMMDeviceEnumerator)), // a4: riid
		uintptr(unsafe.Pointer(&enumerator)),            // a5: ppv
		0,                                               // a6: 占位
	)
	if hr != 0 {
		return fmt.Errorf("CoCreateInstance(IMMDeviceEnumerator) 失败: HRESULT 0x%08X", hr)
	}

	c.deviceEnumerator = enumerator
	return nil
}

// getDefaultRenderDevice 获取默认音频渲染设备
// 渲染设备是系统音频输出设备（如扬声器、耳机）
func (c *CoreAudioCapture) getDefaultRenderDevice() error {
	var device *mmDevice

	hr, _, _ := syscall.Syscall6(
		c.deviceEnumerator.lpVtbl.pGetDefaultAudioEndpoint,
		4, // 参数数量
		uintptr(unsafe.Pointer(c.deviceEnumerator)), // a1: This
		uintptr(eRender),                 // a2: 数据流方向：渲染（输出）
		uintptr(eConsole),                // a3: 角色：控制台
		uintptr(unsafe.Pointer(&device)), // a4: ppDevice
		0, 0,                             // 占位
	)
	if hr != 0 {
		return fmt.Errorf("GetDefaultAudioEndpoint 失败: HRESULT 0x%08X", hr)
	}

	c.device = device
	return nil
}

// activateAudioClient 激活 IAudioClient 接口
// IAudioClient 用于管理音频流的生命周期
func (c *CoreAudioCapture) activateAudioClient() error {
	var client *audioClient

	hr, _, _ := syscall.Syscall6(
		c.device.lpVtbl.pActivate,
		5,                                        // 参数数量
		uintptr(unsafe.Pointer(c.device)),        // a1: This
		uintptr(unsafe.Pointer(iidIAudioClient)), // a2: refiid
		uintptr(clsctxAll),                       // a3: dwClsCtx
		0,                                        // a4: pActivationParams
		uintptr(unsafe.Pointer(&client)),         // a5: ppInterface
		0,                                        // a6: 占位
	)
	if hr != 0 {
		return fmt.Errorf("Activate(IAudioClient) 失败: HRESULT 0x%08X", hr)
	}

	c.audioClient = client
	return nil
}

// getMixFormat 获取设备的混音格式
// 返回 WAVEFORMATEX 结构，描述设备支持的音频格式
func (c *CoreAudioCapture) getMixFormat() error {
	var wfx *waveformatex

	hr, _, _ := syscall.Syscall6(
		c.audioClient.lpVtbl.pGetMixFormat,
		2,                                      // 参数数量
		uintptr(unsafe.Pointer(c.audioClient)), // a1: This
		uintptr(unsafe.Pointer(&wfx)),          // a2: ppDeviceFormat
		0, 0, 0, 0,                             // 占位
	)
	if hr != 0 {
		return fmt.Errorf("GetMixFormat 失败: HRESULT 0x%08X", hr)
	}

	if wfx == nil {
		return fmt.Errorf("GetMixFormat 返回空指针")
	}

	// 保存指针，用于后续释放
	c.wfxPtr = uintptr(unsafe.Pointer(wfx))

	// 解析真实格式标签（归一化 WAVE_FORMAT_EXTENSIBLE）
	var formatTag uint16
	if wfx.FormatTag == 0xFFFE {
		// WAVE_FORMAT_EXTENSIBLE (0xFFFE) 扩展格式
		// WAVEFORMATEXTENSIBLE 结构的前18字节是 WAVEFORMATEX，
		// c.wfxPtr 指向 GetMixFormat 返回的完整结构（40字节），
		// Initialize 会接收到完整内容，因此无需额外的结构转换
		log.Printf("[CoreAudio] 检测到 WAVEFORMATEXTENSIBLE 格式（扩展格式，CbSize=%d）", wfx.CbSize)

		ext := (*waveformatextensible)(unsafe.Pointer(c.wfxPtr))

		// KSDATAFORMAT_SUBTYPE_IEEE_FLOAT = {00000003-0000-0010-8000-00AA00389B71}
		ieeeFloatGUID := [16]byte{0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}

		// KSDATAFORMAT_SUBTYPE_PCM = {00000001-0000-0010-8000-00AA00389B71}
		pcmGUID := [16]byte{0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xAA, 0x00, 0x38, 0x9B, 0x71}

		switch ext.SubFormat {
		case ieeeFloatGUID:
			formatTag = 3 // IEEE_FLOAT
			log.Printf("[CoreAudio] 子格式: IEEE_FLOAT (32bit浮点)")
		case pcmGUID:
			formatTag = 1 // PCM
			log.Printf("[CoreAudio] 子格式: PCM")
		default:
			formatTag = 3 // 默认按float处理
			log.Printf("[CoreAudio] 子格式: 未知 %v，默认按float", ext.SubFormat)
		}
	} else {
		formatTag = wfx.FormatTag // 1=PCM, 3=IEEE_FLOAT

		// 验证格式（必须是PCM或IEEE Float）
		if formatTag != 1 && formatTag != 3 { // 1=PCM, 3=IEEE_FLOAT
			log.Printf("[CoreAudio] 警告: 非标准格式标签 %d，尝试继续使用", formatTag)
		}
	}

	c.format = &AudioFormat{
		SampleRate:    int(wfx.SamplesPerSec),
		Channels:      int(wfx.Channels),
		BitsPerSample: int(wfx.BitsPerSample),
		BlockAlign:    int(wfx.BlockAlign),
		ByteRate:      int(wfx.AvgBytesPerSec),
		FormatTag:     formatTag, // 真实格式标签（1=PCM, 3=IEEE_FLOAT）
	}

	log.Printf("[CoreAudio] 混音格式: 标签=%d, %dHz, %d声道, %dbit",
		formatTag, wfx.SamplesPerSec, wfx.Channels, wfx.BitsPerSample)

	return nil
}

// ============================================================
// 内部方法 - Loopback 捕获
// ============================================================

// initLoopback 初始化 WASAPI loopback 捕获
// Loopback 模式允许捕获音频渲染设备的输出（即系统正在播放的声音）
func (c *CoreAudioCapture) initLoopback() error {
	// 缓冲区时长设为1秒（10,000,000 * 100ns）
	bufferDuration := int64(reftimesPerSec)

	log.Printf("[CoreAudio] initLoopback: 调用 IAudioClient.Initialize (ShareMode=%d, Flags=0x%X, Duration=%d, Format=0x%X)",
		audclntShareModeShared, audclntStreamFlagsLoopback, bufferDuration, c.wfxPtr)

	// 初始化音频客户端
	// - 共享模式：与其他应用共享音频设备
	// - Loopback标志：捕获渲染设备的输出
	hr, _, _ := syscall.Syscall9(
		c.audioClient.lpVtbl.pInitialize,
		7,                                      // 参数数量
		uintptr(unsafe.Pointer(c.audioClient)), // a1: This
		uintptr(audclntShareModeShared),        // a2: 共享模式
		uintptr(audclntStreamFlagsLoopback),    // a3: Loopback标志
		uintptr(bufferDuration),                // a4: 缓冲区时长
		0,                                      // a5: 周期（共享模式下必须为0）
		c.wfxPtr,                               // a6: WAVEFORMATEX 指针
		0,                                      // a7: 会话GUID
		0, 0,                                   // a8-a9: 占位
	)
	if hr != 0 {
		return fmt.Errorf("IAudioClient.Initialize 失败: HRESULT 0x%08X", hr)
	}
	log.Printf("[CoreAudio] initLoopback: IAudioClient.Initialize 成功")

	// 获取缓冲区大小（帧数）
	var bufferSize uint32
	hr, _, _ = syscall.Syscall6(
		c.audioClient.lpVtbl.pGetBufferSize,
		2,                                      // 参数数量
		uintptr(unsafe.Pointer(c.audioClient)), // a1: This
		uintptr(unsafe.Pointer(&bufferSize)),   // a2: pNumBufferFrames
		0, 0, 0, 0,                             // 占位
	)
	if hr != 0 {
		return fmt.Errorf("IAudioClient.GetBufferSize 失败: HRESULT 0x%08X", hr)
	}

	c.bufferSize = bufferSize
	log.Printf("[CoreAudio] initLoopback: 缓冲区大小 = %d帧", bufferSize)
	return nil
}

// getAudioCaptureClient 获取 IAudioCaptureClient 接口
// IAudioCaptureClient 用于读取捕获的音频数据
// 必须在 IAudioClient.Initialize 成功之后调用
func (c *CoreAudioCapture) getAudioCaptureClient() error {
	var client *audioCaptureClient

	log.Printf("[CoreAudio] getAudioCaptureClient: 调用 GetService(IID_IAudioCaptureClient)")
	hr, _, _ := syscall.Syscall6(
		c.audioClient.lpVtbl.pGetService,
		3,                                      // 参数数量
		uintptr(unsafe.Pointer(c.audioClient)), // a1: This
		uintptr(unsafe.Pointer(iidIAudioCaptureClient)), // a2: riid
		uintptr(unsafe.Pointer(&client)),                // a3: ppv
		0, 0, 0,                                         // 占位
	)
	if hr != 0 {
		return fmt.Errorf("GetService(IAudioCaptureClient) 失败: HRESULT 0x%08X", hr)
	}

	c.captureClient = client
	log.Printf("[CoreAudio] getAudioCaptureClient: 成功获取捕获客户端")
	return nil
}

// ============================================================
// 内部方法 - 辅助
// ============================================================

// releaseCOM 释放 COM 对象
func (c *CoreAudioCapture) releaseCOM(ptr unsafe.Pointer, vtbl *iUnknownVtbl) {
	if ptr != nil && vtbl != nil {
		syscall.Syscall6(vtbl.pRelease, 1, uintptr(ptr), 0, 0, 0, 0, 0)
	}
}

// ============================================================
// 公开方法 - 音频数据读取
// ============================================================

// ReadAudio 读取一帧音频数据
// buffer: 读取缓冲区
// 返回: 实际读取的字节数, 错误
// 注意: 当没有可用数据时返回 (0, nil)
func (c *CoreAudioCapture) ReadAudio(buffer []byte) (int, error) {
	c.mu.Lock()
	if !c.isCapturing {
		c.mu.Unlock()
		return 0, fmt.Errorf("未在捕获状态")
	}
	captureClient := c.captureClient
	format := c.format
	c.mu.Unlock()

	if captureClient == nil || format == nil {
		return 0, fmt.Errorf("捕获客户端或格式为空")
	}

	// 获取下一个包的大小（帧数）
	var packetSize uint32
	hr, _, _ := syscall.Syscall6(
		captureClient.lpVtbl.pGetNextPacketSize,
		2,                                      // 参数数量
		uintptr(unsafe.Pointer(captureClient)), // a1: This
		uintptr(unsafe.Pointer(&packetSize)),   // a2: pPacketSize
		0, 0, 0, 0,                             // 占位
	)
	if hr != 0 {
		return 0, fmt.Errorf("GetNextPacketSize 失败: HRESULT 0x%08X", hr)
	}

	// 没有可用数据
	if packetSize == 0 {
		return 0, nil
	}

	// 获取音频缓冲区
	var dataPtr *byte
	var numFrames uint32
	var flags uint32

	hr, _, _ = syscall.Syscall6(
		captureClient.lpVtbl.pGetBuffer,
		6,                                      // 参数数量
		uintptr(unsafe.Pointer(captureClient)), // a1: This
		uintptr(unsafe.Pointer(&dataPtr)),      // a2: ppData
		uintptr(unsafe.Pointer(&numFrames)),    // a3: pNumFramesToRead
		uintptr(unsafe.Pointer(&flags)),        // a4: pdwFlags
		0,                                      // a5: devicePosition (不需要)
		0,                                      // a6: qpcPosition (不需要)
	)
	if hr != 0 {
		return 0, fmt.Errorf("GetBuffer 失败: HRESULT 0x%08X", hr)
	}

	// 计算数据大小（字节数）
	dataSize := int(numFrames) * format.BlockAlign

	// 复制数据到用户缓冲区
	bytesRead := dataSize
	if bytesRead > len(buffer) {
		bytesRead = len(buffer)
	}
	if dataPtr != nil && bytesRead > 0 {
		src := unsafe.Slice(dataPtr, bytesRead)
		copy(buffer[:bytesRead], src)
	}

	// 释放缓冲区
	syscall.Syscall6(
		captureClient.lpVtbl.pReleaseBuffer,
		2,                                      // 参数数量
		uintptr(unsafe.Pointer(captureClient)), // a1: This
		uintptr(numFrames),                     // a2: NumFramesWritten
		0, 0, 0, 0,                             // 占位
	)

	return bytesRead, nil
}

// CaptureLoop 持续捕获音频数据的循环
// callback: 每次读取到数据时的回调函数
// 该方法会阻塞直到调用 StopCapture
func (c *CoreAudioCapture) CaptureLoop(callback func([]byte)) error {
	c.mu.Lock()
	if !c.isCapturing {
		c.mu.Unlock()
		return fmt.Errorf("未在捕获状态，请先调用StartCapture")
	}
	stopCh := c.stopCh
	format := c.format
	c.mu.Unlock()

	// 分配读取缓冲区（约100ms的数据）
	readBufSize := format.ByteRate / 10 // 100ms
	if readBufSize < 4096 {
		readBufSize = 4096
	}
	buffer := make([]byte, readBufSize)

	log.Printf("[CoreAudio] 开始捕获循环")

	for {
		select {
		case <-stopCh:
			log.Printf("[CoreAudio] 捕获循环结束")
			return nil
		default:
			// 读取音频数据
			n, err := c.ReadAudio(buffer)
			if err != nil {
				log.Printf("[CoreAudio] 读取数据失败: %v", err)
				time.Sleep(10 * time.Millisecond)
				continue
			}

			if n > 0 && callback != nil {
				// 创建数据副本（避免缓冲区被覆盖）
				data := make([]byte, n)
				copy(data, buffer[:n])
				callback(data)
			}

			// 短暂休眠避免忙等待
			// WASAPI 典型缓冲区为10ms，我们等待5ms检查一次
			time.Sleep(5 * time.Millisecond)
		}
	}
}
