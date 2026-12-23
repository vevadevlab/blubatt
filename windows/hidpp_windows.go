//go:build windows

package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 單一 HID++ 請求（送出加等回覆）的時限；在 UI 執行緒同步執行，不可太長。
const hidppTimeout = time.Second

var (
	hidDLL            = windows.NewLazySystemDLL("hid.dll")
	pHidGetPreparsed  = hidDLL.NewProc("HidD_GetPreparsedData")
	pHidFreePreparsed = hidDLL.NewProc("HidD_FreePreparsedData")
	pHidGetCaps       = hidDLL.NewProc("HidP_GetCaps")

	guidHidInterface = windows.GUID{Data1: 0x4D1E55B2, Data2: 0xF16F, Data3: 0x11CF, Data4: [8]byte{0x88, 0xCB, 0x00, 0x11, 0x11, 0x00, 0x00, 0x30}}
)

// hidCaps 對應 HIDP_CAPS（共 64 位元組）。
type hidCaps struct {
	Usage, UsagePage    uint16
	InputLen, OutputLen uint16
	FeatureLen          uint16
	Reserved            [17]uint16
	Numbers             [10]uint16
}

func openHID(path string, access uint32) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(p, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
}

// isHidppInterface 判斷是否為 HID++ 長報告的廠商 collection（usage page 0xFF43）。
func isHidppInterface(path string) bool {
	h, err := openHID(path, 0) // 只查描述，不需讀寫權限
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var pre uintptr
	if r, _, _ := pHidGetPreparsed.Call(uintptr(h), uintptr(unsafe.Pointer(&pre))); r&0xFF == 0 {
		return false
	}
	defer pHidFreePreparsed.Call(pre)
	var c hidCaps
	r, _, _ := pHidGetCaps.Call(pre, uintptr(unsafe.Pointer(&c)))
	return uint32(r) == 0x00110000 && // HIDP_STATUS_SUCCESS
		c.UsagePage == 0xFF43 && c.InputLen == hidppReportLen && c.OutputLen == hidppReportLen
}

// overlappedIO 做一次有時限的讀或寫；返回前保證作業已完成或已取消。
func overlappedIO(h windows.Handle, buf []byte, write bool, timeout time.Duration) (int, error) {
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(ev)

	// 作業完成前核心持有這三個位址，需固定住。
	ov := &windows.Overlapped{HEvent: ev}
	n := new(uint32)
	var pin runtime.Pinner
	defer pin.Unpin()
	pin.Pin(ov)
	pin.Pin(n)
	pin.Pin(&buf[0])

	if write {
		err = windows.WriteFile(h, buf, n, ov)
	} else {
		err = windows.ReadFile(h, buf, n, ov)
	}
	if err != nil && err != windows.ERROR_IO_PENDING {
		return 0, err
	}
	ms := max(timeout.Milliseconds(), 0)
	if s, _ := windows.WaitForSingleObject(ev, uint32(ms)); s != windows.WAIT_OBJECT_0 {
		windows.CancelIoEx(h, ov)
		windows.GetOverlappedResult(h, ov, n, true)
		return 0, errors.New(say("逾時", "timed out"))
	}
	err = windows.GetOverlappedResult(h, ov, n, false)
	return int(*n), err
}

// hidCall 回傳在已開啟的 HID++ 介面上收發的 hidppCall。
func hidCall(h windows.Handle) hidppCall {
	return func(index, function byte, params ...byte) ([]byte, error) {
		req := hidppRequest(index, function, params...)
		deadline := time.Now().Add(hidppTimeout)
		if _, err := overlappedIO(h, req, true, hidppTimeout); err != nil {
			return nil, fmt.Errorf(say("HID++ 寫入失敗：%w", "HID++ write failed: %w"), err)
		}
		for time.Now().Before(deadline) {
			buf := make([]byte, hidppReportLen)
			n, err := overlappedIO(h, buf, false, time.Until(deadline))
			if err != nil {
				return nil, fmt.Errorf(say("HID++ 讀取失敗：%w", "HID++ read failed: %w"), err)
			}
			if data, matched, err := hidppReply(req, buf[:n]); matched {
				return data, err
			}
		}
		return nil, errors.New(say("HID++ 沒有回覆", "no HID++ reply"))
	}
}

// readHidppBattery 找出該藍牙位址的 HID++ 介面並讀電量與充電狀態。
func readHidppBattery(addr string) (percent, status int, charge Charge, err error) {
	paths, err := windows.CM_Get_Device_Interface_List("", &guidHidInterface, windows.CM_GET_DEVICE_INTERFACE_LIST_PRESENT)
	if err != nil {
		return -1, -1, ChargeNone, fmt.Errorf(say("列舉 HID 介面失敗：%w", "could not list HID interfaces: %w"), err)
	}
	for _, p := range paths {
		if !isLogiPathOf(p, addr) || !isHidppInterface(p) {
			continue
		}
		h, err := openHID(p, windows.GENERIC_READ|windows.GENERIC_WRITE)
		if err != nil {
			return -1, -1, ChargeNone, fmt.Errorf(say("開啟 HID++ 介面失敗：%w", "could not open the HID++ interface: %w"), err)
		}
		defer windows.CloseHandle(h)
		return hidppBattery(hidCall(h))
	}
	return -1, -1, ChargeNone, errors.New(say("找不到 HID++ 介面", "HID++ interface not found"))
}
