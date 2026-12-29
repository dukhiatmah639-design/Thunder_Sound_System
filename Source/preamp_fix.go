package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func pruneBackups(cfgPath string, keep int) {
	if keep <= 0 {
		return
	}
	dir := filepath.Dir(cfgPath)
	prefix := filepath.Base(cfgPath) + ".wave-"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var baks []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), ".bak") {
			baks = append(baks, e.Name())
		}
	}
	if len(baks) <= keep {
		return
	}
	sort.Strings(baks)
	for _, name := range baks[:len(baks)-keep] {
		_ = os.Remove(filepath.Join(dir, name))
	}
}

var preampNegLine = regexp.MustCompile(`(?im)^([ \t]*Preamp:[ \t]*)-[0-9]+(?:\.[0-9]+)?([ \t]*dB[ \t]*)$`)

// findNegativePreamps inspects only the config.txt tail outside Thunder's
// managed device blocks so user-wide cuts like Equalizer APO's default
// "Preamp: -6 dB" are surfaced clearly.
func findNegativePreamps(raw []byte) ([]string, error) {
	_, tail, err := parseDevices(raw)
	if err != nil {
		return nil, err
	}
	var hits []string
	for _, line := range bytes.Split(tail, []byte("\n")) {
		trimmed := strings.TrimSpace(strings.TrimSuffix(string(line), "\r"))
		if preampNegLine.MatchString(trimmed) {
			hits = append(hits, trimmed)
		}
	}
	return hits, nil
}

// neutralizeNegativePreamps replaces standalone negative Preamp lines outside
// Thunder's managed blocks with "Preamp: 0 dB", preserving BOM, line endings,
// comments, Include lines, and Thunder's own per-device blocks verbatim.
func neutralizeNegativePreamps(raw []byte) ([]byte, int, error) {
	_, tail, err := parseDevices(raw)
	if err != nil {
		return nil, 0, err
	}
	if len(tail) == 0 {
		return raw, 0, nil
	}
	prefixLen := len(raw) - len(tail)
	prefix := raw[:prefixLen]

	changed := 0
	lines := bytes.Split(tail, []byte("\n"))
	for i, line := range lines {
		cr := ""
		body := string(line)
		if strings.HasSuffix(body, "\r") {
			cr = "\r"
			body = body[:len(body)-1]
		}
		if preampNegLine.MatchString(body) {
			lines[i] = []byte(preampNegLine.ReplaceAllString(body, "${1}0${2}") + cr)
			changed++
		}
	}
	if changed == 0 {
		return raw, 0, nil
	}
	out := make([]byte, 0, len(raw))
	out = append(out, prefix...)
	out = append(out, bytes.Join(lines, []byte("\n"))...)
	return out, changed, nil
}
