package main

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

var (
	wantNumberBg  = rgb(0x33, 0x33, 0x33)
	wantNumberLow = rgb(0xC6, 0x28, 0x28)
	wantLightBlue = rgb(100, 195, 255)
)

func TestParseStyle(t *testing.T) {
	for in, want := range map[string]Style{
		"": StyleNumberAndBar, "numberAndBar": StyleNumberAndBar, "bogus": StyleNumberAndBar,
		"number": StyleNumber, "battery": StyleBattery,
	} {
		if got := ParseStyle(in); got != want {
			t.Errorf("ParseStyle(%q) = %v, want %v", in, got, want)
		}
	}
	for _, s := range []Style{StyleNumber, StyleNumberAndBar, StyleBattery} {
		if ParseStyle(s.String()) != s {
			t.Errorf("%v 存取不一致", s)
		}
	}
}

// 只顯示數字：方形、深灰底、數字置中、無電量條；≤20% 整格紅。
func TestRenderNumber(t *testing.T) {
	for _, size := range []int{16, 24, 32} {
		for _, c := range []struct {
			pct  int
			text string
			bg   color.RGBA
		}{{80, "80", wantNumberBg}, {21, "21", wantNumberBg}, {20, "20", wantNumberLow}, {15, "15", wantNumberLow}} {
			img := decodeStyle(t, Slot{Visible: true, Text: c.text, Pct: c.pct, Charge: ChargeCharging}, size, StyleNumber, 'K')
			_, bg := bounds(img, c.bg)
			digits, white := bounds(img, wantWhite)
			if bg+white != size*size {
				t.Errorf("size %d %s 只應有底色與白字 bg=%d white=%d", size, c.text, bg, white)
			}
			if top := digits.Min.Y; top != (size-7*max(1, size/12))/2 {
				t.Errorf("size %d %s 數字未置中 %v", size, c.text, digits)
			}
		}
	}
}

// 只顯示電池圖形：左字母、右直立電量槽，淺藍由下往上填，≤20% 紅，充電中不另加顏色。
func TestRenderBattery(t *testing.T) {
	for _, size := range []int{16, 20, 24, 32} {
		var full image.Rectangle
		for _, pct := range []int{100, 80, 35, 21, 20, 15, 0} {
			for _, charge := range []Charge{ChargeNone, ChargeCharging} {
				for _, letter := range []rune{'K', 'M'} {
					img := decodeStyle(t, Slot{Visible: true, Text: "88", Pct: pct, Charge: charge}, size, StyleBattery, letter)
					want, other := wantLightBlue, wantRed
					if pct <= 20 {
						want, other = wantRed, wantLightBlue
					}
					fill, n := bounds(img, want)
					if n == 0 {
						t.Fatalf("size %d %d%% 沒有填色", size, pct)
					}
					if _, m := bounds(img, other, wantGreen, wantYellow, wantBlue); m != 0 {
						t.Errorf("size %d %d%% 出現不該有的顏色", size, pct)
					}
					white, _ := bounds(img, wantWhite)
					if white.Min.X >= fill.Min.X {
						t.Errorf("size %d %d%% 字母應在電量槽左側 white=%v fill=%v", size, pct, white, fill)
					}
					if pct == 100 {
						full = fill
						if fill.Dy() <= fill.Dx() {
							t.Errorf("size %d 電量槽應直立 %v", size, fill)
						}
						continue
					}
					wantH := max(1, (full.Dy()*pct+50)/100)
					if fill.Dy() != wantH || fill.Max.Y != full.Max.Y || fill.Dx() != full.Dx() {
						t.Errorf("size %d %d%% 填色 %v, want 高 %d 底 %d", size, pct, fill, wantH, full.Max.Y)
					}
				}
			}
		}
		k := RenderIcon(Slot{Visible: true, Pct: 80}, size, StyleBattery, 'K')
		if bytes.Equal(k, RenderIcon(Slot{Visible: true, Pct: 80}, size, StyleBattery, 'M')) {
			t.Errorf("size %d K 與 M 圖示相同", size)
		}
	}
}

func TestRenderUnknownByStyle(t *testing.T) {
	s := Slot{Visible: true, Text: "?", Unknown: true}
	for _, size := range []int{16, 24, 32} {
		now := RenderIcon(s, size, StyleNumberAndBar, 'K')
		if !bytes.Equal(now, RenderIcon(s, size, StyleBattery, 'K')) {
			t.Errorf("size %d 只顯示電池圖形的 ? 應與數字加電量條相同", size)
		}
		img := decodeStyle(t, s, size, StyleNumber, 'K')
		if _, n := bounds(img, wantGray); n == 0 {
			t.Errorf("size %d 「只顯示數字」樣式 ? 應灰底", size)
		}
	}
}
