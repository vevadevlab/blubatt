package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func rgb(r, g, b uint8) color.RGBA { return color.RGBA{r, g, b, 0xFF} }

var (
	wantWhite  = rgb(255, 255, 255)
	wantDark   = rgb(32, 32, 36)
	wantGray   = rgb(0x77, 0x77, 0x77)
	wantTrack  = rgb(90, 90, 95)
	wantGreen  = rgb(46, 204, 80)
	wantYellow = rgb(240, 180, 40)
	wantRed    = rgb(230, 70, 60)
	wantBlue   = rgb(60, 150, 255)
)

func decode(t *testing.T, s Slot, size int) image.Image {
	t.Helper()
	return decodeStyle(t, s, size, StyleNumberAndBar, 'K')
}

func decodeStyle(t *testing.T, s Slot, size int, style Style, letter rune) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(RenderIcon(s, size, style, letter)))
	if err != nil {
		t.Fatalf("size %d 解碼失敗：%v", size, err)
	}
	return img
}

// bounds 回傳指定顏色像素的外框與數量。
func bounds(img image.Image, colors ...color.RGBA) (r image.Rectangle, n int) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			got := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			for _, c := range colors {
				if got == c {
					r = r.Union(image.Rect(x, y, x+1, y+1))
					n++
				}
			}
		}
	}
	return r, n
}

func TestRenderIcon(t *testing.T) {
	cases := []struct {
		name string
		slot Slot
		bg   color.RGBA
	}{
		{"一般", Slot{Visible: true, Text: "80", Pct: 80}, wantDark},
		{"低電量不整格變紅", Slot{Visible: true, Text: "15", Pct: 15}, wantDark},
		{"未知", Slot{Visible: true, Text: "?", Unknown: true}, wantGray},
		{"滿電", Slot{Visible: true, Text: "F", Pct: 100}, wantDark},
	}
	for _, c := range cases {
		for _, size := range []int{1, 8, 16, 20, 24, 32, 48, 64, 256} {
			b := RenderIcon(c.slot, size, StyleNumberAndBar, 'K')
			img := decode(t, c.slot, size)
			if r := img.Bounds(); r.Dx() != size || r.Dy() != size {
				t.Errorf("%s size %d 尺寸 %v", c.name, size, r)
			}
			if !bytes.Equal(b, RenderIcon(c.slot, size, StyleNumberAndBar, 'K')) {
				t.Errorf("%s size %d 同輸入輸出不同", c.name, size)
			}
			if size < 16 {
				continue // 過小尺寸只驗不 panic
			}
			if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
				t.Errorf("%s size %d 圓角外應透明", c.name, size)
			}
			if got := color.RGBAModel.Convert(img.At(size/2, 0)); got != c.bg {
				t.Errorf("%s size %d 底色 %v, want %v", c.name, size, got, c.bg)
			}
		}
	}
}

func TestRenderIconBar(t *testing.T) {
	cases := []struct {
		text   string
		pct    int
		charge Charge
		fill   color.RGBA
	}{
		{"F", 100, ChargeNone, wantGreen},
		{"80", 80, ChargeNone, wantGreen},
		{"41", 41, ChargeNone, wantGreen},
		{"40", 40, ChargeNone, wantYellow},
		{"21", 21, ChargeNone, wantYellow},
		{"20", 20, ChargeNone, wantRed},
		{"0", 0, ChargeNone, wantRed},
		{"15", 15, ChargeCharging, wantBlue},
		{"80", 80, ChargeCharging, wantBlue},
		{"F", 100, ChargeFull, wantGreen},
		{"15", 15, ChargeFull, wantRed},
	}
	for _, size := range []int{16, 20, 24, 32} {
		for _, c := range cases {
			img := decode(t, Slot{Visible: true, Text: c.text, Pct: c.pct, Charge: c.charge}, size)
			fill, n := bounds(img, c.fill)
			if n == 0 {
				t.Fatalf("size %d %s charge %d 沒有填色 %v", size, c.text, c.charge, c.fill)
			}
			for _, other := range []color.RGBA{wantGreen, wantYellow, wantRed, wantBlue} {
				if _, m := bounds(img, other); other != c.fill && m != 0 {
					t.Errorf("size %d %s 出現不該有的顏色 %v", size, c.text, other)
				}
			}
			bar, _ := bounds(img, c.fill, wantTrack)
			digits, white := bounds(img, wantWhite)
			if bar.Dy() < 2 || fill.Dx() < 2 {
				t.Errorf("size %d %s 電量條太小 bar=%v fill=%v", size, c.text, bar, fill)
			}
			if !bar.In(image.Rect(1, 1, size-1, size-1)) || !digits.In(image.Rect(1, 1, size-1, size-1)) {
				t.Errorf("size %d %s 超出邊界 bar=%v digits=%v", size, c.text, bar, digits)
			}
			if digits.Max.Y >= bar.Min.Y {
				t.Errorf("size %d %s 數字與電量條沒有間隔 digits=%v bar=%v", size, c.text, digits, bar)
			}
			// 字形像素數必須是完整的（沒有被裁掉或蓋住）。
			want, scale := 0, digits.Dy()/7
			for _, r := range c.text {
				for _, row := range glyphs[r] {
					for bit := 0; bit < 5; bit++ {
						if row&(1<<bit) != 0 {
							want += scale * scale
						}
					}
				}
			}
			if white != want {
				t.Errorf("size %d %s 白色像素 %d, want %d", size, c.text, white, want)
			}
			wantW := (bar.Dx()*c.pct + 50) / 100
			if wantW < bar.Dy() {
				wantW = bar.Dy()
			}
			if fill.Dx() != wantW || fill.Min.X != bar.Min.X {
				t.Errorf("size %d %s 填色寬 %d, want %d", size, c.text, fill.Dx(), wantW)
			}
		}
	}
}

func TestRenderIconUnknownHasNoBar(t *testing.T) {
	for _, size := range []int{16, 20, 24, 32} {
		img := decode(t, Slot{Visible: true, Text: "?", Unknown: true}, size)
		if _, n := bounds(img, wantTrack, wantGreen, wantYellow, wantRed, wantBlue); n != 0 {
			t.Errorf("size %d 未知不應有電量條", size)
		}
		if _, n := bounds(img, wantWhite); n == 0 {
			t.Errorf("size %d 沒有 ?", size)
		}
	}
}
