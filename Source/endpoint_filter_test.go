package main

import "testing"

func TestShouldIncludeRenderEndpoint(t *testing.T) {
	cases := []struct {
		name      string
		state     uint32
		iface     string
		connector string
		label     string
		want      bool
	}{
		{"Realtek Speakers active", 1, "Realtek(R) Audio", "Speakers", "Speakers (Realtek(R) Audio)", true},
		{"Realtek Headphones unplugged", 8, "Realtek(R) Audio", "Headphones", "Headphones (Realtek(R) Audio)", true},
		{"AB13X USB connected", 1, "AB13X USB Audio", "Headphones", "Headphones (AB13X USB Audio)", true},
		{"AB13X USB unplugged", 4, "AB13X USB Audio", "Headphones", "Headphones (AB13X USB Audio)", false},
		{"Bluetooth CMF Buds 2 unplugged", 8, "CMF Buds 2", "Headphones", "Headphones (CMF Buds 2)", true},
		{"Bluetooth Hands-Free unplugged", 8, "Rockerz 480 Hands-Free", "Headset", "Headset (Rockerz 480 Hands-Free)", true},
		{"Nahimic Easy Surround disabled flag", 268435457, "Nahimic Easy Surround device", "Speakers", "Speakers (Nahimic Easy Surround device)", false},
		{"Nahimic Easy Surround even if active", 1, "Nahimic Easy Surround device", "Speakers", "Speakers (Nahimic Easy Surround device)", false},
		{"Nahimic mirroring device even if active", 1, "Nahimic mirroring device", "Speakers", "Speakers (Nahimic mirroring device)", false},
		{"Nahimic VAD even if active", 1, "Nahimic VAD", "Speakers", "Speakers (Nahimic VAD)", false},
		{"Old disabled Realtek 0x20000004", 536870916, "Realtek(R) Audio", "Speakers", "Speakers (Realtek(R) Audio)", false},
		{"Disabled state 2", 2, "Some Device", "Speakers", "Speakers (Some Device)", false},
	}
	for _, tc := range cases {
		got := shouldIncludeRenderEndpoint(tc.state, tc.iface, tc.connector, tc.label)
		if got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSortAndDefaultSelection(t *testing.T) {
	list := []output{
		{name: "Headphones (Rockerz 480) [offline]  /  3eb34f", id: "{3eb34f7e-055d-4cc4-9f85-2455af1f36ee}", active: false},
		{name: "Headphones (AB13X USB Audio)  /  bcd7e5", id: "{bcd7e5c8-e3f5-44bc-84b6-019b7206c301}", active: true},
		{name: "Speakers (Realtek(R) Audio)  /  9d555a", id: "{9d555a3a-299f-4140-86cb-342da0616fe5}", active: true},
	}
	sortOutputs(list)
	if !isRealtekSpeakers(list[0]) {
		t.Fatalf("expected Realtek Speakers first, got %q", list[0].name)
	}
	if !isAB13X(list[1]) {
		t.Fatalf("expected active AB13X second, got %q", list[1].name)
	}
	if got := pickDefaultOutputIndex(list, ""); got != 0 {
		t.Fatalf("expected default index 0 (Realtek Speakers), got %d", got)
	}
	if got := pickDefaultOutputIndex(list, "{bcd7e5c8-e3f5-44bc-84b6-019b7206c301}"); got != 1 {
		t.Fatalf("expected remembered AB13X index 1, got %d", got)
	}
	if got := pickDefaultOutputIndex(list, "{00000000-0000-0000-0000-000000000000}"); got != 0 {
		t.Fatalf("expected fallback to Realtek Speakers index 0, got %d", got)
	}
}
