//go:build windows

package main

import "golang.org/x/sys/windows/registry"

// 樣式存放處；uninstall.ps1 會一併移除。
const (
	styleKey   = `Software\blubatt`
	styleValue = "Style"
)

// loadStyle 讀取樣式；讀不到回預設。
func loadStyle() Style {
	k, err := registry.OpenKey(registry.CURRENT_USER, styleKey, registry.QUERY_VALUE)
	if err != nil {
		return StyleNumberAndBar
	}
	defer k.Close()
	v, _, err := k.GetStringValue(styleValue)
	if err != nil {
		return StyleNumberAndBar
	}
	return ParseStyle(v)
}

// saveStyle 寫入樣式；寫入失敗時本次仍套用，下次啟動回到原值。
func saveStyle(s Style) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, styleKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_ = k.SetStringValue(styleValue, s.String())
}
