package main

import (
	"errors"
	"testing"
)

func TestTextsFor(t *testing.T) {
	for _, tag := range []string{"zh-TW", "zh-Hant-TW", "zh-CN", "zh", "ZH-HK"} {
		if textsFor(tag) != textsZH {
			t.Errorf("%q 應為中文", tag)
		}
	}
	for _, tag := range []string{"en-US", "en-TW", "ja-JP", "", "de-DE"} {
		if textsFor(tag) != textsEN {
			t.Errorf("%q 應為英文", tag)
		}
	}
}

func TestMenuTexts(t *testing.T) {
	for _, c := range []struct {
		got, want texts
	}{
		{textsZH, texts{Style: "樣式", Quit: "結束 blubatt", Charging: "充電中", Full: "已充飽", ReadFailed: "讀取失敗",
			Styles: [3]string{StyleNumber: "只顯示數字", StyleNumberAndBar: "數字加電量條", StyleBattery: "只顯示電池圖形"}}},
		{textsEN, texts{Style: "Style", Quit: "Quit blubatt", Charging: "Charging", Full: "Fully charged", ReadFailed: "Read failed",
			Styles: [3]string{StyleNumber: "Number only", StyleNumberAndBar: "Number and bar", StyleBattery: "Battery graphic only"}}},
	} {
		if c.got != c.want {
			t.Errorf("texts = %+v, want %+v", c.got, c.want)
		}
	}
}

func TestBuildSlotsEnglish(t *testing.T) {
	kb, ms := BuildSlots([]Device{{"MX KEYS S", true, 80, ChargeCharging}, {"M720 Triathlon", true, 100, ChargeFull}}, nil, textsEN)
	if kb.Tip != "MX KEYS S 80% Charging" || ms.Tip != "M720 Triathlon 100% Fully charged" {
		t.Errorf("tip = %q, %q", kb.Tip, ms.Tip)
	}
	if kb, _ = BuildSlots(nil, errors.New("x"), textsEN); kb.Tip != "Read failed" {
		t.Errorf("tip = %q", kb.Tip)
	}
}
