package main

import (
	"bytes"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	id := "{9209b54a-1a5e-4d61-a59e-5153c7f2406c}"
	for _, s := range []string{"", "Preamp: -3 dB\r\n", "\ufeffInclude: peace.txt\nDevice: Speakers"} {
		a, e := profile([]byte(s), id, [9]int{2, 0, 0, 0, 0, 0}, false)
		if e != nil || !bytes.Contains(a, []byte("Preamp: 2 dB")) {
			t.Fatal(e)
		}
		b, e := profile(a, id, [9]int{-2, -2, -1, 0, 2, 1}, false)
		if e != nil || bytes.Count(b, []byte(begin)) != 1 || !bytes.Contains(b, []byte("Fc 3000 Hz Gain 2 dB")) {
			t.Fatal(e)
		}
		c, e := profile(b, "", [9]int{}, true)
		if e != nil || string(c) != s {
			t.Fatal(e)
		}
	}
}
func TestReject(t *testing.T) {
	for _, s := range []string{begin, "\x00x", end} {
		if _, e := profile([]byte(s), "{9209b54a-1a5e-4d61-a59e-5153c7f2406c}", [9]int{}, false); e == nil {
			t.Fatal(s)
		}
	}
	if _, e := profile(nil, "all", [9]int{}, false); e == nil {
		t.Fatal("missing output restriction")
	}
}
