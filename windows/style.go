package main

// Style 是圖示樣式，由右鍵選單切換並記在登錄檔。零值為預設樣式。
type Style int

const (
	StyleNumberAndBar Style = iota // 數字加電量條（預設）
	StyleNumber                    // 只顯示數字
	StyleBattery                   // 只顯示電池圖形
)

// String 是存進登錄檔的值。
func (s Style) String() string {
	switch s {
	case StyleNumber:
		return "number"
	case StyleBattery:
		return "battery"
	}
	return "numberAndBar"
}

// ParseStyle 解析登錄值；缺少或不認得一律為 StyleNumberAndBar。
func ParseStyle(v string) Style {
	switch v {
	case "number":
		return StyleNumber
	case "battery":
		return StyleBattery
	}
	return StyleNumberAndBar
}
