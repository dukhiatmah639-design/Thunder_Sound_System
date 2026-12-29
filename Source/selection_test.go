package main

import "testing"

func TestModeIndependentOfLevel(t *testing.T) {
	id := "{12345678-1234-1234-1234-123456789abc}"
	for i := range presets {
		v := choosePreset(i)
		for _, level := range []int{1, 0, 2, 1} {
			setLevel(&v, level)
			if selectedTab(v) != i || v[7] != level {
				t.Fatal(i, v)
			}
			data, e := updateDevices(nil, []string{id}, v, false)
			m, _, err := parseDevices(data)
			if e != nil || err != nil || selectedTab(upgradeMix(m[id])) != i || m[id] != v {
				t.Fatal(i, e, err, m[id])
			}
		}
	}
}
func TestOldDynamic(t *testing.T) {
	v := upgradeMix(presets[1])
	setLevel(&v, 1)
	if selectedTab(v) != 1 || selectedTab(upgradeMix(presets[3])) != 3 {
		t.Fatal(v)
	}
}
