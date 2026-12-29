package main

import "fmt"

var studio bool
var graphDrag bool
var initial [9]int

func drawStudio() {
	label(36, 103, 255, 22, 650, white, "Personal Workspace", false)
	control(300, 98, 115, "Reset EQ", false, func() {
		for i := 0; i < 6; i++ {
			gain[i] = 0
		}
		gain[8] = 6
		dirty()
	})
	control(425, 98, 95, "Revert", false, func() { gain = initial; dirty() })
	control(530, 98, 88, "Load", false, func() { slot(false) })
	control(628, 98, 110, "Save as", true, func() { slot(true) })
	control(748, 98, 96, "Back", false, func() { studio = false })
	rounded(35, 151, 810, 164, 16, panel)
	label(55, 167, 150, 14, 600, mint, "EQ trims", false)
	label(55, 198, 150, 13, 400, muted, "Drag points", false)
	label(55, 220, 150, 13, 400, muted, "or sliders", false)
	label(55, 266, 170, 13, 400, white, "Base: "+levelNames[gain[7]], false)
	for k := -6; k <= 6; k += 3 {
		y := 231 - k*10
		c := 0x353842
		if k == 0 {
			c = 0x686973
		}
		box(242, y, 595, 1, c)
		label(197, y-9, 44, 13, 400, muted, fmt.Sprintf("%+d", k), true)
	}
	pen := d("CreatePen", 0, 3, rgb(mint))
	old := d("SelectObject", dc, pen)
	for i := 1; i <= 5; i++ {
		x, y := 138+135*i, 231-10*gain[i]
		if i == 1 {
			d("MoveToEx", dc, uintptr(x), uintptr(y), 0)
		} else {
			d("LineTo", dc, uintptr(x), uintptr(y))
		}
	}
	d("SelectObject", dc, old)
	d("DeleteObject", pen)
	for i, s := range []string{"Preamp", "75 Hz", "250 Hz", "1 kHz", "3 kHz", "9 kHz"} {
		x := 138 + 135*i
		if i > 0 {
			y := 231 - 10*gain[i]
			rounded(x-9, y-9, 18, 18, 18, mint)
			rounded(x-4, y-4, 8, 8, 8, bg)
		}
		label(x-63, 320, 126, 16, 500, white, fmt.Sprintf("%s  %+d", s, gain[i]), true)
		box(x-2, 349, 4, 73, 0x42454a)
		box(x-2, 385-6*gain[i], 4, 37+6*gain[i], mint)
		rounded(x-8, 377-6*gain[i], 16, 16, 16, white)
	}
}
