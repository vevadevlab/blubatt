package main

import "testing"

func TestParseBattery(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want int
	}{
		{"uint8 80", uint8(80), 80},
		{"uint8 0", uint8(0), 0},
		{"uint8 100", uint8(100), 100},
		{"uint8 101", uint8(101), -1},
		{"uint8 255", uint8(255), -1},
		{"int 50", 50, 50},
		{"int -1", -1, -1},
		{"int 101", 101, -1},
		{"bytes 1", []byte{73}, 73},
		{"bytes empty", []byte{}, -1},
		{"bytes 2", []byte{1, 2}, -1},
		{"bytes 200", []byte{200}, -1},
		{"nil", nil, -1},
		{"string", "80", -1},
	}
	for _, c := range cases {
		if got := parseBattery(c.in); got != c.want {
			t.Errorf("%s: got %d want %d", c.name, got, c.want)
		}
	}
}

func TestParseBool(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want bool
	}{
		{"bool true", true, true},
		{"bool false", false, false},
		{"uint8 0", uint8(0), false},
		{"uint8 1", uint8(1), true},
		{"uint8 0xFF", uint8(0xFF), true},
		{"bytes 0xFF", []byte{0xFF}, true},
		{"bytes 0", []byte{0}, false},
		{"bytes empty", []byte{}, false},
		{"int 0", 0, false},
		{"int 2", 2, true},
		{"nil", nil, false},
		{"string", "x", false},
	}
	for _, c := range cases {
		if got := parseBool(c.in); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestDevpropGUIDs(t *testing.T) {
	cases := []struct {
		name string
		key  devpropKey
		guid string
		pid  uint32
	}{
		{"battery", propBattery, "{104EA319-6EE2-4701-BD47-8DDBF425BBE5}", 2},
		{"connected", propConnected, "{83DA6326-97A6-4088-9453-A1923F573B29}", 15},
		{"name", propName, "{A45C254E-DF1C-4EFD-8020-67D146A850E0}", 14},
	}
	for _, c := range cases {
		if got := c.key.guidString(); got != c.guid {
			t.Errorf("%s: GUID %s want %s", c.name, got, c.guid)
		}
		if c.key.PID != c.pid {
			t.Errorf("%s: PID %d want %d", c.name, c.key.PID, c.pid)
		}
	}
}
