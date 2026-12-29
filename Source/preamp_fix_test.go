package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestFindAndNeutralizeNegativePreamp(t *testing.T) {
	// Default Equalizer APO config.txt with CRLF
	raw := []byte("Preamp: -6 dB\r\nInclude: example.txt\r\n")
	hits, err := findNegativePreamps(raw)
	if err != nil || len(hits) != 1 || hits[0] != "Preamp: -6 dB" {
		t.Fatalf("unexpected hits: %v err=%v", hits, err)
	}
	fixed, n, err := neutralizeNegativePreamps(raw)
	if err != nil || n != 1 {
		t.Fatalf("expected 1 replacement, got n=%d err=%v", n, err)
	}
	if string(fixed) != "Preamp: 0 dB\r\nInclude: example.txt\r\n" {
		t.Fatalf("unexpected output: %q", string(fixed))
	}

	// Preserve UTF-8 BOM, LF endings, comments, and Thunder's own negative preamp
	id := "{9209b54a-1a5e-4d61-a59e-5153c7f2406c}"
	thunderBlock, err := profile(nil, id, [9]int{-3, 0, 0, 0, 0, 3}, false)
	if err != nil {
		t.Fatal(err)
	}
	combined := append([]byte{0xef, 0xbb, 0xbf}, thunderBlock...)
	combined = append(combined, []byte("# comment\nPreamp: -6.5 dB\nInclude: peace.txt\n")...)
	hits, err = findNegativePreamps(combined)
	if err != nil || len(hits) != 1 || hits[0] != "Preamp: -6.5 dB" {
		t.Fatalf("should only detect tail preamp, got: %v err=%v", hits, err)
	}
	fixed, n, err = neutralizeNegativePreamps(combined)
	if err != nil || n != 1 {
		t.Fatalf("expected 1 replacement, got n=%d err=%v", n, err)
	}
	if !bytes.HasPrefix(fixed, append([]byte{0xef, 0xbb, 0xbf}, thunderBlock...)) {
		t.Fatal("Thunder block or BOM was altered")
	}
	if !strings.Contains(string(fixed), "Preamp: -3 dB") {
		t.Fatal("Thunder's internal negative preamp must stay untouched")
	}
	if !strings.Contains(string(fixed), "Preamp: 0 dB\nInclude: peace.txt\n") {
		t.Fatalf("tail formatting broken: %q", string(fixed))
	}

	// No-op when no negative preamp exists
	clean := []byte("Preamp: 0 dB\r\nInclude: peace.txt\r\n")
	out, n, err := neutralizeNegativePreamps(clean)
	if err != nil || n != 0 || !bytes.Equal(out, clean) {
		t.Fatalf("expected no-op, got n=%d err=%v out=%q", n, err, string(out))
	}
}
