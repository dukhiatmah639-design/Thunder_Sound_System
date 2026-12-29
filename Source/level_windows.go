package main

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var preampWarn string

func refreshPreampStatus() {
	preampWarn = ""
	raw, e := os.ReadFile(config)
	if e != nil {
		return
	}
	hits, err := findNegativePreamps(raw)
	if err == nil && len(hits) > 0 {
		preampWarn = hits[0]
	}
}
func fixPreampNow() bool {
	orig, e := os.ReadFile(config)
	if e != nil {
		u("MessageBoxW", h, str("Could not read config.txt: "+e.Error()), str("Thunder | Preamp Fix"), 48)
		return false
	}
	updated, changed, err := neutralizeNegativePreamps(orig)
	if err != nil {
		u("MessageBoxW", h, str(err.Error()), str("Thunder | Preamp Fix"), 48)
		return false
	}
	if changed == 0 {
		preampWarn = ""
		status = "No negative preamp found in config.txt."
		return false
	}
	temp, e := os.CreateTemp(filepath.Dir(config), "Wave-*.tmp")
	if e != nil {
		u("MessageBoxW", h, str("Cannot write config.txt. Close Thunder and use Run as administrator.\n\n"+e.Error()), str("Thunder | Preamp Fix"), 48)
		return false
	}
	defer os.Remove(temp.Name())
	if _, e = temp.Write(updated); e != nil {
		temp.Close()
		u("MessageBoxW", h, str(e.Error()), str("Thunder | Preamp Fix"), 48)
		return false
	}
	if e = temp.Close(); e != nil {
		u("MessageBoxW", h, str(e.Error()), str("Thunder | Preamp Fix"), 48)
		return false
	}
	backup := config + ".wave-" + time.Now().Format("20060102-150405.000000") + ".bak"
	if e = os.WriteFile(backup, orig, 0600); e != nil {
		u("MessageBoxW", h, str("Backup failed. No changes made.\n\n"+e.Error()), str("Thunder | Preamp Fix"), 48)
		return false
	}
	pruneBackups(config, 10)
	now, e := os.ReadFile(config)
	if e != nil || !bytes.Equal(now, orig) {
		u("MessageBoxW", h, str("config.txt changed while saving. Try again."), str("Thunder | Preamp Fix"), 48)
		return false
	}
	if e = os.Rename(temp.Name(), config); e != nil {
		u("MessageBoxW", h, str(e.Error()), str("Thunder | Preamp Fix"), 48)
		return false
	}
	refreshPreampStatus()
	status = fmt.Sprintf("Fixed %d negative preamp line(s) to 0 dB (backup saved). Volume restored!", changed)
	return true
}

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
	if e != nil {
		u("MessageBoxW", h, str("Could not read the Equalizer APO configuration."), str("Thunder | Volume check"), 64)
		return
	}
	hits, err := findNegativePreamps(raw)
	if err != nil {
		u("MessageBoxW", h, str(err.Error()), str("Thunder | Volume check"), 48)
		return
	}
	if len(hits) == 0 {
		preampWarn = ""
		u("MessageBoxW", h, str("No negative preamp found outside Thunder in config.txt.\n\nNote: If your laptop still sounds quieter after installing Equalizer APO, open Device Selector and try changing the install mode (SFX/EFX) or check OEM enhancements."), str("Thunder | Volume check"), 64)
		return
	}
	shown := hits
	if len(shown) > 5 {
		shown = shown[:5]
	}
	prompt := "Equalizer APO is reducing your system volume with:\n\n" + strings.Join(shown, "\n") + "\n\nChange to 0 dB now? (A backup of config.txt will be saved first.)\n\nThunder already includes its own peak limiters."
	if u("MessageBoxW", h, str(prompt), str("Thunder | Restore full volume?"), 0x24) == 6 {
		fixPreampNow()
	}
}
