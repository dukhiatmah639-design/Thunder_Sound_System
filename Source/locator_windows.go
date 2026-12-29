package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func regDir(s string) string {
	s = strings.Trim(strings.TrimSpace(s), "\"")
	for _, k := range []string{"ProgramFiles", "ProgramData", "SystemDrive", "SystemRoot"} {
		prefix := "%" + k + "%"
		if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
			s = os.Getenv(k) + s[len(prefix):]
		}
	}
	if len(s) < 3 || s[1] != ':' || !filepath.IsAbs(s) || strings.ContainsAny(s[2:], ":\"\r\n") {
		return ""
	}
	return filepath.Clean(s)
}
func detectEQ() eqLocation {
	var k syscall.Handle
	var dir, cfg string
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, ptr(`SOFTWARE\EqualizerAPO`), 0, syscall.KEY_READ, &k) == nil {
		defer syscall.RegCloseKey(k)
		dir = regDir(readRegString(k, "InstallPath"))
		cfg = regDir(readRegString(k, "ConfigPath"))
	}
	return locateEQ(filepath.Join(os.Getenv("ProgramFiles"), "EqualizerAPO"), dir, cfg, exists)
}
func syncEQ() {
	loc := detectEQ()
	base, config = loc.root, loc.cfg
	pluginFolder = filepath.Join(base, "VSTPlugins")
	levels = buildLevels()
}
