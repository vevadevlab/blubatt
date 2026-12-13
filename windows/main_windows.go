//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime"
)

// main 入口：--dump 輸出診斷文字後離開，否則進入系統匣。
func main() {
	// Win32 視窗、訊息迴圈與計時器都綁定同一個作業系統執行緒。
	runtime.LockOSThread()

	// 先宣告 DPI 感知（Per-Monitor V2）；失敗（例如 manifest 已宣告）可忽略。
	setDpiAware()

	for _, a := range os.Args[1:] {
		if a == "--dump" {
			if err := Dump(os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, "dump 失敗：", err)
				os.Exit(1)
			}
			return
		}
	}

	if err := runTray(); err != nil {
		fmt.Fprintln(os.Stderr, "blubatt：", err)
		os.Exit(1)
	}
}
