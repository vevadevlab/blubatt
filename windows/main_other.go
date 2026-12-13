//go:build !windows

package main

import "fmt"

// 非 Windows 平台只印出提示；macOS 版在 macos/ 目錄。
func main() {
	fmt.Println("這是 blubatt 的 Windows 版，請在 Windows 上執行；macOS 版在 macos/ 目錄。")
}
