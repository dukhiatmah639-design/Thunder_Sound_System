package main

import (
	"bytes"
	"testing"
)

func TestEar(t *testing.T) {
	a := "{11111111-1111-1111-1111-111111111111}"
	b := "{22222222-2222-2222-2222-222222222222}"
	if usbIndex([]output{{"AB13X", b, false}, {"ab13x USB Audio", a, true}}) != 1 {
		t.Fatal()
	}
	for n := 3; n <= 5; n++ {
		orig, _ := updateDevices([]byte("Preamp: 0 dB"), []string{a}, [9]int{7: n, 8: 2}, false)
		for _, g := range earMixes {
			d, e := updateDevices(orig, []string{b}, g, false)
			m, _, err := parseDevices(d)
			if e != nil || err != nil || m[b] != g || m[a][7] != n || g[7] != 0 || g[0] > 0 {
				t.Fatal(n, e, err)
			}
			r, e := updateDevices(d, []string{b}, g, true)
			if e != nil || !bytes.Equal(r, orig) {
				t.Fatal(n)
			}
		}
	}
}
