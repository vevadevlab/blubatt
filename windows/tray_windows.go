//go:build windows

package main

import (
	"errors"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 讀取與更新週期（單一常數）。
const pollInterval = 15 * time.Second

// 視窗訊息與常數。
const (
	wmNull        = 0x0000
	wmDestroy     = 0x0002
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmRButtonUp   = 0x0205
	wmContextMenu = 0x007B // 等同 NIN_CONTEXTMENU
	wmTrayMsg     = 0x8000 + 1

	timerID      = 1
	menuQuitID   = 1
	menuStyleID  = 10 // 加上 Style 值即各樣式的選單 ID
	smCxSmIcon   = 49
	idiApp       = 32512
	mfString     = 0x0000
	mfChecked    = 0x0008
	mfPopup      = 0x0010
	tpmRightBtn  = 0x0002
	tpmReturnCmd = 0x0100

	nifMessage = 0x1
	nifIcon    = 0x2
	nifTip     = 0x4
	nifState   = 0x8
	nisHidden  = 0x1

	nimAdd    = 0
	nimModify = 1
	nimDelete = 2

	dpiPerMonitorAwareV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT -4
)

// notifyIconData 對應 NOTIFYICONDATAW（Vista 之後版面，含 guidItem 與 hBalloonIcon）。
type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UTimeout         uint32 // union：uTimeout / uVersion
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type point struct{ X, Y int32 }

type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	pSetDpiAwareCtx    = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetDpiForWindow   = user32.NewProc("GetDpiForWindow")
	pGetMetricsForDpi  = user32.NewProc("GetSystemMetricsForDpi")
	pRegisterClassEx   = user32.NewProc("RegisterClassExW")
	pCreateWindowEx    = user32.NewProc("CreateWindowExW")
	pDefWindowProc     = user32.NewProc("DefWindowProcW")
	pGetMessage        = user32.NewProc("GetMessageW")
	pTranslateMessage  = user32.NewProc("TranslateMessage")
	pDispatchMessage   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage   = user32.NewProc("PostQuitMessage")
	pSetTimer          = user32.NewProc("SetTimer")
	pKillTimer         = user32.NewProc("KillTimer")
	pCreateIconFromRes = user32.NewProc("CreateIconFromResourceEx")
	pDestroyIcon       = user32.NewProc("DestroyIcon")
	pLoadIcon          = user32.NewProc("LoadIconW")
	pCreatePopupMenu   = user32.NewProc("CreatePopupMenu")
	pAppendMenu        = user32.NewProc("AppendMenuW")
	pTrackPopupMenu    = user32.NewProc("TrackPopupMenu")
	pDestroyMenu       = user32.NewProc("DestroyMenu")
	pGetCursorPos      = user32.NewProc("GetCursorPos")
	pSetForegroundWnd  = user32.NewProc("SetForegroundWindow")
	pPostMessage       = user32.NewProc("PostMessageW")
	pShellNotifyIconW  = shell32.NewProc("Shell_NotifyIconW")
	kernel32           = windows.NewLazySystemDLL("kernel32.dll")
	pGetModuleHandle   = kernel32.NewProc("GetModuleHandleW")
)

// 一格系統匣圖示的狀態。
type trayItem struct {
	uid    uint32
	letter rune    // 「只顯示電池圖形」樣式的代號
	hIcon  uintptr // 目前使用的圖示
	owned  bool    // true 表示 hIcon 由我們建立，需 DestroyIcon
}

var (
	hwnd     uintptr
	items    = [2]*trayItem{{uid: 1, letter: 'K'}, {uid: 2, letter: 'M'}} // 1 鍵盤、2 滑鼠
	style    Style
	ui       texts   // 啟動時依系統顯示語言決定
	defIcon  uintptr // 系統預設圖示（共用，不可 Destroy）
	quitting bool
)

func setDpiAware() {
	pSetDpiAwareCtx.Call(dpiPerMonitorAwareV2)
}

// iconSize 取目前 DPI 下的小圖示邊長。
// 用隱藏視窗的 DPI（Per-Monitor V2 會跟著目前縮放變動），不用登入時固定的系統 DPI。
func iconSize() int {
	dpi, _, _ := pGetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		dpi = 96
	}
	n, _, _ := pGetMetricsForDpi.Call(smCxSmIcon, dpi)
	if n == 0 {
		n = 16
	}
	return int(n)
}

// makeIcon 把 PNG 位元組轉成 HICON。
func makeIcon(png []byte, size int) uintptr {
	if len(png) == 0 {
		return 0
	}
	h, _, _ := pCreateIconFromRes.Call(
		uintptr(unsafe.Pointer(&png[0])), uintptr(len(png)),
		1, 0x00030000, uintptr(size), uintptr(size), 0)
	return h
}

func destroyIcon(h uintptr) {
	if h != 0 {
		pDestroyIcon.Call(h)
	}
}

func notify(op uintptr, nid *notifyIconData) bool {
	r, _, _ := pShellNotifyIconW.Call(op, uintptr(unsafe.Pointer(nid)))
	return r != 0
}

func newNid(uid uint32) notifyIconData {
	var nid notifyIconData
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = uid
	nid.UCallbackMessage = wmTrayMsg
	return nid
}

// applySlot 以 NIM_MODIFY 更新一格，失敗再 NIM_ADD（涵蓋開機時工作列未就緒與 explorer 重啟）。
func applySlot(it *trayItem, s Slot, size int) {
	nid := newNid(it.uid)
	nid.UFlags = nifMessage | nifState
	nid.DwStateMask = nisHidden

	newIcon := uintptr(0)
	if s.Visible {
		newIcon = makeIcon(RenderIcon(s, size, style, it.letter), size)
	}
	if s.Visible && newIcon != 0 {
		nid.UFlags |= nifIcon | nifTip
		nid.HIcon = newIcon
		tip, _ := windows.UTF16FromString(s.Tip)
		if len(tip) > len(nid.SzTip)-1 {
			tip = tip[:len(nid.SzTip)-1]
		}
		copy(nid.SzTip[:], tip) // 其餘維持 0，自然以 NUL 結尾
	} else {
		nid.DwState = nisHidden // 不可見（或圖示建立失敗）：隱藏，不刪除
		nid.UFlags |= nifIcon
		nid.HIcon = it.hIcon
		if nid.HIcon == 0 {
			nid.HIcon = defIcon
		}
	}

	ok := notify(nimModify, &nid)
	if !ok {
		ok = notify(nimAdd, &nid)
	}
	if !ok {
		destroyIcon(newIcon)
		return
	}
	if newIcon != 0 {
		if it.owned {
			destroyIcon(it.hIcon)
		}
		it.hIcon, it.owned = newIcon, true
	}
}

// refresh 讀取裝置並更新兩格。
func refresh() {
	devs, err := ReadDevices()
	kb, ms := BuildSlots(devs, err, ui)
	size := iconSize()
	applySlot(items[0], kb, size)
	applySlot(items[1], ms, size)
}

// deleteAll 刪除兩格並釋放圖示（可重複呼叫）。
func deleteAll() {
	for _, it := range items {
		nid := newNid(it.uid)
		notify(nimDelete, &nid)
		if it.owned {
			destroyIcon(it.hIcon)
		}
		it.hIcon, it.owned = 0, false
	}
}

func appendMenu(menu, flags, id uintptr, label string) {
	text, _ := windows.UTF16PtrFromString(label)
	pAppendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(text)))
}

func showMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	// 子選單隨父選單一起銷毀。
	sub, _, _ := pCreatePopupMenu.Call()
	if sub != 0 {
		for _, s := range []Style{StyleNumber, StyleNumberAndBar, StyleBattery} {
			flags := uintptr(mfString)
			if s == style {
				flags |= mfChecked
			}
			appendMenu(sub, flags, menuStyleID+uintptr(s), ui.Styles[s])
		}
		appendMenu(menu, mfPopup, sub, ui.Style)
	}
	appendMenu(menu, mfString, menuQuitID, ui.Quit)

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWnd.Call(hwnd) // 否則選單點外面不會關閉
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmRightBtn|tpmReturnCmd,
		uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	pPostMessage.Call(hwnd, wmNull, 0, 0)

	switch {
	case cmd == menuQuitID:
		quit()
	case cmd >= menuStyleID:
		style = Style(cmd - menuStyleID)
		saveStyle(style)
		refresh()
	}
}

func quit() {
	if quitting {
		return
	}
	quitting = true
	pKillTimer.Call(hwnd, timerID)
	deleteAll()
	pPostQuitMessage.Call(0)
}

func wndProc(h, m, wp, lp uintptr) uintptr {
	switch uint32(m) {
	case wmTimer:
		if !quitting {
			refresh()
		}
		return 0
	case wmTrayMsg:
		switch uint32(lp) & 0xFFFF {
		case wmRButtonUp, wmContextMenu:
			showMenu()
		}
		return 0
	case wmDestroy:
		quit()
		return 0
	}
	r, _, _ := pDefWindowProc.Call(h, m, wp, lp)
	return r
}

// runTray 建立隱藏視窗與計時器，進入訊息迴圈；離開前一律 NIM_DELETE。
func runTray() error {
	inst, _, _ := pGetModuleHandle.Call(0)
	defIcon, _, _ = pLoadIcon.Call(0, idiApp)

	className, _ := windows.UTF16PtrFromString("blubattTrayWnd")
	wc := wndClassEx{
		LpfnWndProc:   windows.NewCallback(wndProc),
		HInstance:     inst,
		LpszClassName: className,
	}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if a, _, e := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); a == 0 {
		return errors.New(say("RegisterClassEx 失敗：", "RegisterClassEx failed: ") + e.Error())
	}
	var e error
	hwnd, _, e = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(className)),
		0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return errors.New(say("CreateWindowEx 失敗：", "CreateWindowEx failed: ") + e.Error())
	}
	defer deleteAll()

	pSetTimer.Call(hwnd, timerID, uintptr(pollInterval/time.Millisecond), 0)
	style = loadStyle()
	ui = systemTexts()
	refresh() // 啟動時立刻讀一次

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}
