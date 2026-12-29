package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var excludedVirtualOutputs = []string{
	"nahimic easy surround device",
	"nahimic mirroring device",
	"nahimic vad",
}

func isExcludedVirtualOutput(names ...string) bool {
	for _, raw := range names {
		s := strings.ToLower(strings.TrimSpace(raw))
		if s == "" {
			continue
		}
		for _, bad := range excludedVirtualOutputs {
			if s == bad || strings.Contains(s, bad) {
				return true
			}
		}
	}
	return false
}

// shouldIncludeRenderEndpoint keeps active (1) and unplugged (8) physical/Bluetooth
// endpoints while excluding disabled endpoints (0x10000000 / 0x20000000 / 2),
// not-present endpoints (4), and the three Nahimic virtual outputs.
func shouldIncludeRenderEndpoint(state uint32, iface, connector, label string) bool {
	if state != 1 && state != 8 {
		return false
	}
	if isExcludedVirtualOutput(iface, connector, label) {
		return false
	}
	return true
}

func isRealtekSpeakers(o output) bool {
	s := strings.ToLower(o.name)
	return strings.Contains(s, "realtek") && strings.Contains(s, "speakers")
}

func isAB13X(o output) bool {
	return strings.Contains(strings.ToLower(o.name), "ab13x")
}

func sortOutputs(list []output) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		aDef := a.active && isRealtekSpeakers(a)
		bDef := b.active && isRealtekSpeakers(b)
		if aDef != bDef {
			return aDef
		}
		if a.active != b.active {
			return a.active
		}
		al, bl := strings.ToLower(a.name), strings.ToLower(b.name)
		if al != bl {
			return al < bl
		}
		return strings.ToLower(a.id) < strings.ToLower(b.id)
	})
}

func pickDefaultOutputIndex(list []output, lastID string) int {
	if len(list) == 0 {
		return 0
	}
	if lastID != "" {
		want := strings.ToLower(strings.TrimSpace(lastID))
		for i, o := range list {
			if strings.ToLower(o.id) == want {
				return i
			}
		}
	}
	for i, o := range list {
		if o.active && isRealtekSpeakers(o) {
			return i
		}
	}
	for i, o := range list {
		if isRealtekSpeakers(o) {
			return i
		}
	}
	return 0
}

func outputsSignature(list []output) string {
	var b strings.Builder
	for i, o := range list {
		if i > 0 {
			b.WriteByte('|')
		}
		b.WriteString(strings.ToLower(o.id))
		if o.active {
			b.WriteString(":1")
		} else {
			b.WriteString(":0")
		}
	}
	return b.String()
}

type lastDeviceRecord struct {
	ID string `json:"id"`
}

func lastDeviceFile() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "WaveAudio", "last-device.json"), nil
}

func loadLastDeviceID() string {
	p, err := lastDeviceFile()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	var rec lastDeviceRecord
	if json.Unmarshal(data, &rec) != nil {
		return ""
	}
	if !guid.MatchString(rec.ID) {
		return ""
	}
	return rec.ID
}

func saveLastDeviceID(id string) {
	if !guid.MatchString(id) {
		return
	}
	p, err := lastDeviceFile()
	if err != nil {
		return
	}
	if err = os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return
	}
	data, err := json.Marshal(lastDeviceRecord{ID: id})
	if err != nil {
		return
	}
	_ = os.WriteFile(p, data, 0600)
}
