package main

import (
	"errors"
	"testing"
)

func TestBuildSlots(t *testing.T) {
	cases := []struct {
		name   string
		devs   []Device
		err    error
		kb, ms Slot
	}{
		{"單台鍵盤", []Device{{"MX KEYS S", true, 80}}, nil,
			Slot{Visible: true, Text: "80", Tip: "MX KEYS S 80%"}, Slot{}},
		{"兩台同類取低者", []Device{{"MX KEYS S", true, 80}, {"Keyboard K850", true, 45}}, nil,
			Slot{Visible: true, Text: "45", Tip: "Keyboard K850 45%"}, Slot{}},
		{"未連線隱藏", []Device{{"MX KEYS S", false, 80}, {"M720 Triathlon", false, 50}}, nil, Slot{}, Slot{}},
		{"讀取失敗", []Device{{"MX KEYS S", true, 80}}, errors.New("x"),
			Slot{Visible: true, Text: "?", Unknown: true, Tip: "讀取失敗"}, Slot{}},
		{"電量 -1", []Device{{"MX KEYS S", true, -1}}, nil,
			Slot{Visible: true, Text: "?", Unknown: true, Tip: "MX KEYS S"}, Slot{}},
		{"有效者優先於 -1", []Device{{"MX KEYS S", true, -1}, {"K380", true, 60}}, nil,
			Slot{Visible: true, Text: "60", Tip: "K380 60%"}, Slot{}},
		{"100 顯示 F", []Device{{"MX Anywhere3SB", true, 100}}, nil,
			Slot{}, Slot{Visible: true, Text: "F", Tip: "MX Anywhere3SB 100%"}},
		{"20 為低電量", []Device{{"MX KEYS S", true, 20}}, nil,
			Slot{Visible: true, Text: "20", Low: true, Tip: "MX KEYS S 20%"}, Slot{}},
		{"21 非低電量", []Device{{"MX KEYS S", true, 21}}, nil,
			Slot{Visible: true, Text: "21", Tip: "MX KEYS S 21%"}, Slot{}},
		{"鍵盤與滑鼠並存、忽略其他", []Device{{"MX KEYS S", true, 70}, {"Microsoft Arc Mouse", true, 5}, {"AirPods", true, 1}}, nil,
			Slot{Visible: true, Text: "70", Tip: "MX KEYS S 70%"},
			Slot{Visible: true, Text: "5", Low: true, Tip: "Microsoft Arc Mouse 5%"}},
		{"空清單", nil, nil, Slot{}, Slot{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			kb, ms := BuildSlots(c.devs, c.err)
			if kb != c.kb {
				t.Errorf("kb = %+v, want %+v", kb, c.kb)
			}
			if ms != c.ms {
				t.Errorf("ms = %+v, want %+v", ms, c.ms)
			}
		})
	}
}
