package main

var oldPresets = [][9]int{{0, -1, 0, 0, 1, 1, 0, 1}, {0, 0, 0, 0, 0, 0, 0, 2}, {0, 0, 0, 0, 1, 0, 0, 2}, {0, 0, 0, 0, 0, 0, 0, 1}, {0, -2, -1, 1, 2, 0, 0, 1}}

var presets = [][9]int{{7: 20}, {7: 2}, {7: 21}, {7: 22}, {7: 23}}

// Field 8 stores the selected tab plus one. Zero is reserved for older profiles.
func choosePreset(i int) [9]int { v := presets[i]; v[8] = i + 1; return v }
func selectedTab(v [9]int) int {
	if v[8] >= 1 && v[8] <= 5 {
		return v[8] - 1
	}
	return 5
}
func upgradeMix(v [9]int) [9]int {
	if v[8] != 0 {
		return v
	}
	for i, p := range presets {
		if v == p || v == oldPresets[i] {
			v[8] = i + 1
			return v
		}
	}
	v[8] = 6
	return v
}
func setLevel(v *[9]int, level int) {
	if level == 26 || level == 27 || level == 28 {
		*v = [9]int{7: level, 8: 2}
		return
	}
	if level >= 20 {
		*v = [9]int{7: level, 8: []int{1, 3, 4, 5, 6, 6}[level-20]}
		return
	}
	if level >= 14 {
		*v = [9]int{7: level, 8: []int{1, 3, 4, 5, 6, 6}[level-14]}
		return
	}
	if level >= 9 {
		*v = [9]int{7: level, 8: []int{1, 3, 4, 5, 6}[level-9]}
		return
	}
	if level >= 6 {
		*v = [9]int{-4, 0, 0, 0, 0, 0, 0, level, 6}
		return
	}
	if level >= 3 {
		*v = [9]int{7: level, 8: 2}
		return
	}
	v[7] = level
}
