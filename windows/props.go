package main

import "fmt"

// devpropKey 為不分平台的 DEVPROPKEY 描述，供 read_windows.go 轉成 windows.DEVPROPKEY，
// 也讓測試能在非 Windows 上核對 GUID。
type devpropKey struct {
	D1  uint32
	D2  uint16
	D3  uint16
	D4  [8]byte
	PID uint32
}

// guidString 回傳 {XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX} 格式。
func (k devpropKey) guidString() string {
	return fmt.Sprintf("{%08X-%04X-%04X-%02X%02X-%02X%02X%02X%02X%02X%02X}",
		k.D1, k.D2, k.D3, k.D4[0], k.D4[1], k.D4[2], k.D4[3], k.D4[4], k.D4[5], k.D4[6], k.D4[7])
}

// 三個 DEVPKEY（設計文件定案）。
var (
	propBattery   = devpropKey{0x104EA319, 0x6EE2, 0x4701, [8]byte{0xBD, 0x47, 0x8D, 0xDB, 0xF4, 0x25, 0xBB, 0xE5}, 2}
	propConnected = devpropKey{0x83DA6326, 0x97A6, 0x4088, [8]byte{0x94, 0x53, 0xA1, 0x92, 0x3F, 0x57, 0x3B, 0x29}, 15}
	propName      = devpropKey{0xA45C254E, 0xDF1C, 0x4EFD, [8]byte{0x80, 0x20, 0x67, 0xD1, 0x46, 0xA8, 0x50, 0xE0}, 14}
)

// parseBattery 將 DEVPKEY 電量原始值轉成 0–100；型別不符或超出範圍回 -1。
func parseBattery(raw any) int {
	n := -1
	switch v := raw.(type) {
	case uint8:
		n = int(v)
	case int8:
		n = int(v)
	case int:
		n = v
	case int32:
		n = int(v)
	case uint32:
		if v > 1000 {
			return -1
		}
		n = int(v)
	case []byte:
		if len(v) != 1 {
			return -1
		}
		n = int(v[0])
	default:
		return -1
	}
	if n < 0 || n > 100 {
		return -1
	}
	return n
}

// parseBool 以「不等於 0」判斷真（DEVPROP_TRUE 為 0xFF）；型別不符視為 false。
func parseBool(raw any) bool {
	switch v := raw.(type) {
	case bool:
		return v
	case uint8:
		return v != 0
	case int8:
		return v != 0
	case int:
		return v != 0
	case int32:
		return v != 0
	case uint32:
		return v != 0
	case []byte:
		return len(v) > 0 && v[0] != 0
	}
	return false
}
