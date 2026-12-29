package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const autoDone = 0x8000 + 75

var autoResult = make(chan string, 1)
var autoRunning bool
var lastSetup = "No setup check yet."

func eqPresent() bool { return exists(config) && exists(filepath.Join(base, "EqualizerAPO.dll")) }
func plugins() (bool, string) {
	missing := false
	for i := 1; i < len(pluginNames); i++ {
		name := pluginNames[i]
		expected, err := modules.ReadFile("dsp/" + name)
		if err != nil {
			return false, err.Error()
		}
		actual, err := os.ReadFile(filepath.Join(pluginFolder, name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return false, err.Error()
		}
		switch classifyPlugin(expected, actual, errors.Is(err, os.ErrNotExist)) {
		case "different":
			return false, "Different plug-in already exists: " + name + ". Kept unchanged."
		case "missing":
			missing = true
		}
	}
	return missing, ""
}
func pluginHelper() int {
	if !eqPresent() || !strings.EqualFold(filepath.Join(base, "VSTPlugins"), pluginFolder) {
		return 2
	}
	if _, problem := plugins(); problem != "" {
		return 3
	}
	for i := 1; i < len(pluginNames); i++ {
		if err := installLevel(i); err != nil {
			return 4
		}
	}
	return 0
}
func bootstrapRun() string {
	exe, err := os.Executable()
	if err != nil {
		return err.Error()
	}
	run := func(script string) (string, error) {
		cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-STA", "-NonInteractive", "-Command", script)
		cmd.Dir = filepath.Dir(exe)
		cmd.Env = append(os.Environ(), "WAVE_SETUP_SELF="+exe, "WAVE_EQ_ROOT="+base, "WAVE_EQ_CFG="+config)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		b, e := cmd.CombinedOutput()
		return strings.TrimSpace(string(b)), e
	}
	report, err := run(bootstrap)
	if err != nil {
		report += "\nSetup could not finish: " + err.Error()
	}
	loc := detectEQ()
	if loc.root != base {
		report += "\nEqualizer APO location changed. Reopen Thunder for plug-in setup."
	} else if exists(loc.cfg) && exists(filepath.Join(loc.root, "EqualizerAPO.dll")) {
		need, problem := plugins()
		if problem != "" {
			report += "\n" + problem
		}
		if need && !strings.EqualFold(base, filepath.Join(os.Getenv("ProgramFiles"), "EqualizerAPO")) {
			if pluginHelper() != 0 {
				report += "\nCustom install folder: plug-ins could not be installed with current permissions."
			}
		} else if need {
			_, e := run(`$ErrorActionPreference='Stop'; $p=Start-Process -FilePath $env:WAVE_SETUP_SELF -ArgumentList '--wave-plugins' -Verb RunAs -PassThru -Wait; exit $p.ExitCode`)
			remains, problem := plugins()
			if e != nil || remains || problem != "" {
				report += "\nThunder plug-ins not confirmed. Allow the Windows prompt to install them. " + problem
			} else {
				report += "\nInstalled Thunder processors. Your current mix is unchanged."
			}
		}
	}
	return strings.TrimSpace(report)
}
func startAuto() {
	if busy {
		return
	}
	busy = true
	autoRunning = true
	note = "Checking components. Keep the default install folder and select your playback device."
	status = "Checking Equalizer APO and levelers..."
	window := h
	u("InvalidateRect", h, 0, 0)
	go func() { autoResult <- bootstrapRun(); user.NewProc("PostMessageW").Call(window, autoDone, 0, 0) }()
}
func autoFinish() {
	select {
	case result := <-autoResult:
		busy = false
		autoRunning = false
		syncEQ()
		refresh()
		if len(result) > 1300 {
			result = result[:1300]
		}
		note = startupSummary(result, eqPresent())
		status = note
		lastSetup = fmt.Sprintf("Equalizer APO files: %t\n%s\n%s\nEnable your playback output in Device Selector.", eqPresent(), config, result)
		if result != "" {
			showSetup()
		}
		u("InvalidateRect", h, 0, 0)
	default:
	}
}
func showSetup() { u("MessageBoxW", h, str(lastSetup), str("Thunder | Component setup"), 64) }
func openSelector() {
	for _, n := range []string{"DeviceSelector.exe", "Configurator.exe"} {
		p := filepath.Join(base, n)
		if exists(p) {
			dir := filepath.Join(base, "qt", "platforms")
			if exists(filepath.Join(dir, "qwindows.dll")) {
				result, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(h, 0, str(p), str(`-platformpluginpath "`+dir+`"`), str(base), 1)
				if result > 32 {
					return
				}
			}
			open(p)
			return
		}
	}
	startAuto()
}

var busy bool
var note string
