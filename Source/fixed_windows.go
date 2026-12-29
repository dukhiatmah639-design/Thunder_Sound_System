package main

import "fmt"

func applyChoice(v [9]int) {
	if virtualOn {
		v[6] = 4
	}
	gain = v
	description = ""
	studio = false
	dirty()
}
func pick(i int) {
	if !connected() {
		selectDevice()
		return
	}
	switch i {
	case 1:
		level := 26
		if headphone(outputs[current]) || virtualOn {
			level = 27
		}
		applyChoice([9]int{7: level, 8: 2})
		status = "Live Dynamic ready. Adapts continuously during playback — click Apply mix."
	case 5:
		initial = gain
		studio = true
		draft = true
	case 6:
		applyChoice([9]int{7: 24, 8: 6})
	case 7:
		virtualOn = true
		applyChoice([9]int{7: 25, 8: 6})
	default:
		applyChoice(choosePreset(i))
	}
}
func drawProfiles() {
	tab := selectedTab(gain)
	if gain[8] == 6 {
		tab = 5
		if gain[7] == 24 || gain[7] == 18 || gain[7] == 13 {
			tab = 6
		}
		if gain[7] == 25 || gain[7] == 19 {
			tab = 7
		}
	}
	x := 42
	for i, t := range []string{"Game", "Dynamic", "Movie", "Music", "Voice", "Personalize", "Auto", "IEM"} {
		width := []int{88, 115, 91, 91, 89, 139, 80, 72}[i]
		col := muted
		if i == tab {
			col = white
			rounded(x, 143, width-36, 3, 3, mint)
		}
		label(x, 101, width, 18, 500, col, t, false)
		click(x-4, 98, width, 49, func() { pick(i) })
		x += width
	}
	box(36, 150, 808, 1, 0x303235)
	name := levelNames[gain[7]]
	title := name
	line := "Your previous mix is preserved. Select a tab to use its built-in tuning."
	vals := [3]string{name, "Preset", "Original"}
	switch gain[7] {
	case 26, 27, 28:
		line = "Soft passages get more gain. Loud peaks reduce the boost."
		vals = [3]string{"Adaptive bass", "Peak limited", "Original"}
	case 20:
		line = "Shooter tuning with clear directional cues and fast attacks."
		vals = [3]string{"Shooter", "Adaptive", "Wide"}
	case 21:
		line = "Brings dialogue forward and evens out loud scenes."
		vals = [3]string{"Dialogue", "Full", "Wide"}
	case 22:
		line = "Balances the 20 EQ bands with gentle leveling."
		vals = [3]string{"Balanced", "Gentle", "Original"}
	case 23:
		line = "Focuses on central speech and reduces low rumble."
		vals = [3]string{"Speech", "Off", "Focused"}
	case 24:
		line = "Adapts to voice-like sound, stereo width and sudden peaks."
		vals = [3]string{"Balanced", "Adaptive", "Adaptive"}
	case 25:
		line = "Bass harmonics, vocal presence and adaptive leveling for in-ear listening."
		vals = [3]string{"IEM Pro", "Adaptive", "Wide"}
	case 4:
		line = "Detailed speaker curve with the original Lift processor."
		vals = [3]string{"Detailed", "Lift", "Original"}
	case 2:
		line = "Original full leveler with no extra EQ."
		vals = [3]string{"Flat", "Full", "Original"}
	}
	if gain[8] == 2 {
		title = "Dynamic   /   " + name
		if gain[7] == 2 {
			title = "Dynamic   /   Classic"
		}
		if description != "" {
			title = "Dynamic   /   " + description
			line = fmt.Sprintf("Your EQ at 75, 250, 1k, 3k and 9k Hz     %+d    %+d    %+d    %+d    %+d dB", gain[1], gain[2], gain[3], gain[4], gain[5])
			vals[0] = name
		}
	}
	if gain[7] >= 26 && gain[7] <= 28 {
		bass := "165 Hz"
		lift := "8.46"
		if gain[7] == 27 {
			bass = "78 Hz"
			lift = "5.80"
		} else if gain[7] == 28 {
			bass = "92 Hz"
			lift = "1.44"
		}
		line = "Adaptive bass at " + bass + "   /   Up to +" + lift + " dB of automatic gain   /   4× peak detection"
		vals[0] = "Bass control"
		vals[1] = "Adaptive"
	}
	if gain[6] == 4 {
		vals[2] = "Virtual"
	} else if gain[6] > 0 && gain[6] < len(names) {
		vals[2] = names[gain[6]]
	}
	label(42, 171, 535, 32, 500, white, title, false)
	label(42, 227, 800, 17, 400, muted, line, false)
	toggle := "Virtual Stereo   Off"
	if gain[6] == 4 {
		toggle = "Virtual Stereo   On"
	}
	control(635, 174, 204, toggle, gain[6] == 4, func() {
		virtualOn = gain[6] != 4
		if gain[7] == 26 && virtualOn {
			gain[7] = 27
		}
		if virtualOn {
			gain[6] = 4
		} else {
			gain[6] = 0
		}
		dirty()
	})
	for i, key := range []string{"EQ profile", "Volume leveling", "Stereo field"} {
		x := 43 + i*269
		if i > 0 {
			box(x-21, 301, 1, 71, 0x343434)
		}
		label(x, 291, 235, 15, 400, muted, key, false)
		label(x, 322, 232, 25, 500, white, vals[i], false)
	}
	if gain[7] == 27 || gain[7] == 28 {
		control(42, 380, 140, "Punch", gain[7] == 27, func() { gain[7] = 27; dirty() })
		control(192, 380, 140, "Gentle", gain[7] == 28, func() { gain[7] = 28; dirty() })
		label(355, 392, 480, 14, 400, muted, "Adapts live as you play — no wait needed. Apply mix to activate.", false)
		return
	}
	label(42, 392, 780, 14, 400, muted, "Built-in profiles include EQ and volume. Dynamic adapts live during playback with no waiting.", false)
}
