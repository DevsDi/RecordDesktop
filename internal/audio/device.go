package audio

import (
	"fmt"
	"log"
	"syscall"
	"unsafe"

	ole "github.com/go-ole/go-ole"
)

// ============================================================
// Core Audio 设备枚举
// 使用 IMMDeviceEnumerator 枚举系统中的音频设备
// ============================================================

// EDataFlow 音频数据流方向
const (
	DataFlowRender  = 0 // 渲染（输出，如扬声器）
	DataFlowCapture = 1 // 捕获（输入，如麦克风）
)

// ERole 设备角色
const (
	RoleConsole        = 0 // 控制台
	RoleMultimedia     = 1 // 多媒体
	RoleCommunications = 2 // 通信
)

// DEVICE_STATE 设备状态
const (
	DeviceStateActive   = 0x00000001 // 活动
	DeviceStateDisabled = 0x00000002 // 禁用
	DeviceStateNotPresent = 0x00000004 // 不存在
	DeviceStateUnplugged  = 0x00000008 // 未插入
)

// PropertyStore 相关常量
const (
	STGM_READ = 0x00000000
)

// PKEY_Device_FriendlyName 设备友好名称属性键
// {a45c254e-df1c-4efd-8020-67d146a850e0}, 14
var (
	pkeyDeviceFriendlyName = &propkey{
		fmtid: ole.NewGUID("{A45C254E-DF1C-4EFD-8020-67D146A850E0}"),
		pid:   14,
	}
)

// propkey PROPERTYKEY 结构
type propkey struct {
	fmtid *ole.GUID
	pid   uint32
}

// PROPVARIANT 结构（简化版，只处理字符串类型）
type propvariant struct {
	vt         uint16 // 类型
	wReserved1 uint16
	wReserved2 uint16
	wReserved3 uint32
	// union 值（对于 VT_LPWSTR，存储字符串指针）
	// 使用 unsafe.Pointer 以避免 uintptr 到 Pointer 的转换警告
	val unsafe.Pointer
}

// iPropertyStoreVtbl IPropertyStore 接口 vtable
type iPropertyStoreVtbl struct {
	iUnknownVtbl
	pGetCount uintptr
	pGetAt    uintptr
	pGetValue uintptr
	pSetValue uintptr
	pCommit   uintptr
}

// propertyStore COM 对象包装
type propertyStore struct {
	lpVtbl *iPropertyStoreVtbl
}

// iMMEndpointVtbl IMMEndpoint 接口 vtable（用于获取设备方向）
type iMMEndpointVtbl struct {
	iUnknownVtbl
	pGetDataFlow uintptr
}

// mmEndpoint COM 对象包装
type mmEndpoint struct {
	lpVtbl *iMMEndpointVtbl
}

// CoreAudioDevice Core Audio 设备信息
type CoreAudioDevice struct {
	ID        string // 设备ID
	Name      string // 设备友好名称
	DataFlow  int    // 数据流方向（0=渲染, 1=捕获）
	State     uint32 // 设备状态
	IsDefault bool   // 是否为默认设备
}

// IID_IMMEndpoint 接口ID
var iidIMMEndpoint = ole.NewGUID("{1BE09788-6894-4089-8586-9A2A6C265AC5}")

// IID_IPropertyStore 接口ID
var iidIPropertyStore = ole.NewGUID("{886d8eeb-8cf2-4446-8d02-cdba1dbdcf99}")

// EnumerateCoreAudioDevices 枚举所有 Core Audio 设备
// dataFlow: DataFlowRender=渲染设备, DataFlowCapture=捕获设备
// deviceState: 设备状态掩码（DeviceStateActive | DeviceStateDisabled 等）
func EnumerateCoreAudioDevices(dataFlow int, deviceState uint32) ([]CoreAudioDevice, error) {
	// 初始化 COM
	hr, _, _ := syscall.SyscallN(
		procCoInitializeEx.Addr(),
		0,
		uintptr(0x0), // COINIT_MULTITHREADED
	)
	if hr != 0 && hr != 0x80010106 {
		return nil, fmt.Errorf("COM初始化失败: HRESULT 0x%08X", hr)
	}
	defer ole.CoUninitialize()

	// 创建设备枚举器
	var enumerator *mmDeviceEnumerator
	hr, _, _ = syscall.SyscallN(
		procCoCreateInstance.Addr(),
		uintptr(unsafe.Pointer(clsidMMDeviceEnumerator)),
		0,
		uintptr(clsctxAll),
		uintptr(unsafe.Pointer(iidIMMDeviceEnumerator)),
		uintptr(unsafe.Pointer(&enumerator)),
	)
	if hr != 0 {
		return nil, fmt.Errorf("创建设备枚举器失败: HRESULT 0x%08X", hr)
	}
	defer syscall.SyscallN(
		(*iUnknownVtbl)(unsafe.Pointer(enumerator.lpVtbl)).pRelease,
		uintptr(unsafe.Pointer(enumerator)),
	)

	// 枚举音频端点
	var collection *mmDeviceCollection
	hr, _, _ = syscall.SyscallN(
		enumerator.lpVtbl.pEnumAudioEndpoints,
		uintptr(unsafe.Pointer(enumerator)),
		uintptr(dataFlow),
		uintptr(deviceState),
		uintptr(unsafe.Pointer(&collection)),
	)
	if hr != 0 {
		return nil, fmt.Errorf("EnumAudioEndpoints 失败: HRESULT 0x%08X", hr)
	}
	defer syscall.SyscallN(
		(*iUnknownVtbl)(unsafe.Pointer(collection.lpVtbl)).pRelease,
		uintptr(unsafe.Pointer(collection)),
	)

	// 获取设备数量
	var count uint32
	hr, _, _ = syscall.SyscallN(
		collection.lpVtbl.pGetCount,
		uintptr(unsafe.Pointer(collection)),
		uintptr(unsafe.Pointer(&count)),
	)
	if hr != 0 {
		return nil, fmt.Errorf("GetCount 失败: HRESULT 0x%08X", hr)
	}

	// 获取默认设备ID
	defaultDeviceID := getDefaultDeviceID(enumerator, dataFlow)

	// 遍历设备
	var devices []CoreAudioDevice
	for i := uint32(0); i < count; i++ {
		var device *mmDevice
		hr, _, _ = syscall.SyscallN(
			collection.lpVtbl.pItem,
			uintptr(unsafe.Pointer(collection)),
			uintptr(i),
			uintptr(unsafe.Pointer(&device)),
		)
		if hr != 0 {
			log.Printf("[CoreAudio] 获取设备 %d 失败: HRESULT 0x%08X", i, hr)
			continue
		}

		// 获取设备ID
		deviceID := getDeviceID(device)

		// 获取设备友好名称
		deviceName := getDeviceFriendlyName(device)

		// 获取设备状态
		var state uint32
		syscall.SyscallN(
			device.lpVtbl.pGetState,
			uintptr(unsafe.Pointer(device)),
			uintptr(unsafe.Pointer(&state)),
		)

		isDefault := deviceID == defaultDeviceID

		devices = append(devices, CoreAudioDevice{
			ID:        deviceID,
			Name:      deviceName,
			DataFlow:  dataFlow,
			State:     state,
			IsDefault: isDefault,
		})

		// 释放设备
		syscall.SyscallN(
			(*iUnknownVtbl)(unsafe.Pointer(device.lpVtbl)).pRelease,
			uintptr(unsafe.Pointer(device)),
		)
	}

	return devices, nil
}

// mmDeviceCollection IMMDeviceCollection 接口
type mmDeviceCollection struct {
	lpVtbl *iMMDeviceCollectionVtbl
}

type iMMDeviceCollectionVtbl struct {
	iUnknownVtbl
	pGetCount uintptr
	pItem     uintptr
}

// getDefaultDeviceID 获取默认设备的ID
func getDefaultDeviceID(enumerator *mmDeviceEnumerator, dataFlow int) string {
	var device *mmDevice
	hr, _, _ := syscall.SyscallN(
		enumerator.lpVtbl.pGetDefaultAudioEndpoint,
		uintptr(unsafe.Pointer(enumerator)),
		uintptr(dataFlow),
		uintptr(RoleConsole),
		uintptr(unsafe.Pointer(&device)),
	)
	if hr != 0 {
		return ""
	}
	defer syscall.SyscallN(
		(*iUnknownVtbl)(unsafe.Pointer(device.lpVtbl)).pRelease,
		uintptr(unsafe.Pointer(device)),
	)

	return getDeviceID(device)
}

// getDeviceID 获取设备ID
func getDeviceID(device *mmDevice) string {
	var idPtr *uint16
	hr, _, _ := syscall.SyscallN(
		device.lpVtbl.pGetId,
		uintptr(unsafe.Pointer(device)),
		uintptr(unsafe.Pointer(&idPtr)),
	)
	if hr != 0 || idPtr == nil {
		return ""
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(idPtr)))

	return syscall.UTF16ToString((*[256]uint16)(unsafe.Pointer(idPtr))[:])
}

// getDeviceFriendlyName 获取设备友好名称
func getDeviceFriendlyName(device *mmDevice) string {
	// 打开属性存储
	var store *propertyStore
	hr, _, _ := syscall.SyscallN(
		device.lpVtbl.pOpenPropertyStore,
		uintptr(unsafe.Pointer(device)),
		uintptr(STGM_READ),
		uintptr(unsafe.Pointer(&store)),
	)
	if hr != 0 {
		return "未知设备"
	}
	defer syscall.SyscallN(
		(*iUnknownVtbl)(unsafe.Pointer(store.lpVtbl)).pRelease,
		uintptr(unsafe.Pointer(store)),
	)

	// 获取友好名称属性
	var pv propvariant
	hr, _, _ = syscall.SyscallN(
		store.lpVtbl.pGetValue,
		uintptr(unsafe.Pointer(store)),
		uintptr(unsafe.Pointer(pkeyDeviceFriendlyName)),
		uintptr(unsafe.Pointer(&pv)),
	)
	if hr != 0 {
		return "未知设备"
	}

	// 解析字符串值
	if pv.vt == 31 && pv.val != nil { // VT_LPWSTR = 31
		name := syscall.UTF16ToString((*[256]uint16)(pv.val)[:])
		return name
	}

	return "未知设备"
}

// ListRenderDevices 列出所有音频渲染设备（扬声器、耳机等）
func ListRenderDevices() ([]CoreAudioDevice, error) {
	return EnumerateCoreAudioDevices(DataFlowRender, DeviceStateActive)
}

// ListCaptureDevices 列出所有音频捕获设备（麦克风等）
func ListCaptureDevices() ([]CoreAudioDevice, error) {
	return EnumerateCoreAudioDevices(DataFlowCapture, DeviceStateActive)
}
