package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var virtualOn bool
var description string

func tunePath() string {
	if !connected() || !guid.MatchString(outputs[current].id) {
		return ""
	}
	dir, e := os.UserConfigDir()
	if e != nil {
		return ""
	}
	return filepath.Join(dir, "Thunder", "Dynamic", strings.ToLower(outputs[current].id)+".json")
}
func savedTune() (t tuneResult, ok bool) {
	b, e := os.ReadFile(tunePath())
	if e != nil || json.Unmarshal(b, &t) != nil || t.Mix[8] != 2 || t.Seconds < 5 {
		return t, false
	}
	_, e = profile(nil, outputs[current].id, t.Mix, false)
	return t, e == nil
}
func storeTune(t tuneResult) bool {
	p := tunePath()
	if p == "" || os.MkdirAll(filepath.Dir(p), 0700) != nil {
		return false
	}
	b, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return false
	}
	f, err := os.CreateTemp(filepath.Dir(p), "mix-*.tmp")
	if err != nil {
		return false
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	ce := f.Close()
	return err == nil && ce == nil && os.Rename(f.Name(), p) == nil
}
func stopDynamic() {
	if listening != nil {
		listening.stop()
		listening = nil
		u("KillTimer", h, 2)
	}
}
func startDynamic() {
	stopDynamic()
	if !connected() {
		selectDevice()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	j := &job{stop: cancel, id: outputs[current].id, ch: make(chan update, 66)}
	listening = j
	if u("SetTimer", h, 2, 200, 0) == 0 {
		stopDynamic()
		status = "Unable to start playback timer."
		return
	}
	go observe(ctx, j.id, headphone(outputs[current]) || virtualOn, virtualOn, j.ch)
}
func pollDynamic() {
	j := listening
	if j == nil {
		return
	}
	for {
		select {
		case p := <-j.ch:
			j.latest = p
			u("InvalidateRect", h, 0, 0)
			if !p.done {
				continue
			}
			stopDynamic()
			if !connected() || outputs[current].id != j.id {
				return
			}
			if p.err != "" {
				u("MessageBoxW", h, str(p.err+"\nYour current mix is unchanged."), str("Thunder | Dynamic"), 48)
				return
			}
			t := p.result
			gain = t.Mix
			description = t.Kind
			draft = true
			studio = false
			status = "Adaptive bass and volume ready. Apply mix to listen."
			if storeTune(t) {
				status = fmt.Sprintf("Saved for this output using %d s of sound. Apply mix to listen.", t.Seconds)
			}
			return
		default:
			return
		}
	}
}
func drawAnalysis() {
	j := listening
	p := j.latest
	label(55, 56, 700, 16, 600, mint, "THUNDER    /    DYNAMIC", false)
	label(54, 112, 760, 36, 400, white, "Tuning volume and bass", false)
	label(56, 167, 760, 17, 400, muted, outputs[current].name, false)
	label(56, 234, 440, 17, 500, white, "Playback analysis", false)
	label(690, 230, 146, 20, 500, mint, fmt.Sprintf("%02d / 60 s", p.elapsed), true)
	rounded(56, 274, 768, 7, 7, panel)
	if p.elapsed > 0 {
		rounded(56, 274, 768*p.elapsed/60, 7, 7, mint)
	}
	msg := "Play audio on this output. All apps on it are included."
	if p.active > 0 {
		msg = fmt.Sprintf("%d seconds of audio detected. Keep playing until the scan ends.", p.active)
	}
	label(56, 312, 780, 17, 400, white, msg, false)
	label(56, 351, 780, 15, 400, muted, "No microphone. No audio recording saved. Only mix settings stay on this PC.", false)
	label(56, 380, 780, 15, 400, muted, "After Apply mix, gain and bass adapt continuously during playback.", false)
	control(56, 454, 142, "Cancel", false, func() { stopDynamic(); status = "Analysis cancelled. Current mix unchanged." })
	control(218, 454, 155, "Restart scan", false, startDynamic)
}
