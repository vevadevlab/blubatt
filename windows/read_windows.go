//go:build windows

package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 三個 DEVPKEY 定義在 props.go（不分平台、有測試核對），此處轉成 Windows 型別。
func toWinKey(k devpropKey) windows.DEVPROPKEY {
	return windows.DEVPROPKEY{FmtID: windows.DEVPROPGUID{Data1: k.D1, Data2: k.D2, Data3: k.D3, Data4: k.D4}, PID: windows.DEVPROPID(k.PID)}
}

var (
	keyBattery   = toWinKey(propBattery)
	keyConnected = toWinKey(propConnected)
	keyName      = toWinKey(propName)
)

// x/sys/windows 內建的 SetupDiGetDeviceProperty 只支援字串型別（其餘回 "unimplemented property type"），
// 電量與旗標不是字串，因此自行呼叫 SetupDiGetDevicePropertyW 取得原始型別與位元組。
var procGetDevicePropertyW = windows.NewLazySystemDLL("setupapi.dll").NewProc("SetupDiGetDevicePropertyW")

// getProp 讀單一屬性；回傳 DEVPROPTYPE 與原始位元組。屬性不存在時 err == windows.ERROR_NOT_FOUND。
func getProp(set windows.DevInfo, data *windows.DevInfoData, key *windows.DEVPROPKEY) (uint32, []byte, error) {
	size := uint32(256)
	for {
		buf := make([]byte, size)
		var ptype uint32
		var req uint32
		r, _, e := procGetDevicePropertyW.Call(
			uintptr(set), uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(key)),
			uintptr(unsafe.Pointer(&ptype)), uintptr(unsafe.Pointer(&buf[0])), uintptr(size),
			uintptr(unsafe.Pointer(&req)), 0)
		if r == 0 {
			if e == windows.ERROR_INSUFFICIENT_BUFFER && req > size {
				size = req
				continue
			}
			return 0, nil, e
		}
		if int(req) > len(buf) {
			req = uint32(len(buf))
		}
		return ptype, buf[:req], nil
	}
}

// decodeProp 依 DEVPROPTYPE 轉成 Go 值：BYTE→uint8、BOOLEAN→uint8（保留 0xFF）、
// INT32／UINT32→int、STRING→string，其餘維持 []byte。
func decodeProp(ptype uint32, b []byte) any {
	switch windows.DEVPROPTYPE(ptype) {
	case windows.DEVPROP_TYPE_BYTE, windows.DEVPROP_TYPE_BOOLEAN:
		if len(b) == 1 {
			return b[0]
		}
	case windows.DEVPROP_TYPE_INT32, windows.DEVPROP_TYPE_UINT32:
		if len(b) == 4 {
			return int(int32(uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24))
		}
	case windows.DEVPROP_TYPE_STRING:
		if len(b) >= 2 {
			u := unsafe.Slice((*uint16)(unsafe.Pointer(&b[0])), len(b)/2)
			return windows.UTF16ToString(u)
		}
		return ""
	}
	return b
}

// rawDevice 保留原始型別資訊，供 ReadDevices 與 Dump 共用。
type rawDevice struct {
	Device
	BatteryRaw   any
	ConnectedRaw any   // 旗標屬性不存在時為 nil
	StdBattery   int   // 系統公布的標準電量
	HidppBattery int   // HID++ 讀值；未查或失敗為 -1
	HidppStatus  int   // HID++ 充電狀態原始值；未查或失敗為 -1
	HidppErr     error // 未查時為 nil
}

func readRawDevices() ([]rawDevice, error) {
	set, err := windows.SetupDiGetClassDevsEx(nil, "BTHLE", 0, windows.DIGCF_ALLCLASSES|windows.DIGCF_PRESENT, 0, "")
	if err != nil {
		return nil, fmt.Errorf(say("列舉 BTHLE 裝置失敗：%w", "could not list BTHLE devices: %w"), err)
	}
	defer set.Close()

	var out []rawDevice
	for i := 0; ; i++ {
		data, err := windows.SetupDiEnumDeviceInfo(set, i)
		if err == windows.ERROR_NO_MORE_ITEMS {
			break
		}
		if err != nil {
			return nil, fmt.Errorf(say("列舉裝置節點失敗：%w", "could not enumerate device nodes: %w"), err)
		}

		pt, b, err := getProp(set, data, &keyBattery)
		if err == windows.ERROR_NOT_FOUND {
			continue // 沒有電量屬性，不是目標裝置
		}
		if err != nil {
			return nil, fmt.Errorf(say("讀電量屬性失敗：%w", "could not read the battery property: %w"), err)
		}
		d := rawDevice{BatteryRaw: decodeProp(pt, b)}
		d.StdBattery = parseBattery(d.BatteryRaw)
		d.Battery, d.HidppBattery, d.HidppStatus = d.StdBattery, -1, -1

		pt, b, err = getProp(set, data, &keyConnected)
		if err == nil {
			d.ConnectedRaw = decodeProp(pt, b)
			d.Connected = parseBool(d.ConnectedRaw)
		} else if err != windows.ERROR_NOT_FOUND {
			return nil, fmt.Errorf(say("讀連線旗標失敗：%w", "could not read the connected flag: %w"), err)
		}

		pt, b, err = getProp(set, data, &keyName)
		if err == nil {
			if s, ok := decodeProp(pt, b).(string); ok {
				d.Name = s
			}
		} else if err != windows.ERROR_NOT_FOUND {
			return nil, fmt.Errorf(say("讀名稱失敗：%w", "could not read the device name: %w"), err)
		}

		// 只對已連線的鍵盤、滑鼠查 HID++。
		if d.Connected && Classify(d.Name) != KindOther {
			id, err := windows.SetupDiGetDeviceInstanceId(set, data)
			if err != nil {
				return nil, fmt.Errorf(say("讀裝置識別碼失敗：%w", "could not read the device instance ID: %w"), err)
			}
			d.HidppBattery, d.HidppStatus, d.Charge, d.HidppErr = readHidppBattery(btAddress(id)) // 讀取失敗時為未充電；0x1000 充電中回 0 時仍保留狀態
			d.Battery = chooseBattery(d.Name, d.StdBattery, d.HidppBattery, d.HidppErr)
		}
		out = append(out, d)
	}
	return out, nil
}

// ReadDevices 回傳所有有電量屬性的 BTHLE 節點，含未連線者。
func ReadDevices() ([]Device, error) {
	raws, err := readRawDevices()
	if err != nil {
		return nil, err
	}
	devs := make([]Device, len(raws))
	for i, r := range raws {
		devs[i] = r.Device
	}
	return devs, nil
}
