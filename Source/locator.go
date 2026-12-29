package main

import (
	"path/filepath"
	"strings"
)

type eqLocation struct{ root, cfg string }

func locateEQ(def, install, custom string, has func(string) bool) eqLocation {
	if strings.EqualFold(filepath.Base(install), "EqualizerAPO.dll") {
		install = filepath.Dir(install)
	}
	if custom != "" && !strings.EqualFold(filepath.Base(custom), "config.txt") {
		custom = filepath.Join(custom, "config.txt")
	}
	roots := []string{install, def}
	if custom != "" {
		roots = append(roots, filepath.Dir(filepath.Dir(custom)))
	}
	root := def
	for _, r := range roots {
		if r != "" && has(filepath.Join(r, "EqualizerAPO.dll")) {
			root = r
			break
		}
	}
	cfg := filepath.Join(root, "config", "config.txt")
	if custom != "" && has(custom) {
		cfg = custom
	}
	return eqLocation{root, cfg}
}
