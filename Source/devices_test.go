package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestIndependentOutputs(t *testing.T) {
	orig := []byte("\ufeffInclude: peace.txt\r\nDevice: all\r\n# existing")
	a := "{12345678-1234-1234-1234-123456789abc}"
	b := "{22345678-1234-1234-1234-123456789abc}"
	c := "{32345678-1234-1234-1234-123456789abc}"
	first := [9]int{1, 1, 2, -2, 0, 0}
	second := [9]int{-1, 1, -3, 0, 3, 1}
	v, e := profile(orig, a, first, false)
	if e != nil {
		t.Fatal(e)
	}
	v, e = updateDevices(v, []string{b, c}, second, false)
	if e != nil {
		t.Fatal(e)
	}
	m, tail, e := parseDevices(v)
	if e != nil || len(m) != 3 || m[a] != first || m[b] != second || m[c] != second || !bytes.Equal(tail, orig[3:]) {
		t.Fatal(m, e)
	}
	v, e = updateDevices(v, []string{strings.ToUpper(b)}, first, false)
	if e != nil {
		t.Fatal(e)
	}
	v, e = updateDevices(v, []string{a}, first, true)
	if e != nil {
		t.Fatal(e)
	}
	m, _, e = parseDevices(v)
	if e != nil || len(m) != 2 || m[b] != first || m[c] != second {
		t.Fatal(m, e)
	}
	if _, _, err := parseDevices(bytes.Replace(v, []byte("Preamp:"), []byte("Edited:"), 1)); err == nil {
		t.Fatal("accepted edited config")
	}
	v, e = updateDevices(v, []string{b, c}, first, true)
	if e != nil || !bytes.Equal(v, orig) {
		t.Fatal(e)
	}
}
func TestSpatial(t *testing.T) {
	id := "{12345678-1234-1234-1234-123456789abc}"
	for n := range modes {
		g := [9]int{1, -1, 0, -2, 0, 0, n}
		cfg, e := updateDevices(nil, []string{id}, g, false)
		m, _, err := parseDevices(cfg)
		if e != nil || err != nil || m[id] != g {
			t.Fatal(n, e, err)
		}
	}
}
func TestLevel(t *testing.T) {
	id := "{12345678-1234-1234-1234-123456789abc}"
	for i := range levels {
		g := [9]int{0, -2, 0, 0, 1, 0, 0, i}
		original := []byte("Preamp: -6 dB\n")
		data, e := updateDevices(original, []string{id}, g, false)
		m, tail, e2 := parseDevices(data)
		if e != nil || e2 != nil || m[id] != g || !negative.Match(tail) {
			t.Fatal(e, e2, string(data))
		}
		if (i != 0 && i < 6 || i >= 9) != bytes.Contains(data, []byte("VSTPlugin: Library")) {
			t.Fatal(i)
		}
	}
}
