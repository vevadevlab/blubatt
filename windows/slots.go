package main

import "strconv"

// BuildSlots 依裝置清單決定鍵盤、滑鼠兩格的呈現。
func BuildSlots(devs []Device, readErr error, t texts) (kb, ms Slot) {
	if readErr != nil {
		return Slot{Visible: true, Text: "?", Unknown: true, Tip: t.ReadFailed}, Slot{}
	}
	var kbDevs, msDevs []Device
	for _, d := range devs {
		if !d.Connected {
			continue
		}
		switch Classify(d.Name) {
		case KindKeyboard:
			kbDevs = append(kbDevs, d)
		case KindMouse:
			msDevs = append(msDevs, d)
		}
	}
	return slotOf(kbDevs, t), slotOf(msDevs, t)
}

// slotOf 從同類已連線裝置中取電量最低且有效者。
func slotOf(devs []Device, t texts) Slot {
	if len(devs) == 0 {
		return Slot{}
	}
	best := -1
	for i, d := range devs {
		if d.Battery < 0 || d.Battery > 100 {
			continue
		}
		if best < 0 || d.Battery < devs[best].Battery {
			best = i
		}
	}
	if best < 0 {
		return Slot{Visible: true, Text: "?", Unknown: true, Tip: devs[0].Name}
	}
	d := devs[best]
	text := strconv.Itoa(d.Battery)
	if d.Battery == 100 {
		text = "F"
	}
	tip := d.Name + " " + strconv.Itoa(d.Battery) + "%"
	switch d.Charge {
	case ChargeCharging:
		tip += " " + t.Charging
	case ChargeFull:
		tip += " " + t.Full
	}
	return Slot{
		Visible: true,
		Text:    text,
		Pct:     d.Battery,
		Charge:  d.Charge,
		Tip:     tip,
	}
}
