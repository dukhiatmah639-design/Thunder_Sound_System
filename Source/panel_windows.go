package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var names = []string{"Direct", "Wide", "Room", "Crossfeed"}
var slots = []string{"Laptop", "External", "Headphones", "Gaming", "Movie", "Personal 1", "Personal 2", "Personal 3", "Personal 4", "Personal 5", "Personal 6", "Personal 7", "Personal 8"}

func choices(captions []string, checked int) int {
	menu := u("CreatePopupMenu")
	if menu == 0 {
		return -1
	}
	defer u("DestroyMenu", menu)
	for i, s := range captions {
		flag := uintptr(0)
		if i == checked {
			flag = 8
		}
		u("AppendMenuW", menu, flag, uintptr(i+1), str(strings.ReplaceAll(s, "&", "&&")))
	}
	var pt [2]int32
	u("GetCursorPos", addr(&pt))
	return int(u("TrackPopupMenu", menu, 0x102, uintptr(pt[0]), uintptr(pt[1]), 0, h, 0)) - 1
}
func loadDevice() {
	stopDynamic()
	refreshPreampStatus()
	description = ""
	draft = false
	studio = false
	drag = -1
	enabled = false
	fxLabel = ""
	if len(outputs) > 0 {
		virtualOn = headphone(outputs[current])
	}
	gain = [9]int{}
	status = "Choose a preset or adjust the controls. Apply saves this output."
	if len(outputs) == 0 {
		status = "Connect a playback device and refresh."
		return
	}
	data, e := os.ReadFile(config)
	if e != nil {
		status = "Install Equalizer APO and enable your output."
		return
	}
	m, _, e := parseDevices(data)
	if e != nil {
		status = e.Error()
		return
	}
	if g, ok := m[strings.ToLower(outputs[current].id)]; ok {
		enabled = true
		gain = upgradeMix(g)
		virtualOn = gain[6] == 4
		draft = true
		status = "Loaded saved settings for this output."
		if t, ok := savedTune(); ok {
			t.Mix[6] = gain[6]
			if t.Mix == gain {
				description = t.Kind
			}
		}
	}
}
func refresh() {
	id := ""
	if len(outputs) > 0 && current >= 0 && current < len(outputs) {
		id = outputs[current].id
	}
	if !lastLoaded {
		lastLoaded = true
		if saved := loadLastDeviceID(); saved != "" {
			id = saved
		}
	}
	active()
	current = pickDefaultOutputIndex(outputs, id)
	loadDevice()
}
func selectDevice() {
	var options []string
	for _, o := range outputs {
		options = append(options, o.name)
	}
	if len(options) == 0 {
		refresh()
		return
	}
	if i := choices(options, current); i >= 0 {
		current = i
		saveLastDeviceID(outputs[current].id)
		loadDevice()
	}
}
func slot(save bool) {
	i := choices(slots, -1)
	if i < 0 {
		return
	}
	dir, e := os.UserConfigDir()
	if e != nil {
		status = e.Error()
		return
	}
	dir = filepath.Join(dir, "WaveAudio")
	p := filepath.Join(dir, slots[i]+".json")
	if save {
		if exists(p) && u("MessageBoxW", h, str("Replace saved "+slots[i]+" preset?"), str("Thunder"), 0x124) != 6 {
			return
		}
		if e = os.MkdirAll(dir, 0700); e == nil {
			b, _ := json.Marshal(gain)
			e = os.WriteFile(p, b, 0600)
		}
		if e != nil {
			status = e.Error()
			return
		}
		status = "Saved " + slots[i] + " preset. Apply to change playback."
	} else {
		b, e := os.ReadFile(p)
		var vals []int
		if e != nil || json.Unmarshal(b, &vals) != nil || (len(vals) < 7 || len(vals) > 9) {
			status = "Save a preset in this slot first."
			return
		}
		var g [9]int
		copy(g[:], vals)
		if _, e := profile(nil, "{12345678-1234-1234-1234-123456789abc}", g, false); e != nil {
			status = "Invalid preset."
			return
		}
		gain = upgradeMix(g)
		virtualOn = gain[6] == 4
		draft = true
		description = ""
		status = fmt.Sprintf("%s preset loaded. Apply to update this device.", slots[i])
	}
}
