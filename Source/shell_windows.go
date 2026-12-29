package main

import "strings"

var draft bool
var marginX, marginY int
var zoom = 1000

func pointer(b uintptr) (int, int) {
	return int(int16(b&65535))*1000/zoom - marginX, int(int16(b>>16))*1000/zoom - marginY
}
func connected() bool { return len(outputs) > 0 && outputs[current].active }
func idle() bool      { return !connected() || (!enabled && !draft && !studio) }
func openPower() {
	if !connected() {
		selectDevice()
		return
	}
	if !eqPresent() {
		startAuto()
		return
	}
	if !enabled && gain == ([9]int{}) {
		draft = true
		pick(6)
		return
	}
	save(enabled, false)
}
func icon(x, y int, glyph string, act func()) {
	font := d("CreateFontW", ^uintptr(18), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, str("Segoe MDL2 Assets"))
	old := d("SelectObject", dc, font)
	d("SetTextColor", dc, rgb(muted))
	d("SetBkMode", dc, 1)
	r := rect{int32(x), int32(y), int32(x + 36), int32(y + 38)}
	u("DrawTextW", dc, str(glyph), 0xffffffff, addr(&r), 0x25)
	d("SelectObject", dc, old)
	d("DeleteObject", font)
	click(x, y, 36, 38, act)
}
func header() {
	x, y := 20-marginX, 16-marginY
	activeOn := enabled && connected()
	c := 0x626468
	titleCol := 0x8e9094
	badgeCol := 0x5c5e62
	if activeOn {
		c = mint
		titleCol = white
		badgeCol = mint
	} else if connected() {
		c = 0x929397
		titleCol = white
		badgeCol = muted
	}
	for j := 0; j < 3; j++ {
		rounded(x+j*2, y+j*2, 44-j*4, 44-j*4, 44-j*4, []int{0x222222, 0x353535, bg}[j])
	}
	rounded(x+13, y+14, 18, 18, 18, c)
	rounded(x+15, y+16, 14, 14, 14, bg)
	box(x+18, y+12, 8, 7, bg)
	rounded(x+21, y+11, 2, 11, 2, c)
	click(x-4, y-4, 52, 52, openPower)
	label(x+58, y+2, 340, 26, 400, titleCol, "Thunder Audio", false)
	label(x+238, y+12, 98, 12, 600, badgeCol, "2.5", false)
	right := 880 + marginX - 15
	device := "No output"
	if len(outputs) > 0 {
		device = strings.Split(outputs[current].name, "  /  ")[0]
	}
	label(right-420, y+10, 239, 13, 400, 0x707276, device, false)
	icon(right-180, y+3, "\ue70d", selectDevice)
	click(right-420, y, 238, 44, selectDevice)
	icon(right-136, y+3, "\ue767", func() { open("ms-settings:sound") })
	icon(right-92, y+3, "\ue713", setupMenu)
	icon(right-48, y+3, "\ue946", func() {
		u("MessageBoxW", h, str("Select the same output in Windows and Thunder. Enable it in Device Selector under Settings.\n\nChoose Auto to try the four-band engine. Dynamic analyses one minute of playback. Use Personalize to edit EQ. Apply mix saves to this output. Power removes the saved mix.\n\nThe interface reports saved configuration. Verify playback with the IEM -6 dB check."), str("Thunder 2.4  |  Audio settings"), 64)
	})
	label(16-marginX, 535+marginY, 150, 12, 400, 0x5c5e62, "Professionally tuned for", false)
	label(162-marginX, 530+marginY, 120, 18, 400, 0x8a8c90, "U S E R S", false)
	font := d("CreateFontW", ^uintptr(12), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, str("Segoe UI"))
	old := d("SelectObject", dc, font)
	d("SetTextColor", dc, rgb(0x606266))
	r := rect{int32(right - 245), int32(535 + marginY), int32(right), int32(557 + marginY)}
	u("DrawTextW", dc, str("Developed by Sanki_Bhoot"), 0xffffffff, addr(&r), 0x826)
	d("SelectObject", dc, old)
	d("DeleteObject", font)
}
func drawWarningTriangle(cx, top, h, halfW int, col int) {
	type pt struct{ x, y int32 }
	pts := [3]pt{
		{int32(cx), int32(top)},
		{int32(cx - halfW), int32(top + h)},
		{int32(cx + halfW), int32(top + h)},
	}
	br := d("CreateSolidBrush", rgb(col))
	pen := d("CreatePen", 0, 4, rgb(col))
	oldBr := d("SelectObject", dc, br)
	oldPen := d("SelectObject", dc, pen)
	d("Polygon", dc, addr(&pts[0]), 3)
	d("SelectObject", dc, oldPen)
	d("SelectObject", dc, oldBr)
	d("DeleteObject", pen)
	d("DeleteObject", br)
}
func home() {
	x, y := 79-marginX, 78-marginY
	tabCol := 0x5a5c60
	headCol := 0x505256
	if connected() {
		tabCol = 0x8e9094
		headCol = 0xa8aab0
	}
	for i, t := range []string{"Game", "Dynamic", "Movie", "Music", "Voice", "Personalize"} {
		w := []int{75, 96, 77, 77, 71, 117}[i]
		label(x, y, w, 15, 400, tabCol, t, false)
		click(x-3, y-5, w, 35, func() {
			if !connected() {
				selectDevice()
				return
			}
			draft = true
			if i == 5 {
				initial = gain
				studio = true
			} else {
				pick(i)
			}
		})
		x += w
	}
	label(x, y, 82, 15, 400, tabCol, "Auto", false)
	click(x-4, y-5, 80, 35, func() {
		if !connected() {
			selectDevice()
			return
		}
		draft = true
		pick(6)
	})
	label(x+69, y, 132, 15, 400, tabCol, "IEM", false)
	click(x+68, y-5, 126, 35, func() {
		if !connected() {
			selectDevice()
			return
		}
		pick(7)
	})
	label(77-marginX, 138-marginY, 710, 42, 300, headCol, "Thunder is turned off.", false)
	if !connected() {
		drawWarningTriangle(440, 232, 54, 34, mint)
		label(410, 244, 60, 34, 700, bg, "!", true)
		label(50, 308, 780, 19, 400, 0xd8dade, "Plug headphones or speakers into the", true)
		label(50, 336, 780, 19, 400, 0xd8dade, "system audio jack to enable Thunder.", true)
		label(50, 389, 780, 14, 500, mint, "Refresh devices", true)
		click(336, 380, 208, 44, refresh)
	} else {
		label(40, 269, 800, 20, 400, white, "Choose a profile or use the power button to begin.", true)
		label(40, 305, 800, 15, 400, muted, "Personalize opens your own equalizer and saved presets.", true)
		label(40, 363, 800, 16, 500, mint, "Open Personal Workspace   ›", true)
		click(300, 355, 280, 44, func() { initial = gain; studio = true; draft = true })
	}
}
