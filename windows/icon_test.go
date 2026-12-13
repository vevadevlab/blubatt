package main

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
)

func TestRenderIcon(t *testing.T) {
	cases := []struct {
		name   string
		slot   Slot
		corner color.RGBA
	}{
		{"一般", Slot{Visible: true, Text: "80"}, color.RGBA{0x33, 0x33, 0x33, 0xFF}},
		{"低電量", Slot{Visible: true, Text: "15", Low: true}, color.RGBA{0xC6, 0x28, 0x28, 0xFF}},
		{"未知", Slot{Visible: true, Text: "?", Unknown: true}, color.RGBA{0x77, 0x77, 0x77, 0xFF}},
		{"滿電", Slot{Visible: true, Text: "F"}, color.RGBA{0x33, 0x33, 0x33, 0xFF}},
	}
	for _, c := range cases {
		for _, size := range []int{1, 8, 16, 24, 32, 48, 64, 256} {
			b := RenderIcon(c.slot, size)
			img, err := png.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatalf("%s size %d 解碼失敗：%v", c.name, size, err)
			}
			if r := img.Bounds(); r.Dx() != size || r.Dy() != size {
				t.Errorf("%s size %d 尺寸 %v", c.name, size, r)
			}
			got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
			if size >= 16 && got != c.corner { // 過小尺寸文字會蓋住角落，只驗不 panic
				t.Errorf("%s size %d 角落 %v, want %v", c.name, size, got, c.corner)
			}
			if !bytes.Equal(b, RenderIcon(c.slot, size)) {
				t.Errorf("%s size %d 同輸入輸出不同", c.name, size)
			}
		}
	}
}

func TestRenderIconHasText(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(RenderIcon(Slot{Visible: true, Text: "88"}, 24)))
	if err != nil {
		t.Fatal(err)
	}
	white := 0
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			if color.RGBAModel.Convert(img.At(x, y)).(color.RGBA) == (color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}) {
				white++
			}
		}
	}
	if white == 0 {
		t.Error("沒有白色文字像素")
	}
}
