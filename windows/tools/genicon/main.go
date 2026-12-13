// genicon 產生 blubatt 的應用程式圖示（橫向電池），輸出 winres/icon.ico 與 winres/icon.png。
// 用法：在 windows/ 內執行 go run ./tools/genicon
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
)

// 以 size×size 畫電池：外框、正極突起、內部填色。
func draw(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	s := float64(size)
	frame := color.RGBA{0x2b, 0x2b, 0x2b, 0xff}
	fill := color.RGBA{0x3d, 0xb8, 0x5a, 0xff}
	rect := func(x0, y0, x1, y1 float64, c color.RGBA) {
		for y := int(y0 + 0.5); y < int(y1+0.5); y++ {
			for x := int(x0 + 0.5); x < int(x1+0.5); x++ {
				img.SetRGBA(x, y, c)
			}
		}
	}
	t := s * 0.07
	if t < 1 {
		t = 1
	}
	bx0, by0, bx1, by1 := s*0.06, s*0.22, s*0.88, s*0.78
	rect(bx0, by0, bx1, by1, frame)                                      // 外框
	rect(s*0.88, s*0.38, s*0.96, s*0.62, frame)                          // 正極突起
	rect(bx0+t, by0+t, bx1-t, by1-t, color.RGBA{0xff, 0xff, 0xff, 0xff}) // 內底
	rect(bx0+t*1.8, by0+t*1.8, bx1-t*1.8, by1-t*1.8, fill)               // 內部填色
	return img
}

func encode(size int) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, draw(size)); err != nil {
		panic(err)
	}
	return b.Bytes()
}

func main() {
	sizes := []int{16, 32, 48, 256}
	pngs := make([][]byte, len(sizes))
	for i, s := range sizes {
		pngs[i] = encode(s)
	}
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sizes))})
	off := 6 + 16*len(sizes)
	for i, s := range sizes {
		d := byte(s)
		if s >= 256 {
			d = 0
		}
		ico.Write([]byte{d, d, 0, 0})
		binary.Write(&ico, binary.LittleEndian, [2]uint16{1, 32})
		binary.Write(&ico, binary.LittleEndian, [2]uint32{uint32(len(pngs[i])), uint32(off)})
		off += len(pngs[i])
	}
	for _, p := range pngs {
		ico.Write(p)
	}
	if err := os.WriteFile("winres/icon.ico", ico.Bytes(), 0o644); err != nil {
		panic(err)
	}
	if err := os.WriteFile("winres/icon.png", pngs[3], 0o644); err != nil {
		panic(err)
	}
}
