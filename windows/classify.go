package main

import "strings"

// Classify 依裝置名稱判斷類型：鍵盤、滑鼠，其餘一律不顯示。
func Classify(name string) Kind {
	n := strings.ToUpper(strings.TrimSpace(name))
	if strings.Contains(n, "KEYS") || strings.Contains(n, "KEYBOARD") || letterDigitPrefix(n, 'K') {
		return KindKeyboard
	}
	if strings.Contains(n, "MOUSE") || strings.Contains(n, "ANYWHERE") || strings.Contains(n, "MASTER") || letterDigitPrefix(n, 'M') {
		return KindMouse
	}
	return KindOther
}

// letterDigitPrefix 判斷字串是否以指定字母加數字開頭（如 K850、M720）。
func letterDigitPrefix(n string, letter byte) bool {
	return len(n) >= 2 && n[0] == letter && n[1] >= '0' && n[1] <= '9'
}
