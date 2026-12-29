package main

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed dsp/*.dll
var modules embed.FS

func installLevel(index int) error {
	if !strings.EqualFold(filepath.Join(base, "VSTPlugins"), pluginFolder) {
		return fmt.Errorf("Leveling requires the default C: Equalizer APO installation.")
	}
	if index < 1 || index >= len(pluginNames) {
		return fmt.Errorf("Invalid processor")
	}
	name := pluginNames[index]
	data, e := modules.ReadFile("dsp/" + name)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(pluginFolder, 0755); e != nil {
		return e
	}
	path := filepath.Join(pluginFolder, name)
	if old, e := os.ReadFile(path); e == nil {
		if bytes.Equal(data, old) {
			return nil
		}
		return fmt.Errorf("Another file already exists at %s. No changes made.", path)
	}
	file, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		return fmt.Errorf("Could not install audio plug-in. Check folder permissions. %v", e)
	}
	_, e = file.Write(data)
	ce := file.Close()
	if e != nil || ce != nil {
		os.Remove(path)
		return fmt.Errorf("Plug-in write failed.")
	}
	return nil
}
func checkPreamp() {
	raw, e := os.ReadFile(config)
	msg := "Could not read the Equalizer APO configuration."
	if e == nil {
		_, tail, err := parseDevices(raw)
		if err != nil {
			msg = err.Error()
		} else {
			hits := negative.FindAllString(string(tail), 5)
			msg = "No explicit negative preamp found outside Wave in config.txt. Includes and other effects are not checked."
			if len(hits) > 0 {
				msg = "Other preamps in config.txt may reduce volume:\n\n" + strings.Join(hits, "\n") + "\n\nCheck their device scope in Configuration Editor. Wave leaves these untouched. A negative preamp may be necessary for EQ headroom."
			}
		}
	}
	u("MessageBoxW", h, str(msg), str("Other playback gain settings"), 64)
}
