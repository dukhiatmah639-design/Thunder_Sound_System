package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestEngineUpgrade(t *testing.T) {
	id := "{12345678-1234-1234-1234-123456789abc}"
	other := "{12345678-1234-1234-1234-123456789def}"
	for i := 14; i <= 28; i++ {
		var g [9]int
		setLevel(&g, i)
		name := pluginNames[pluginIndex(i)]
		if !strings.Contains(levels[i], name) || strings.Count(levels[i], "VSTPlugin:") != 1 || !strings.HasPrefix(name, "Thunder2") {
			t.Fatal(i)
		}
		buf, e := os.ReadFile("dsp/" + name)
		if e != nil || !bytes.Contains(buf, []byte("VSTPluginMain")) {
			t.Fatal(name, e)
		}
		for old := 0; old < 26; old++ {
			orig, e := updateDevices([]byte("Preamp: -1 dB\n"), []string{other}, [9]int{7: old}, false)
			if e != nil {
				t.Fatal(e)
			}
			cfg, e := updateDevices(orig, []string{id}, g, false)
			if e != nil {
				t.Fatal(e)
			}
			m, _, e := parseDevices(cfg)
			if e != nil || m[id] != g || m[other][7] != old {
				t.Fatal(e, m)
			}
			restored, e := updateDevices(cfg, []string{id}, g, true)
			if e != nil || !bytes.Equal(restored, orig) {
				t.Fatal(e)
			}
		}
	}
}
