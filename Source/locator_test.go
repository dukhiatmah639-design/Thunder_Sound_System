package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLocateEQ(t *testing.T) {
	join := filepath.Join
	for _, c := range []struct {
		name, dir, custom, root, file string
		files                         []string
	}{
		{"stale registry", "old", "gone", "default", "default/config/config.txt", nil},
		{"custom path", "alt", "user", "alt", "user/config.txt", []string{"alt/EqualizerAPO.dll", "user/config.txt"}},
		{"partial", "old", "user/config.txt", "default", "user/config.txt", []string{"user/config.txt"}},
		{"old paths", "old", "gone", "default", "default/config/config.txt", []string{"default/EqualizerAPO.dll", "default/config/config.txt"}},
		{"infer from config", "", "alt/config", "alt", "alt/config/config.txt", []string{"alt/EqualizerAPO.dll", "alt/config/config.txt"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			found := locateEQ("default", c.dir, c.custom, func(s string) bool {
				for _, f := range c.files {
					if s == join(f) {
						return true
					}
				}
				return false
			})
			if found.root != c.root || found.cfg != join(c.file) {
				t.Fatal(found)
			}
		})
	}
}
func TestRepair(t *testing.T) {
	if strings.Contains(bootstrap, "Existing installation detected") || !strings.Contains(bootstrap, "WaveAudio-Backup") || !strings.Contains(bootstrap, "Get-FileHash -LiteralPath $backup") {
		t.Fatal("repair regression")
	}
}
