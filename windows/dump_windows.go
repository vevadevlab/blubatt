//go:build windows

package main

import (
	"fmt"
	"io"
)

func kindText(k Kind) string {
	switch k {
	case KindKeyboard:
		return "keyboard"
	case KindMouse:
		return "mouse"
	}
	return "other"
}

// Dump 以純文字列出所有電量節點（含未連線），供 --dump 使用。
func Dump(w io.Writer) error {
	raws, err := readRawDevices()
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "style=%s\n", loadStyle()); err != nil {
		return err
	}
	for _, r := range raws {
		hidpp := "-" // 未查
		if r.HidppErr != nil {
			hidpp = fmt.Sprintf("error:%v", r.HidppErr)
		} else if r.HidppBattery >= 0 {
			hidpp = fmt.Sprint(r.HidppBattery)
		}
		status := "-" // 未查、沒有狀態或回覆太短
		if r.HidppStatus >= 0 {
			status = fmt.Sprint(r.HidppStatus)
		}
		if _, err := fmt.Fprintf(w, "name=%q kind=%s connected=%v(%T) battery=%d std=%d(%T) hidpp=%s charge=%s\n",
			r.Name, kindText(Classify(r.Name)), r.Connected, r.ConnectedRaw, r.Battery, r.StdBattery, r.BatteryRaw, hidpp, status); err != nil {
			return err
		}
	}
	return nil
}
