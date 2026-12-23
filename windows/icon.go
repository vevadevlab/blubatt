package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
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
	'K': {0x11, 0x12, 0x14, 0x18, 0x14, 0x12, 0x11},
	'M': {0x11, 0x1B, 0x15, 0x15, 0x11, 0x11, 0x11},
	'?': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x00, 0x04},
}

var (
	bgNormal    = color.RGBA{32, 32, 36, 0xFF}
	bgUnknown   = color.RGBA{0x77, 0x77, 0x77, 0xFF}
	fgWhite     = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	barTrack    = color.RGBA{90, 90, 95, 0xFF}
	barGreen    = color.RGBA{46, 204, 80, 0xFF}
	barYellow   = color.RGBA{240, 180, 40, 0xFF}
	barRed      = color.RGBA{230, 70, 60, 0xFF}
	barCharging = color.RGBA{60, 150, 255, 0xFF}
	barLight    = color.RGBA{100, 195, 255, 0xFF} // 「只顯示電池圖形」樣式的填色
	bgNumber    = color.RGBA{0x33, 0x33, 0x33, 0xFF}
	bgLow       = color.RGBA{0xC6, 0x28, 0x28, 0xFF}
)

func barColor(s Slot) color.RGBA {
	switch {
	case s.Charge == ChargeCharging:
		return barCharging
	case s.Pct <= 20:
		return barRed
	case s.Pct <= 40:
		return barYellow
	}
	return barGreen
}

// RenderIcon 依樣式將一格畫成 size×size 的 PNG 位元組；letter 是 「只顯示電池圖形」樣式的裝置代號（K、M）。
// 讀不到電量（Unknown）時畫灰底與 ?，沒有電量條。
func RenderIcon(s Slot, size int, style Style, letter rune) []byte {
	if size < 1 {
		size = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	switch {
	case style == StyleNumber:
		drawNumber(img, s, size)
	case style == StyleBattery && !s.Unknown:
		drawBattery(img, s, size, letter)
	default:
		drawNumberAndBar(img, s, size)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

func fillRect(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	draw.Draw(img, r, image.NewUniform(c), image.Point{}, draw.Src)
}

// inRounded 判斷像素中心是否落在圓角矩形內。
func inRounded(x, y int, r image.Rectangle, radius float64) bool {
	px, py := float64(x)+0.5, float64(y)+0.5
	if px < float64(r.Min.X) || px > float64(r.Max.X) || py < float64(r.Min.Y) || py > float64(r.Max.Y) {
		return false
	}
	dx := max(float64(r.Min.X)+radius-px, px-(float64(r.Max.X)-radius), 0)
	dy := max(float64(r.Min.Y)+radius-py, py-(float64(r.Max.Y)-radius), 0)
	return dx*dx+dy*dy <= radius*radius
}

// drawPlate 畫深色（或灰色）圓角底，深淺色工作列都看得清楚。
func drawPlate(img *image.RGBA, size int, bg color.RGBA) {
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if inRounded(x, y, img.Bounds(), float64(size)/6) {
				img.SetRGBA(x, y, bg)
			}
		}
	}
}

// drawGlyph 以 scale 倍畫一個白色字元，左上角在 (x0, y0)；超出圖外的像素自動略過。
func drawGlyph(img *image.RGBA, r rune, x0, y0, scale int) {
	g := glyphs[r]
	for row := 0; row < 7; row++ {
		for col := 0; col < 5; col++ {
			if g[row]&(1<<uint(4-col)) != 0 {
				x, y := x0+col*scale, y0+row*scale
				fillRect(img, image.Rect(x, y, x+scale, y+scale), fgWhite)
			}
		}
	}
}

// drawText 水平置中畫出 text 中認得的字元。
func drawText(img *image.RGBA, text string, size, y0, scale int) {
	var runes []rune
	for _, r := range text {
		if _, ok := glyphs[r]; ok {
			runes = append(runes, r)
		}
	}
	cols := len(runes)*5 + (len(runes) - 1) // 字元間距 1 欄
	x0 := (size - cols*scale) / 2
	for i, r := range runes {
		drawGlyph(img, r, x0+i*6*scale, y0, scale)
	}
}

// drawNumber：「只顯示數字」樣式。方形底、數字置中；≤20% 整格紅。
func drawNumber(img *image.RGBA, s Slot, size int) {
	bg := bgNumber
	switch {
	case s.Unknown:
		bg = bgUnknown
	case s.Pct <= 20:
		bg = bgLow
	}
	fillRect(img, img.Bounds(), bg)
	scale := max(1, size/12)
	drawText(img, s.Text, size, (size-7*scale)/2, scale)
}

// drawNumberAndBar：深色圓角底、上方數字、下方電量條。
func drawNumberAndBar(img *image.RGBA, s Slot, size int) {
	bg := bgNormal
	if s.Unknown {
		bg = bgUnknown
	}
	drawPlate(img, size, bg)

	scale := max(1, size/12)
	// 數字與電量條合起來垂直置中。
	barH := max(3, size/8)
	gap := max(1, size/10)
	blockH := 7 * scale
	if !s.Unknown {
		blockH += gap + barH
	}
	drawText(img, s.Text, size, (size-blockH)/2, scale)

	if !s.Unknown {
		margin := max(1, size/10)
		w := size - 2*margin
		fill := min(w, max(barH, (w*s.Pct+50)/100)) // 0% 也留看得到的一小段
		top := (size-blockH)/2 + 7*scale + gap
		fillRect(img, image.Rect(margin, top, margin+w, top+barH), barTrack)
		fillRect(img, image.Rect(margin, top, margin+fill, top+barH), barColor(s))
	}
}

// drawBattery：左側代號字母、右側直立圓角電量槽，由下往上填；≤20% 紅。
func drawBattery(img *image.RGBA, s Slot, size int, letter rune) {
	drawPlate(img, size, bgNormal)

	scale := max(1, size/12)
	bw := max(6, size*3/8)
	margin := max(2, size/10)
	bh := size - 2*margin
	gap := max(1, size/16)
	x0 := (size - (5*scale + gap + bw)) / 2
	drawGlyph(img, letter, x0, (size-7*scale)/2, scale)

	bx := x0 + 5*scale + gap
	outer := image.Rect(bx, margin, bx+bw, margin+bh)
	stroke := max(1, size/16)
	radius := float64(bw) / 3
	for y := outer.Min.Y; y < outer.Max.Y; y++ {
		for x := outer.Min.X; x < outer.Max.X; x++ {
			if inRounded(x, y, outer, radius) && !inRounded(x, y, outer.Inset(stroke), max(0, radius-float64(stroke))) {
				img.SetRGBA(x, y, fgWhite)
			}
		}
	}
	inset := stroke
	if size >= 24 {
		inset++ // 外框與填色之間留一圈底色
	}
	inner := outer.Inset(inset)
	h := max(1, (inner.Dy()*s.Pct+50)/100) // 0% 也留看得到的一線
	color := barLight
	if s.Pct <= 20 {
		color = barRed
	}
	fillRect(img, image.Rect(inner.Min.X, inner.Max.Y-h, inner.Max.X, inner.Max.Y), color)
}
