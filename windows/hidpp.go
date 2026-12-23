package main

import (
	"errors"
	"fmt"
	"strings"
)

// HID++ 2.0 唯讀查詢（藍牙 LE 直連）。封包格式與電量 feature 參照 Solaar
// （pwr-Solaar/Solaar，lib/logitech_receiver/base.py、hidpp20.py）。
// 只送兩種請求：Root.getFeature（查 feature index）與讀電量，不改任何裝置設定。
const (
	hidppLongID    = 0x11 // 長報告
	hidppDevice    = 0xFF // 直連裝置的 device index
	hidppSoftware  = 0x0D // 用來認出自己的回覆（Options+ 等其他程式也在收發）
	hidppReportLen = 20
)

// hidppCall 送出一個 feature 呼叫並回傳回覆的參數區。
type hidppCall func(index, function byte, params ...byte) ([]byte, error)

func hidppRequest(index, function byte, params ...byte) []byte {
	r := make([]byte, hidppReportLen)
	r[0], r[1], r[2], r[3] = hidppLongID, hidppDevice, index, function<<4|hidppSoftware
	copy(r[4:], params)
	return r
}

// hidppReply 判斷 rsp 是否為 req 的回覆；matched 為 false 時應繼續讀下一個報告。
func hidppReply(req, rsp []byte) (data []byte, matched bool, err error) {
	// 藍牙裝置可能以 device index 0x00 回覆
	if len(rsp) < 7 || (rsp[1] != hidppDevice && rsp[1] != 0x00) {
		return nil, false, nil
	}
	// 錯誤回覆：0xFF（HID++ 2.0）或短報告 0x8F，後接原請求的 index、function
	if (rsp[2] == 0xFF || (rsp[0] == 0x10 && rsp[2] == 0x8F)) && rsp[3] == req[2] && rsp[4] == req[3] {
		return nil, true, fmt.Errorf(say("HID++ 錯誤碼 0x%02X", "HID++ error code 0x%02X"), rsp[5])
	}
	if rsp[0] == hidppLongID && rsp[2] == req[2] && rsp[3] == req[3] {
		return rsp[4:], true, nil
	}
	return nil, false, nil
}

// hidppBattery 依序找 UnifiedBattery（0x1004）與 BatteryLevelStatus（0x1000），回傳 1–100、
// 充電狀態原始值與其解讀。兩者回覆的第一個位元組都是電量百分比（0 表示裝置沒有提供百分比），
// 第三個位元組是狀態；失敗或回覆太短時狀態為 -1；0x1000 沒回報電量時仍回傳狀態。
func hidppBattery(call hidppCall) (percent, status int, charge Charge, err error) {
	for _, f := range []struct {
		id       uint16
		function byte // 讀電量的 function 編號
	}{{0x1004, 1}, {0x1000, 0}} {
		r, err := call(0, 0, byte(f.id>>8), byte(f.id)) // Root.getFeature
		if err != nil {
			return -1, -1, ChargeNone, err
		}
		if len(r) == 0 || r[0] == 0 {
			continue // 裝置沒有這個 feature
		}
		b, err := call(r[0], f.function)
		if err != nil {
			return -1, -1, ChargeNone, err
		}
		status = -1
		if len(b) > 2 {
			status = int(b[2])
		}
		charge = chargeOf(f.id, status)
		// 0x1000 只有放電中才回報百分比，其他狀態回 0；已充飽即 100。
		if f.id == 0x1000 && len(b) > 0 && b[0] == 0 {
			if charge == ChargeFull {
				return 100, status, charge, nil
			}
			return -1, status, charge, fmt.Errorf(say("feature %04X 沒有回報電量：% X", "feature %04X reported no battery level: % X"), f.id, b)
		}
		if len(b) == 0 || b[0] < 1 || b[0] > 100 {
			return -1, -1, ChargeNone, fmt.Errorf(say("feature %04X 回覆的電量無效：% X", "feature %04X returned an invalid battery level: % X"), f.id, b)
		}
		return int(b[0]), status, charge, nil
	}
	return -1, -1, ChargeNone, errors.New(say("沒有支援的電量 feature", "no supported battery feature"))
}

// chargeOf 解讀狀態位元組。兩個 feature 的值不完全相同（依 Linux hid-logitech-hidpp.c）：
// 1、2 都是充電中，3 是充飽；4 在 0x1000 是慢速充電，在 0x1004 是充電錯誤。
// 其他值（放電、電池異常、過熱等）一律當未充電。
func chargeOf(feature uint16, status int) Charge {
	switch {
	case status == 1 || status == 2 || (status == 4 && feature == 0x1000):
		return ChargeCharging
	case status == 3:
		return ChargeFull
	}
	return ChargeNone
}

// chooseBattery 決定顯示值：HID++ 讀得到就用它；讀不到時用系統公布的標準電量，
// 但 K850 與 M720 的標準電量實測回 100（HID++ 為 50），不可當真值，回 -1（顯示 ?）。
func chooseBattery(name string, std, hidpp int, hidppErr error) int {
	if hidppErr == nil {
		return hidpp
	}
	n := strings.ToUpper(name)
	if strings.Contains(n, "K850") || strings.Contains(n, "M720") {
		return -1
	}
	return std
}

// btAddress 從 BTHLE\DEV_<12 位位址>\… 取出小寫位址；格式不符回空字串。
func btAddress(instanceID string) string {
	rest, ok := strings.CutPrefix(strings.ToUpper(instanceID), `BTHLE\DEV_`)
	if !ok {
		return ""
	}
	addr, _, _ := strings.Cut(rest, `\`)
	if len(addr) != 12 {
		return ""
	}
	return strings.ToLower(addr)
}

// isLogiPathOf 判斷 HID 介面路徑是否屬於該藍牙位址的 Logitech 裝置。
func isLogiPathOf(path, addr string) bool {
	p := strings.ToLower(path)
	return addr != "" && strings.Contains(p, "vid&02046d") && strings.Contains(p, "_"+addr+"&col")
}
