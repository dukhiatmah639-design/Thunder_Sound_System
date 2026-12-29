package main

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
)

type mixes map[string][9]int

var bomUTF = []byte{239, 187, 191}

func parseDevices(raw []byte) (mixes, []byte, error) {
	result := mixes{}
	data := bytes.TrimPrefix(raw, bomUTF)
	if bytes.IndexByte(data, 0) >= 0 {
		return nil, nil, fmt.Errorf("Unsupported config encoding.")
	}
	for bytes.HasPrefix(data, []byte(begin+"\r\n")) || bytes.HasPrefix(data, []byte(begin+"\n")) {
		size := blockSize(data)
		if size == 0 {
			return nil, nil, fmt.Errorf("Incomplete Thunder block")
		}
		block := bytes.ReplaceAll(data[:size], []byte("\r\n"), []byte("\n"))
		id, g, ok := readMix(bytes.ReplaceAll(block, []byte("\n"), []byte("\r\n")))
		if !ok {
			return nil, nil, fmt.Errorf("Edited Wave profile. Check config.txt before changing it.")
		}
		id = strings.ToLower(id)
		if _, dup := result[id]; dup {
			return nil, nil, fmt.Errorf("Duplicate Wave output. Check config.txt.")
		}
		result[id] = g
		data = data[size:]
	}
	if bytes.Contains(data, []byte(begin)) || bytes.Contains(data, []byte(end)) {
		return nil, nil, fmt.Errorf("Wave block moved or damaged. No changes made.")
	}
	return result, data, nil
}
func updateDevices(raw []byte, ids []string, g [9]int, remove bool) ([]byte, error) {
	m, tail, e := parseDevices(raw)
	if e != nil {
		return nil, e
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("Choose an output.")
	}
	// Keep unselected devices on their original plug-ins, even across upgrades.
	untouched := map[string][]byte{}
	for rest := bytes.TrimPrefix(raw, bomUTF); len(rest) > len(tail); {
		size := blockSize(rest)
		if size == 0 {
			return nil, fmt.Errorf("Invalid Thunder block")
		}
		fields := bytes.Fields(rest[:size])
		untouched[strings.ToLower(string(fields[4]))] = rest[:size]
		rest = rest[size:]
	}
	order := []string{}
	for _, id := range ids {
		if !guid.MatchString(id) {
			return nil, fmt.Errorf("Invalid playback device.")
		}
		id = strings.ToLower(id)
		delete(untouched, id)
		if remove {
			delete(m, id)
		} else {
			m[id] = g
		}
	}
	var out bytes.Buffer
	if bytes.HasPrefix(raw, bomUTF) {
		out.Write(bomUTF)
	}
	for id := range m {
		order = append(order, id)
	}
	sort.Strings(order)
	for _, id := range order {
		if block, ok := untouched[id]; ok {
			out.Write(block)
			continue
		}
		b, err := profile(nil, id, m[id], false)
		if err != nil {
			return nil, err
		}
		out.Write(b)
	}
	out.Write(tail)
	if bytes.Equal(raw, out.Bytes()) {
		return nil, fmt.Errorf("No change needed for this selection.")
	}
	return out.Bytes(), nil
}

func blockSize(data []byte) int {
	pos := bytes.Index(data, []byte(end))
	if pos < 0 {
		return 0
	}
	pos += len(end)
	if bytes.HasPrefix(data[pos:], []byte("\r\n")) {
		return pos + 2
	}
	if bytes.HasPrefix(data[pos:], []byte("\n")) {
		return pos + 1
	}
	return 0
}
