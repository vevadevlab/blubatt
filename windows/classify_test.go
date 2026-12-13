package main

import "testing"

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		want Kind
	}{
		{"MX KEYS S", KindKeyboard},
		{"Keyboard K850", KindKeyboard},
		{"K380", KindKeyboard},
		{"MX Anywhere3SB", KindMouse},
		{"M720 Triathlon", KindMouse},
		{"Microsoft Arc Mouse", KindMouse},
		{"MX Master 3", KindMouse},
		{"Microsoft Bluetooth Keyboard", KindKeyboard},
		{"AirPods", KindOther},
		{"", KindOther},
		{"Kindle", KindOther},
	}
	for _, c := range cases {
		if got := Classify(c.name); got != c.want {
			t.Errorf("Classify(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}
