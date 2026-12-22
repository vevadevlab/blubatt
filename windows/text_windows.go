//go:build windows

package main

import "golang.org/x/sys/windows"

// systemTexts 依使用者的 Windows 顯示語言選文字；讀不到用英文。
func systemTexts() texts {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(langs) == 0 {
		return textsEN
	}
	return textsFor(langs[0])
}
