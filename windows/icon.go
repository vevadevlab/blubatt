package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// 5×7 點陣字型，每列低 5 位元由左至右（bit4 為最左欄）。
var glyphs = map[rune][7]uint8{
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x08, 0x1F},
	'3': {0x1F, 0x02, 0x04, 0x02, 0x01, 0x11, 0x0E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'F': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x10},
	'?': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x00, 0x04},
}

var (
	bgNormal  = color.RGBA{0x33, 0x33, 0x33, 0xFF}
	bgLow     = color.RGBA{0xC6, 0x28, 0x28, 0xFF}
	bgUnknown = color.RGBA{0x77, 0x77, 0x77, 0xFF}
	fgWhite   = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
)

// RenderIcon 將一格畫成 size×size 的 PNG 位元組。
func RenderIcon(s Slot, size int) []byte {
	if size < 1 {
		size = 1
	}
	bg := bgNormal
	if s.Unknown {
		bg = bgUnknown
	}
	if s.Low {
		bg = bgLow
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetRGBA(x, y, bg)
		}
	}

	scale := size / 12
	if scale < 1 {
		scale = 1
	}
	var runes []rune
	for _, r := range s.Text {
		if _, ok := glyphs[r]; ok {
			runes = append(runes, r)
		}
	}
	if len(runes) > 0 {
		cols := len(runes)*5 + (len(runes) - 1) // 字元間距 1 欄
		x0 := (size - cols*scale) / 2
		y0 := (size - 7*scale) / 2
		for i, r := range runes {
			g := glyphs[r]
			cx := x0 + i*6*scale
			for row := 0; row < 7; row++ {
				for col := 0; col < 5; col++ {
					if g[row]&(1<<uint(4-col)) == 0 {
						continue
					}
					for dy := 0; dy < scale; dy++ {
						for dx := 0; dx < scale; dx++ {
							px, py := cx+col*scale+dx, y0+row*scale+dy
							if px >= 0 && px < size && py >= 0 && py < size {
								img.SetRGBA(px, py, fgWhite)
							}
						}
					}
				}
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}
