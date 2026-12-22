package main

import "strings"

// texts 是介面上看得到的文字：系統顯示語言為中文用繁體中文，其他一律英文。
type texts struct {
	Style      string
	Quit       string
	Charging   string
	Full       string
	ReadFailed string
	Styles     [3]string // 以 Style 值為索引
}

var (
	textsZH = texts{Style: "樣式", Quit: "結束 blubatt", Charging: "充電中", Full: "已充飽", ReadFailed: "讀取失敗",
		Styles: [3]string{StyleNumber: "只顯示數字", StyleNumberAndBar: "數字加電量條", StyleBattery: "只顯示電池圖形"}}
	textsEN = texts{Style: "Style", Quit: "Quit blubatt", Charging: "Charging", Full: "Fully charged", ReadFailed: "Read failed",
		Styles: [3]string{StyleNumber: "Number only", StyleNumberAndBar: "Number and bar", StyleBattery: "Battery graphic only"}}
)

// textsFor 依語言標籤（如 zh-TW、en-US）選文字。
func textsFor(tag string) texts {
	if strings.HasPrefix(strings.ToLower(tag), "zh") {
		return textsZH
	}
	return textsEN
}
