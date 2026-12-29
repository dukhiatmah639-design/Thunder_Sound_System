package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

func TestOneMinute(t *testing.T) {
	const rate = 48000
	for _, tc := range []struct {
		hz   float64
		side float64
		kind string
	}{{100, 1, "Bass-heavy"}, {1200, 1, "Voice-led"}, {1200, -1, "Wide stereo"}, {10000, 1, "Treble-heavy"}} {
		s := newSpectrum(rate)
		buf := make([]byte, 4800*8)
		for i := 0; i < 4800; i++ {
			v := .2 * math.Sin(2*math.Pi*tc.hz*float64(i)/rate)
			binary.LittleEndian.PutUint32(buf[i*8:], math.Float32bits(float32(v)))
			binary.LittleEndian.PutUint32(buf[i*8+4:], math.Float32bits(float32(v*tc.side)))
		}
		for n := 0; n < 600; n++ {
			s.packet(audioFormat{rate, 2, 8, 4, true}, buf)
		}
		r, ok := s.suggest(false, false)
		t.Log(tc.kind, r)
		if !ok || r.Seconds != 60 || r.Kind != tc.kind || r.Mix[7] != 26 || r.Mix[8] != 2 || r.Mix[0] > 0 {
			t.Fatal(r)
		}
		v, ok := s.suggest(true, true)
		if !ok || v.Mix[7] != 27 || v.Mix[6] != 4 {
			t.Fatal(v)
		}
	}
	s := newSpectrum(rate)
	for i := 0; i < rate*60; i++ {
		s.sample(0, 0)
	}
	if _, ok := s.suggest(true, true); ok {
		t.Fatal("silence was classified")
	}
}
func TestMixFormats(t *testing.T) {
	for _, bits := range []int{16, 24, 32} {
		b := make([]byte, 40)
		b[0] = 254
		b[1] = 255
		b[2] = 2
		b[16] = 22
		b[24] = 1
		b[12] = byte(bits / 4)
		b[14] = byte(bits)
		binary.LittleEndian.PutUint32(b[4:], 44100)
		f, ok := parseMixFormat(b)
		if !ok {
			t.Fatal(bits)
		}
		x := make([]byte, bits/8)
		x[len(x)-1] = 128
		if f.decode(x) != -1 {
			t.Fatal(bits)
		}
		b[24] = 3
		_, ok = parseMixFormat(b)
		if ok != (bits == 32) {
			t.Fatal(bits)
		}
	}
}
func TestUpgradeWithVirtual(t *testing.T) {
	id := "{12345678-1234-1234-1234-123456789abc}"
	for i := 0; i < 29; i++ {
		v := [9]int{6: 4, 7: i, 8: 2}
		b, e := profile(nil, id, v, false)
		if e != nil {
			t.Fatal(e)
		}
		_, got, ok := readMix(b)
		if !ok || v != got || bytes.Count(b, []byte("Thunder241Virtual.dll")) != 1 {
			t.Fatal(i)
		}
		if i >= 20 && !strings.Contains(levels[i], pluginNames[pluginIndex(i)]) {
			t.Fatal(i)
		}
	}
	for _, nm := range []string{"Headphones", "earbuds", "Earphones", "IEM", "CMF Buds 2", "AB13X USB Audio", "Rockerz 480"} {
		if !headphone(output{name: nm}) {
			t.Fatal(nm)
		}
	}
	if headphone(output{name: "Speakers (Realtek(R) Audio)"}) {
		t.Fatal("speaker")
	}
}
func TestLegacyRouting23(t *testing.T) {
	id := "{12345678-1234-1234-1234-123456789abc}"
	other := "{12345678-1234-1234-1234-123456789def}"
	for i := 20; i <= 27; i++ {
		mix := [9]int{7: i, 6: 4}
		cfg, _ := profile(nil, id, mix, false)
		ver := "2.1"
		if i >= 26 {
			ver = "2.2"
		}
		raw := strings.NewReplacer("Thunder241Virtual", "Thunder21Virtual", "Thunder24Dynamic", "Thunder22Dynamic", "Thunder24", "Thunder21", "Thunder 2.4", "Thunder "+ver).Replace(string(cfg))
		raw24 := strings.NewReplacer("Thunder241Virtual", "Thunder24Virtual").Replace(string(cfg))
		for _, old := range []string{strings.NewReplacer("Thunder241Virtual", "Thunder23Virtual", "Thunder24", "Thunder23", "Thunder 2.4", "Thunder 2.3").Replace(string(cfg)), raw24, raw, strings.ReplaceAll(raw, "\r\n", "\n")} {
			x, e := updateDevices([]byte(old), []string{other}, mix, false)
			if e != nil || !bytes.HasPrefix(x, []byte(old)) {
				t.Fatal(i, e)
			}
			y, e := updateDevices(x, []string{id}, mix, false)
			if e != nil || !bytes.HasPrefix(y, cfg) {
				t.Fatal(i, e)
			}
		}
	}
}
func TestHighRateNoFold(t *testing.T) {
	for _, rate := range []int{96000, 192000, 384000} {
		s := newSpectrum(rate)
		b := make([]byte, rate/10*4)
		for i := 0; i < len(b)/4; i++ {
			binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(float32(.2*math.Sin(2*math.Pi*47900*float64(i)/float64(rate)))))
		}
		s.packet(audioFormat{rate, 1, 4, 4, true}, b)
		if s.active != 1 || s.sums[0] > .01 || s.sums[4] < .7 {
			t.Fatal(rate, s.sums)
		}
	}
}
