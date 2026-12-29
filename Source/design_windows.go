package main

import (
	"math"
	"os"
	"path/filepath"
)

var enabled bool
var fxLabel string
var drag = -1

var levelNames = []string{"Off", "Gentle", "Full", "Balanced", "Detailed", "Warm", "IEM Balanced", "IEM Detailed", "IEM Warm", "Game 1.2", "Movie 1.2", "Music 1.2", "Voice 1.2", "Auto 1.2", "Game 2.0", "Movie 2.0", "Music 2.0", "Voice 2.0", "Auto 2.0", "IEM 2.0", "Game", "Movie", "Music", "Voice", "Auto", "IEM", "Speaker Lift", "IEM Punch", "IEM Gentle"}

func rounded(x, y, w, z, r, col int) {
	br := d("CreateSolidBrush", rgb(col))
	old := d("SelectObject", dc, br)
	pen := d("SelectObject", dc, d("GetStockObject", 8))
	d("RoundRect", dc, uintptr(x), uintptr(y), uintptr(x+w+1), uintptr(y+z+1), uintptr(r), uintptr(r))
	d("SelectObject", dc, pen)
	d("SelectObject", dc, old)
	d("DeleteObject", br)
}
func click(x, y, w, z int, f func()) { items = append(items, hit{x, y, w, z, f}) }
func control(x, y, w int, s string, accent bool, f func()) {
	col, fg := panel, white
	if accent {
		col, fg = mint, bg
	}
	rounded(x, y, w, 38, 12, col)
	label(x+4, y+7, w-8, 15, 600, fg, s, true)
	click(x, y, w, 38, f)
}
func adjust(y int) {
	val := int(math.Round(float64(314-y) / 11))
	if val > 6 {
		val = 6
	}
	if val < -6 {
		val = -6
	}
	if studio {
		if graphDrag {
			val = int(math.Round(float64(231-y) / 10))
		} else {
			val = int(math.Round(float64(385-y) / 6))
		}
		if val > 6 {
			val = 6
		}
		if val < -6 {
			val = -6
		}
		gain[8] = 6
	}
	gain[drag] = val
	dirty()
	u("InvalidateRect", h, 0, 0)
}
func openSetupGuide() {
	exe, err := os.Executable()
	if err == nil {
		guidePath := filepath.Join(filepath.Dir(exe), "SETUP_GUIDE.txt")
		if exists(guidePath) {
			open(guidePath)
			status = "Opened SETUP_GUIDE.txt."
			return
		}
	}
	u("MessageBoxW", h, str("THUNDER 2.4 | QUICK SETUP GUIDE\n\n1. Select the same playback device in Windows and Thunder.\n2. Settings > Device Selector: check only your output.\n3. Disable Windows Sonic or other spatial sound / EQ apps.\n4. Start at low volume before pressing Apply mix.\n\nDEVICE SETTINGS:\n- IEM: IEM tab + Virtual Stereo ON (Dynamic: Punch/Gentle)\n- Earbuds: IEM or Music + Virtual Stereo ON (use Stereo, not Hands-Free)\n- Earphones: IEM tab + Virtual Stereo ON\n- Soundbar: Movie or Auto + Virtual Stereo OFF\n- Speakers: Auto or Movie + Virtual Stereo OFF\n\nPlace SETUP_GUIDE.txt beside Thunder.exe for the full guide."), str("Thunder | Setup Guide"), 64)
}
func setupMenu() {
	switch choices([]string{"Setup Guide (IEM / Earbuds / Soundbar / Speakers)", "Fix negative preamp (restore volume)", "Device Selector", "Windows output", "Refresh", "Save preset", "Load preset", "Check components", "Setup report", "Download Equalizer APO", "Optional: 60s EQ scan", "Load last Dynamic scan", "Classic Dynamic", "IEM EQ and playback check", "Detailed speaker mix"}, -1) {
	case 0:
		openSetupGuide()
	case 1:
		checkPreamp()
	case 2:
		openSelector()
	case 3:
		open("ms-settings:sound")
	case 4:
		refresh()
	case 5:
		slot(true)
	case 6:
		slot(false)
	case 7:
		startAuto()
	case 8:
		showSetup()
	case 9:
		getEQ()
	case 10:
		startDynamic()
	case 11:
		if t, ok := savedTune(); ok {
			gain = t.Mix
			virtualOn = gain[6] == 4
			description = t.Kind
			dirty()
		} else {
			u("MessageBoxW", h, str("Run Optional: 60s EQ scan on this output first."), str("Thunder"), 64)
		}
	case 12:
		applyChoice(choosePreset(1))
	case 13:
		earMenu()
	case 14:
		applyChoice([9]int{7: 4, 8: 6})
	}
}
func earMenu() {
	if i := choices([]string{"Punch | bass + presence", "Focus | clear vocals", "Warm | smooth highs", "Check EQ | reduce by 6 dB", "Flat | reset EQ", "XML Balanced", "XML Detailed", "XML Warm", "Thunder 2 • IEM", "Open Device Selector", "Windows output"}, -1); i >= 0 {
		if i == 9 {
			openSelector()
			return
		}
		if i == 10 {
			open("ms-settings:sound")
			return
		}
		if len(outputs) == 0 || !outputs[current].active {
			status = "Connect and select a playback device."
			return
		}
		if i == 8 {
			setLevel(&gain, 25)
		} else if i >= 5 {
			setLevel(&gain, i+1)
		} else {
			gain = earMixes[i]
		}
		applyChoice(gain)
		status = "IEM preset selected. Apply mix to hear it."
	}
}
func paint() {
	items = nil
	box(-marginX-3, -marginY-3, 886+2*marginX, 576+2*marginY, bg)
	if autoRunning {
		label(50, 124, 780, 34, 500, white, "Thunder", true)
		label(50, 208, 780, 22, 500, mint, "Checking audio components…", true)
		label(50, 266, 780, 16, 400, white, "Missing components will install automatically. Allow Windows prompts.", true)
		label(50, 305, 780, 16, 400, muted, "In Equalizer APO, keep the default folder and select your playback device.", true)
		label(50, 380, 780, 14, 400, muted, "If needed, use the browser download prompt. Your mix stays unchanged.", true)
		return
	}
	if listening != nil {
		drawAnalysis()
		return
	}
	ready := eqPresent()
	header()
	if idle() {
		home()
		return
	}
	if studio {
		drawStudio()
	} else {
		drawProfiles()
	}
	box(34, 440, 812, 1, 0x303235)
	title := "Ready to apply"
	if enabled {
		title = "Mix saved for this output"
	}
	if !ready {
		title = "Set up Thunder"
	}
	if studio {
		title = "Personal Workspace"
	}
	label(42, 451, 512, 21, 400, white, title, false)
	if preampWarn != "" {
		label(42, 486, 534, 14, 600, mint, "⚠ "+preampWarn+" in config.txt is lowering volume  ·  Click to fix", false)
		click(40, 482, 536, 26, checkPreamp)
	} else {
		label(42, 486, 534, 14, 400, muted, status, false)
	}
	control(581, 475, 112, "Refresh", false, refresh)
	action := "Apply mix"
	if !ready {
		action = "Auto setup"
	}
	control(704, 475, 139, action, true, func() {
		if !ready {
			startAuto()
		} else {
			save(false, false)
		}
	})
	if studio {
		label(280, 535+marginY, 320, 13, 400, muted, "Apply mix to hear your adjustments.", true)
	}
}
