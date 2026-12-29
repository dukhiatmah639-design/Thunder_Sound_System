package main

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"strings"
)

//go:embed bootstrap.ps1
var bootstrap string

func classifyPlugin(want, actual []byte, missing bool) string {
	if missing {
		return "missing"
	}
	if len(want) == 0 || sha256.Sum256(actual) != sha256.Sum256(want) {
		return "different"
	}
	return "ok"
}
func startupSummary(result string, ready bool) string {
	if strings.TrimSpace(result) != "" {
		return "Setup report available. Open ... > Setup report."
	}
	if !ready {
		return "Setup incomplete. Open ... > Check components."
	}
	return fmt.Sprint("Wave EQ files ready. Select your output in Device Selector.")
}
