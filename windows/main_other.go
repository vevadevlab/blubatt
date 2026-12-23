//go:build !windows

package main

import (
	"cmp"
	"fmt"
	"os"
	"strings"
)

// 非 Windows 平台只印出提示；macOS 版在 macos/ 目錄。
func main() {
	chinese = strings.HasPrefix(cmp.Or(os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG")), "zh")
	fmt.Println(say("這是 blubatt 的 Windows 版，請在 Windows 上執行；macOS 版在 macos/ 目錄。",
		"This is the Windows version of blubatt; run it on Windows. The macOS version is in macos/."))
}
