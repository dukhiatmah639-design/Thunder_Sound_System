package main

import (
	"strings"
	"testing"
)

func TestProfileWiring(t *testing.T) {
	for i, g := range oldPresets {
		v := g
		v[8] = i + 1
		cfg, e := profile(nil, "{12345678-1234-1234-1234-123456789abc}", v, false)
		_, r, ok := readMix(cfg)
		if !ok || e != nil || v != r {
			t.Fatal(i)
		}
	}
	if choosePreset(1) != ([9]int{7: 2, 8: 2}) {
		t.Fatal("Dynamic changed")
	}
	for i := 9; i <= 13; i++ {
		if !strings.Contains(levelLine(i), pluginNames[pluginIndex(i)]) {
			t.Fatal(i)
		}
	}
}
