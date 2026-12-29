package main

import (
	"strings"
	"testing"
)

func TestPluginPlans(t *testing.T) {
	for _, v := range []struct {
		data    string
		missing bool
		want    string
	}{{"a", false, "ok"}, {"b", false, "different"}, {"", true, "missing"}, {"", false, "different"}} {
		if classifyPlugin([]byte("a"), []byte(v.data), v.missing) != v.want {
			t.Fatal(v)
		}
	}
}
func TestAutoSafety(t *testing.T) {
	for _, s := range []string{"Remove-AppxPackage", "Set-ItemProperty", "Restart-Service", "-ExecutionPolicy", "NSudo", "Disable-PnpDevice"} {
		if strings.Contains(bootstrap, s) {
			t.Fatal(s)
		}
	}
	if strings.Index(bootstrap, "CheckHash $file '7403") < 0 || strings.Index(bootstrap, "CheckHash $file '7403") > strings.Index(bootstrap, "Start-Process -FilePath $file") {
		t.Fatal("checksum")
	}
	if startupSummary("", false) == startupSummary("", true) {
		t.Fatal("state")
	}
}

func TestRepairDownloadOrder(t *testing.T) {
	parts := []string{"function Confirm-WavePackage", "CheckHash $file '7403", "foreach($candidate", "Confirm-WavePackage", "foreach($server", "Confirm-WavePackage", "OpenFileDialog", "Copy($dialog.FileName", "Confirm-WavePackage", "Start-Process -FilePath $file"}
	rest := bootstrap
	for _, k := range parts {
		n := strings.Index(rest, k)
		if n < 0 {
			t.Fatal(k)
		}
		rest = rest[n+len(k):]
	}
	if strings.Count(bootstrap, "Start-Process -FilePath $file") != 1 {
		t.Fatal("unexpected launch path")
	}
}
