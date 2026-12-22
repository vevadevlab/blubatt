package main

// Kind 表示裝置類型。
type Kind int

const (
	KindOther    Kind = iota // 其他（如 AirPods），不顯示
	KindKeyboard             // 鍵盤
	KindMouse                // 滑鼠
)

// Charge 是 HID++ 回報的充電狀態；讀不到一律 ChargeNone。
type Charge int

const (
	ChargeNone     Charge = iota // 未充電或未知
	ChargeCharging               // 充電中
	ChargeFull                   // 已充飽
)

// Device 是一台有電量屬性的藍牙 LE 裝置。
// Connected 來自 DEVPKEY {83DA6326-97A6-4088-9453-A1923F573B29} 15（不等於 0 為 true）；
// Battery 為要顯示的電量：HID++ 讀值優先，讀不到時依 chooseBattery 使用標準電量
// DEVPKEY {104EA319-6EE2-4701-BD47-8DDBF425BBE5} 2；0–100，沒有可信值為 -1。
type Device struct {
	Name      string
	Connected bool
	Battery   int
	Charge    Charge
}

// Slot 是系統匣一格的呈現狀態。
// Text 為 "80"、"F"（100）或 "?"；Pct 決定電量條長度與顏色；
// Charge 為充電中時電量條改藍色；Unknown 表示灰底、不畫電量條。
type Slot struct {
	Visible bool
	Text    string
	Pct     int
	Charge  Charge
	Unknown bool
	Tip     string
}
