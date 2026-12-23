package main

import (
	"bytes"
	"errors"
	"testing"
)

// 報告內容取自 Windows 實機測試（K850：feature 0x1000 在 index 7）。
func rep(b ...byte) []byte { return append(b, make([]byte, 20-len(b))...) }

func TestHidppRequest(t *testing.T) {
	want := rep(0x11, 0xFF, 0x00, 0x0D, 0x10, 0x00)
	if got := hidppRequest(0, 0, 0x10, 0x00); !bytes.Equal(got, want) {
		t.Errorf("got % X want % X", got, want)
	}
	if got := hidppRequest(7, 1); got[2] != 7 || got[3] != 0x1D || len(got) != 20 {
		t.Errorf("got % X", got)
	}
}

func TestHidppReply(t *testing.T) {
	req := hidppRequest(7, 0)
	cases := []struct {
		name    string
		rsp     []byte
		matched bool
		isErr   bool
		first   byte
	}{
		{"相符", rep(0x11, 0xFF, 7, 0x0D, 0x32, 0x14), true, false, 0x32},
		{"藍牙裝置回 index 0", rep(0x11, 0x00, 7, 0x0D, 0x32), true, false, 0x32},
		{"其他程式的 software id", rep(0x11, 0xFF, 7, 0x0B, 0x32), false, false, 0},
		{"其他 feature index", rep(0x11, 0xFF, 8, 0x0D, 0x32), false, false, 0},
		{"其他 device index", rep(0x11, 0x01, 7, 0x0D, 0x32), false, false, 0},
		{"HID++ 2.0 錯誤", rep(0x11, 0xFF, 0xFF, 7, 0x0D, 0x05), true, true, 0},
		{"短錯誤報告", []byte{0x10, 0xFF, 0x8F, 7, 0x0D, 0x01, 0}, true, true, 0},
		{"太短", []byte{0x11, 0xFF, 7}, false, false, 0},
	}
	for _, c := range cases {
		data, matched, err := hidppReply(req, c.rsp)
		if matched != c.matched || (err != nil) != c.isErr {
			t.Errorf("%s: matched=%v err=%v", c.name, matched, err)
			continue
		}
		if matched && err == nil && data[0] != c.first {
			t.Errorf("%s: data=% X", c.name, data)
		}
	}
}

// fakeDevice 模擬一台支援單一電量 feature 的裝置。
func fakeDevice(feature uint16, fn, level byte) hidppCall {
	return func(idx, f byte, params ...byte) ([]byte, error) {
		if idx == 0 && f == 0 {
			if uint16(params[0])<<8|uint16(params[1]) == feature {
				return []byte{7, 0, 0}, nil
			}
			return []byte{0, 0, 0}, nil
		}
		if idx == 7 && f == fn {
			return []byte{level, 0x14, 0}, nil
		}
		return nil, errors.New("非預期請求")
	}
}

func TestHidppBattery(t *testing.T) {
	cases := []struct {
		name  string
		call  hidppCall
		want  int
		isErr bool
	}{
		{"0x1000", fakeDevice(0x1000, 0, 50), 50, false},
		{"0x1004 用 function 1", fakeDevice(0x1004, 1, 85), 85, false},
		{"電量 0 視為未知", fakeDevice(0x1000, 0, 0), -1, true},
		{"超出範圍", fakeDevice(0x1004, 1, 101), -1, true},
		{"沒有電量 feature", fakeDevice(0x1001, 0, 50), -1, true},
		{"傳輸錯誤", func(byte, byte, ...byte) ([]byte, error) { return nil, errors.New("逾時") }, -1, true},
	}
	for _, c := range cases {
		got, status, _, err := hidppBattery(c.call)
		if got != c.want || (err != nil) != c.isErr {
			t.Errorf("%s: got %d err=%v", c.name, got, err)
		}
		wantStatus := 0
		if c.isErr {
			wantStatus = -1
		}
		if c.name == "電量 0 視為未知" {
			wantStatus = 0 // 0x1000 電量無效時仍回報狀態
		}
		if status != wantStatus {
			t.Errorf("%s: status %d, want %d", c.name, status, wantStatus)
		}
	}
}

func TestChooseBattery(t *testing.T) {
	fail := errors.New("x")
	cases := []struct {
		name     string
		std, hpp int
		err      error
		want     int
	}{
		{"Keyboard K850", 100, 50, nil, 50},
		{"Keyboard K850", 100, -1, fail, -1},
		{"M720 Triathlon", 100, -1, fail, -1},
		{"MX KEYS S", 85, 80, nil, 80},
		{"MX KEYS S", 85, -1, fail, 85},
		{"MX Anywhere3SB", 100, -1, fail, 100},
		{"Microsoft Arc Mouse", 100, -1, fail, 100},
	}
	for _, c := range cases {
		if got := chooseBattery(c.name, c.std, c.hpp, c.err); got != c.want {
			t.Errorf("%s std=%d hpp=%d: got %d want %d", c.name, c.std, c.hpp, got, c.want)
		}
	}
}

func TestBTAddressAndPath(t *testing.T) {
	if got := btAddress(`BTHLE\DEV_D100F4494E1D\8&ABC&0&D100F4494E1D`); got != "d100f4494e1d" {
		t.Errorf("addr = %q", got)
	}
	for _, id := range []string{"", `USB\VID_046D`, `BTHLE\DEV_123`} {
		if got := btAddress(id); got != "" {
			t.Errorf("%q: addr = %q", id, got)
		}
	}
	p := `\?\HID#{00001812-0000-1000-8000-00805f9b34fb}_Dev_VID&02046d_PID&b015_REV&0013_d100f4494e1d&Col03#9&20cce30d&0&0002#{4d1e55b2-f16f-11cf-88cb-001111000030}`
	if !isLogiPathOf(p, "d100f4494e1d") {
		t.Error("應相符")
	}
	if isLogiPathOf(p, "f58eba5b6dcd") || isLogiPathOf(p, "") {
		t.Error("不應相符")
	}
}

// statusDevice 模擬支援單一電量 feature、回覆固定參數的裝置。
func statusDevice(feature uint16, params ...byte) hidppCall {
	return func(idx, f byte, p ...byte) ([]byte, error) {
		if idx == 0 {
			if uint16(p[0])<<8|uint16(p[1]) == feature {
				return []byte{7, 0, 0}, nil
			}
			return []byte{0, 0, 0}, nil
		}
		return params, nil
	}
}

// 同一個狀態值在兩個 feature 的意義不同（Linux hid-logitech-hidpp.c 的
// hidpp20_batterylevel_map_status_capacity 與 hidpp20_unifiedbattery_map_status）。
func TestHidppChargeStatus(t *testing.T) {
	const none, chg, full = ChargeNone, ChargeCharging, ChargeFull
	for _, c := range []struct {
		feature uint16
		want    []Charge // 以狀態值 0..7 為索引
	}{
		{0x1004, []Charge{none, chg, chg, full, none, none, none, none}}, // 4 是充電錯誤
		{0x1000, []Charge{none, chg, chg, full, chg, none, none, none}},  // 4 是慢速充電
	} {
		for status, want := range c.want {
			_, got, charge, err := hidppBattery(statusDevice(c.feature, 50, 20, byte(status)))
			if err != nil || got != status || charge != want {
				t.Errorf("%04X status %d: got %d charge %d err=%v", c.feature, status, got, charge, err)
			}
		}
		pct, got, charge, err := hidppBattery(statusDevice(c.feature, 50, 20))
		if pct != 50 || got != -1 || err != nil || charge != none {
			t.Errorf("%04X 回覆太短: pct=%d status=%d err=%v", c.feature, pct, got, err)
		}
	}
}

// 0x1000 在非放電狀態時電量回 0：已充飽視為 100，充電中保留狀態、電量未知。
func TestHidppZeroLevelWhileOnPower(t *testing.T) {
	pct, _, charge, err := hidppBattery(statusDevice(0x1000, 0, 0, 3))
	if pct != 100 || charge != ChargeFull || err != nil {
		t.Errorf("已充飽: pct=%d charge=%d err=%v", pct, charge, err)
	}
	pct, _, charge, err = hidppBattery(statusDevice(0x1000, 0, 0, 1))
	if pct != -1 || charge != ChargeCharging || err == nil {
		t.Errorf("充電中: pct=%d charge=%d err=%v", pct, charge, err)
	}
	if pct, _, _, err = hidppBattery(statusDevice(0x1004, 0, 0, 3)); pct != -1 || err == nil {
		t.Errorf("0x1004 電量 0: pct=%d err=%v", pct, err)
	}
}

// 錯誤文字跟系統語言走（--dump 會印出來）。
func TestErrorLanguage(t *testing.T) {
	defer func(old bool) { chinese = old }(chinese)
	req := hidppRequest(7, 0)
	bad := rep(0x11, 0xFF, 0xFF, 7, 0x0D, 0x05)
	for _, c := range []struct {
		zh               bool
		code, noFeature  string
		noLevel, invalid string
	}{
		{true, "HID++ 錯誤碼 0x05", "沒有支援的電量 feature", "feature 1000 沒有回報電量：00 00 01", "feature 1004 回覆的電量無效：00 00 00"},
		{false, "HID++ error code 0x05", "no supported battery feature", "feature 1000 reported no battery level: 00 00 01", "feature 1004 returned an invalid battery level: 00 00 00"},
	} {
		chinese = c.zh
		_, _, got := hidppReply(req, bad)
		_, _, _, none := hidppBattery(statusDevice(0x1001, 50))
		_, _, _, zero := hidppBattery(statusDevice(0x1000, 0, 0, 1))
		_, _, _, inv := hidppBattery(statusDevice(0x1004, 0, 0, 0))
		for _, p := range [][2]string{{got.Error(), c.code}, {none.Error(), c.noFeature}, {zero.Error(), c.noLevel}, {inv.Error(), c.invalid}} {
			if p[0] != p[1] {
				t.Errorf("zh=%v: got %q want %q", c.zh, p[0], p[1])
			}
		}
	}
}
