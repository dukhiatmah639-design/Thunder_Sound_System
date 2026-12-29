package main

import (
	"strings"
	"testing"
)

func TestXMLSpeaker(t *testing.T) {
	seen := map[string]bool{}
	id := "{9d555a3a-299f-4140-86cb-342da0616fe5}"
	original := []byte("Preamp: 0 dB\r\n")
	for n := 3; n < 6; n++ {
		v := [9]int{5, 4, 0, 0, 2, 0, 1, 2, 3}
		setLevel(&v, n)
		x := xmlCurve(n - 3)
		if seen[x] || strings.Count(x, "; ") != 19 || v[0] != 0 || v[6] != 0 {
			t.Fatal(n)
		}
		seen[x] = true
		data, e := updateDevices(original, []string{id}, v, false)
		if e != nil || !strings.Contains(string(data), x+"VSTPlugin: Library") || !strings.Contains(string(data), "WaveLevel3Lift.dll") {
			t.Fatal(n, e)
		}
		back, e := updateDevices(data, []string{id}, v, true)
		if e != nil || string(back) != string(original) {
			t.Fatal(n, e)
		}
	}
}
