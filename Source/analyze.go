package main

import (
	"encoding/binary"
	"math"
	"strings"
)

type spectrum struct {
	rate, frames, windows, active    int
	poles                            [4]float64
	filter                           [2][4]float64
	bins, sums                       [5]float64
	energy, peak, side, width, crest float64
}

func newSpectrum(rate int) *spectrum {
	s := &spectrum{rate: rate}
	for i, f := range []float64{145, 520, 1740, 5250} {
		s.poles[i] = 1 - math.Exp(-2*math.Pi*math.Min(f, .43*float64(rate))/float64(rate))
	}
	return s
}
func (s *spectrum) sample(l, r float64) {
	if !(math.Abs(l) < 32 && math.Abs(r) < 32) {
		l, r = 0, 0
	}
	for ch, x := range [2]float64{l, r} {
		prev := 0.
		for i, k := range s.poles {
			y := s.filter[ch][i]
			y += k * (x - y)
			s.filter[ch][i] = y
			delta := y - prev
			s.bins[i] += delta * delta
			prev = y
		}
		s.bins[4] += (x - prev) * (x - prev)
	}
	s.frames++
	s.energy += l*l + r*r
	s.side += .5 * (l - r) * (l - r)
	s.peak = math.Max(s.peak, math.Max(math.Abs(l), math.Abs(r)))
	if s.frames < s.rate/10 {
		return
	}
	s.windows++
	avg := s.energy / (2 * float64(s.frames))
	if avg > 1e-7 {
		sum := 0.
		for _, v := range s.bins {
			sum += v
		}
		if sum > 0 {
			s.active++
			for i, v := range s.bins {
				s.sums[i] += v / sum
			}
			s.width += s.side / s.energy
			s.crest += math.Min(16, s.peak/math.Sqrt(avg))
		}
	}
	s.frames = 0
	s.bins = [5]float64{}
	s.energy = 0
	s.side = 0
	s.peak = 0
}

type tuneResult struct {
	Mix     [9]int
	Kind    string
	Seconds int
}

func (s *spectrum) suggest(ears, virtual bool) (tuneResult, bool) {
	if s.active < 50 {
		return tuneResult{}, false
	}
	n := float64(s.active)
	b := s.sums
	for i := range b {
		b[i] /= n
	}
	w, crest := s.width/n, s.crest/n
	label := "Mixed stereo"
	mode := 26
	if ears {
		mode = 27
	}
	switch {
	case w < .13 && b[2]+b[3] > .42:
		label = "Voice-led"
	case b[0]+b[1] > .64:
		label = "Bass-heavy"
	case crest > 4.7:
		label = "High dynamics"
	case w > .20:
		label = "Wide stereo"
	case b[4] > .32:
		label = "Treble-heavy"
	}
	v := [9]int{7: mode, 8: 2}
	// Relative, bounded correction. Never try to fully invert a programme spectrum.
	for i, target := range [5]float64{.21, .23, .24, .21, .11} {
		v[i+1] = int(math.Round(math.Max(-3, math.Min(2, 7*(target-b[i])))))
	}
	// Leave room for the continuously controlled bass stage. Avoid
	// pushing sub-bass on small speakers or cancelling the boost on sparse mixes.
	v[1] = max(-1, min(0, v[1]))
	v[2] = max(-1, min(1, v[2]))
	switch label {
	case "Voice-led":
		v[4] = max(1, v[4])
		v[2] = min(0, v[2])
	case "Bass-heavy":
		v[4] = max(1, v[4])
		v[2] = min(0, v[2])
	case "High dynamics":
		v[3] = max(0, v[3])
	case "Treble-heavy":
		v[5] = min(-1, v[5])
	}
	if ears {
		v[1] = min(1, max(-1, int(math.Round(4*(.24-b[0])))))
	}
	if virtual {
		v[6] = 4
	}
	v[0] = -max(0, v[1], v[2], v[3], v[4], v[5])
	return tuneResult{v, label, s.active / 10}, true
}
func headphone(o output) bool {
	n := strings.ToLower(o.name)
	for _, token := range []string{"headphone", "headset", "earphone", "earbud", "buds", "iem", "in-ear", "ab13x", "rockerz"} {
		if strings.Contains(n, token) {
			return true
		}
	}
	return false
}

type audioFormat struct {
	rate, channels, stride, bytes int
	floatPCM                      bool
}

func parseMixFormat(b []byte) (audioFormat, bool) {
	if len(b) < 18 {
		return audioFormat{}, false
	}
	u := func(i int) int { return int(binary.LittleEndian.Uint16(b[i:])) }
	tag := u(0)
	bits := u(14)
	if tag == 65534 {
		if len(b) < 40 || u(16) < 22 {
			return audioFormat{}, false
		}
		tag = int(binary.LittleEndian.Uint32(b[24:]))
	}
	f := audioFormat{int(binary.LittleEndian.Uint32(b[4:])), u(2), u(12), bits / 8, tag == 3}
	ok := tag == 3 && bits == 32 || tag == 1 && (bits == 16 || bits == 24 || bits == 32)
	return f, ok && f.channels >= 1 && f.channels <= 32 && f.stride == f.channels*f.bytes && f.rate >= 8000 && f.rate <= 384000
}
func (f audioFormat) decode(b []byte) float64 {
	if f.floatPCM {
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
	}
	switch f.bytes {
	case 2:
		return float64(int16(binary.LittleEndian.Uint16(b))) / 32768
	case 3:
		return float64(int32(uint32(b[0])<<8|uint32(b[1])<<16|uint32(b[2])<<24)) / 2147483648
	default:
		return float64(int32(binary.LittleEndian.Uint32(b))) / 2147483648
	}
}
func (s *spectrum) packet(f audioFormat, data []byte) {
	for len(data) >= f.stride {
		l := f.decode(data)
		r := l
		if f.channels > 1 {
			r = f.decode(data[f.bytes:])
		}
		s.sample(l, r)
		data = data[f.stride:]
	}
}
