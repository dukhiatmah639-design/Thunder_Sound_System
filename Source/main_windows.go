package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var ker = syscall.NewLazyDLL("kernel32.dll")

func u(s string, p ...uintptr) uintptr { a, _, _ := user.NewProc(s).Call(p...); return a }
func d(s string, p ...uintptr) uintptr { a, _, _ := gdi.NewProc(s).Call(p...); return a }
func ptr(s string) *uint16             { v, _ := syscall.UTF16PtrFromString(s); return v }

var pins []any

func addr[T any](v *T) uintptr { pins = append(pins, v); return uintptr(unsafe.Pointer(v)) }

var pool []*uint16

func str(s string) uintptr { v := ptr(s); pool = append(pool, v); return addr(v) }

var outputs []output
var current int
var lastSig string
var lastLoaded bool
var h, dc uintptr
var base = filepath.Join(os.Getenv("ProgramFiles"), "EqualizerAPO")
var config = filepath.Join(base, "config", "config.txt")
var gain [9]int
var status = "Select a playback device, then adjust and apply."

func readRegString(hKey syscall.Handle, valueName string) string {
	var buf [512]uint16
	n := uint32(len(buf) * 2)
	if syscall.RegQueryValueEx(hKey, ptr(valueName), nil, nil, (*byte)(unsafe.Pointer(&buf[0])), &n) != nil {
		return ""
	}
	return syscall.UTF16ToString(buf[:n/2])
}

func enumerateOutputs() []output {
	var list []output
	k := syscall.Handle(0)
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, ptr(`SOFTWARE\Microsoft\Windows\CurrentVersion\MMDevices\Audio\Render`), 0, syscall.KEY_READ, &k) != nil {
		return list
	}
	defer syscall.RegCloseKey(k)
	for i := uint32(0); ; i++ {
		var a [128]uint16
		n := uint32(len(a))
		if syscall.RegEnumKeyEx(k, i, &a[0], &n, nil, nil, nil, nil) != nil {
			break
		}
		id := syscall.UTF16ToString(a[:])
		if !guid.MatchString(id) {
			continue
		}
		var b, p syscall.Handle
		if syscall.RegOpenKeyEx(k, &a[0], 0, syscall.KEY_READ, &b) != nil {
			continue
		}
		var state uint32
		n = 4
		syscall.RegQueryValueEx(b, ptr("DeviceState"), nil, nil, (*byte)(unsafe.Pointer(&state)), &n)
		if (state == 1 || state == 8) && syscall.RegOpenKeyEx(b, ptr("Properties"), 0, syscall.KEY_READ, &p) == nil {
			friendly := readRegString(p, "{a45c254e-df1c-4efd-8020-67d146a850e0},14")
			connector := readRegString(p, "{a45c254e-df1c-4efd-8020-67d146a850e0},2")
			iface := readRegString(p, "{b3f8fa53-0004-438e-9003-51a46e139bfc},6")
			label := deviceLabel(id)
			if strings.Contains(strings.ToLower(iface), "ab13x") && !strings.Contains(strings.ToLower(label), "ab13x") {
				label = "AB13X USB Audio " + label
			}
			if label == "" {
				label = friendly
			}
			if label == "" {
				if connector != "" && iface != "" {
					label = connector + " (" + iface + ")"
				} else if connector != "" {
					label = connector
				} else {
					label = iface
				}
			}
			if shouldIncludeRenderEndpoint(state, iface, connector, label) {
				if label == "" {
					label = "Audio output"
				}
				display := label + "  /  " + id[1:7]
				if state == 8 {
					display = label + " [offline]  /  " + id[1:7]
				}
				list = append(list, output{name: display, id: id, active: state == 1})
			}
			syscall.RegCloseKey(p)
		}
		syscall.RegCloseKey(b)
	}
	sortOutputs(list)
	return list
}

func active() {
	outputs = enumerateOutputs()
	current = 0
	lastSig = outputsSignature(outputs)
}
func exists(path string) bool { f, e := os.Stat(path); return e == nil && !f.IsDir() }
func change(off bool, ids []string) error {
	if !exists(config) {
		return fmt.Errorf("Equalizer APO config.txt was not found. Run Setup > Check and repair components.")
	}
	orig, e := os.ReadFile(config)
	if e != nil {
		return e
	}
	data, e := updateDevices(orig, ids, gain, off)
	if e != nil {
		return e
	}
	if !off && gain[6] == 4 {
		if err := installLevel(virtualIndex); err != nil {
			return err
		}
	}
	if !off && usesPlugin(gain[7]) {
		if err := installLevel(pluginIndex(gain[7])); err != nil {
			return err
		}
	}
	temp, e := os.CreateTemp(filepath.Dir(config), "Wave-*.tmp")
	if e != nil {
		return fmt.Errorf("Cannot write config. Close Thunder and use Run as administrator. %v", e)
	}
	defer os.Remove(temp.Name())
	_, e = temp.Write(data)
	ce := temp.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	backup := config + ".wave-" + time.Now().Format("20060102-150405.000000") + ".bak"
	if e = os.WriteFile(backup, orig, 0600); e != nil {
		return e
	}
	now, e := os.ReadFile(config)
	if e != nil || !bytes.Equal(now, orig) {
		return fmt.Errorf("Config changed while saving. Try again.")
	}
	return os.Rename(temp.Name(), config)
}

type rect struct{ l, t, r, b int32 }

type fontKey struct{ size, weight int }

var brushCache = map[int]uintptr{}
var fontCache = map[fontKey]uintptr{}

func cachedBrush(c int) uintptr {
	if br, ok := brushCache[c]; ok && br != 0 {
		return br
	}
	br := d("CreateSolidBrush", rgb(c))
	if br != 0 {
		brushCache[c] = br
	}
	return br
}
func cachedFont(size, weight int) uintptr {
	k := fontKey{size, weight}
	if f, ok := fontCache[k]; ok && f != 0 {
		return f
	}
	f := d("CreateFontW", uintptr(-size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, str("Segoe UI"))
	if f != 0 {
		fontCache[k] = f
	}
	return f
}
func releaseGDICache() {
	for c, br := range brushCache {
		d("DeleteObject", br)
		delete(brushCache, c)
	}
	for k, f := range fontCache {
		d("DeleteObject", f)
		delete(fontCache, k)
	}
}
func rgb(c int) uintptr { return uintptr(c>>16 | (c&255)<<16 | (c & 0xff00)) }
func box(x, y, w, z, c int) {
	r := rect{int32(x), int32(y), int32(x + w), int32(y + z)}
	u("FillRect", dc, addr(&r), cachedBrush(c))
}
func label(x, y, w, size, weight, c int, s string, center bool) {
	font := cachedFont(size, weight)
	old := d("SelectObject", dc, font)
	d("SetTextColor", dc, rgb(c))
	d("SetBkMode", dc, 1)
	r := rect{int32(x), int32(y), int32(x + w), int32(y + size + 9)}
	flags := uintptr(0x8024 | 0x800)
	if center {
		flags++
	}
	u("DrawTextW", dc, str(s), 0xffffffff, addr(&r), flags)
	d("SelectObject", dc, old)
}

const (
	bg    = 0x191919
	panel = 0x242424
	muted = 0x9c9fa4
	white = 0xeceef1
	mint  = 0xf5c518
	btn   = 0x2b394e
)

type hit struct {
	x, y, w, z int
	run        func()
}

var items []hit

func dirty() { draft = true; status = "Unsaved changes. Apply to hear this mix." }
func save(off, all bool) {
	if !off && all && gain[7] >= 3 {
		status = "Apply Speaker presets to one speaker output at a time."
		return
	}
	if len(outputs) == 0 {
		status = "Connect a device and refresh first."
		return
	}
	if !off && !outputs[current].active {
		status = "Connect your selected output first."
		return
	}
	if !off && gain[7] == 26 && (headphone(outputs[current]) || gain[6] == 4) {
		gain[7] = 27
	}
	ids := []string{outputs[current].id}
	target := outputs[current].name
	if all {
		ids = nil
		target = "all active connected outputs:"
		for _, o := range outputs {
			if !o.active {
				continue
			}
			ids = append(ids, o.id)
			target += "\n" + o.name
		}
		if len(ids) == 0 {
			status = "No active connected devices found."
			return
		}
	}
	msg := "Apply to " + target + "?\n\nLower playback volume first. Boost can distort. This backs up config.txt."
	if !off && (gain[7] == 27 || gain[7] == 25 || gain[7] == 20) {
		msg += "\n\nThis profile can be louder than Thunder 2.3. Start with low volume."
	}
	if gain[6] == 4 {
		msg += "\n\nVirtual Stereo is enabled for headphones."
	}
	if usesPlugin(gain[7]) {
		msg += "\n\nEnable the " + levelNames[gain[7]] + " audio processor? Thunder will place its x64 audio plug-in in the Equalizer APO VSTPlugins folder. Turn other levelers off first."
	}
	if off {
		msg = "Remove Thunder settings from " + target + "?"
	}
	if u("MessageBoxW", h, str(msg), str("Thunder"), 0x134) != 6 {
		return
	}
	before := gain
	if e := change(off, ids); e != nil {
		u("MessageBoxW", h, str(e.Error()), str("Thunder"), 48)
		return
	}
	loadDevice()
	status = "Mix saved for this output. Verify by listening at low volume."
	if off {
		gain = before
		status = "Removed this mix. Other output profiles are preserved."
	}
}

type wc struct {
	style                                 uint32
	proc                                  uintptr
	extra, extra2                         int32
	inst, icon, cursor, brush, menu, name uintptr
}

func wnd(w, msg, a, b uintptr) uintptr {
	switch msg {
	case autoDone:
		autoFinish()
		return 0
	case 275:
		if a == 2 {
			pollDynamic()
			return 0
		} // WM_TIMER: auto-detect USB IEM (AB13X) and Bluetooth connect/disconnect
		if a == 1 && !busy && listening == nil {
			next := enumerateOutputs()
			sig := outputsSignature(next)
			if sig != lastSig {
				hadAB13X := false
				for _, o := range outputs {
					if o.active && isAB13X(o) {
						hadAB13X = true
						break
					}
				}
				refresh()
				hasAB13X := false
				for _, o := range outputs {
					if o.active && isAB13X(o) {
						hasAB13X = true
						break
					}
				}
				if !hadAB13X && hasAB13X {
					if i := usbIndex(outputs); i >= 0 {
						current = i
						loadDevice()
					}
					status = "AB13X detected. Check Windows output and Device Selector."
					note = "AB13X USB Audio detected."
				}
				u("InvalidateRect", w, 0, 0)
			}
		}
		return 0
	case 2:
		stopDynamic()
		releaseGDICache()
		u("KillTimer", w, 1)
		u("PostQuitMessage", 0)
		return 0
	case 5:
		u("InvalidateRect", w, 0, 0)
		return 0
	case 20:
		return 1
	case 15:
		var ps [100]uintptr
		defer runtime.KeepAlive(&ps)
		orig := u("BeginPaint", w, addr(&ps))
		dc = d("CreateCompatibleDC", orig)
		var client rect
		u("GetClientRect", w, addr(&client))
		cw, ch := int(client.r), int(client.b)
		if cw < 1 || ch < 1 {
			d("DeleteDC", dc)
			u("EndPaint", w, addr(&ps))
			return 0
		}
		zoom = min(cw*1000/880, ch*1000/570)
		if zoom < 1 {
			zoom = 1
		}
		marginX = (cw*1000/zoom - 880) / 2
		marginY = (ch*1000/zoom - 570) / 2
		bmp := d("CreateCompatibleBitmap", orig, uintptr(cw), uintptr(ch))
		prev := d("SelectObject", dc, bmp)
		pool = nil
		pins = nil
		snap := d("SaveDC", dc)
		d("SetMapMode", dc, 8)
		d("SetWindowExtEx", dc, 1000, 1000, 0)
		d("SetViewportExtEx", dc, uintptr(zoom), uintptr(zoom), 0)
		d("SetViewportOrgEx", dc, uintptr(marginX*zoom/1000), uintptr(marginY*zoom/1000), 0)
		paint()
		d("RestoreDC", dc, snap)
		d("BitBlt", orig, 0, 0, uintptr(cw), uintptr(ch), dc, 0, 0, 0xcc0020)
		d("SelectObject", dc, prev)
		d("DeleteObject", bmp)
		d("DeleteDC", dc)
		u("EndPaint", w, addr(&ps))
		return 0
	case 513:
		if autoRunning {
			return 0
		}
		if !studio || listening != nil || idle() {
			return 0
		}
		x, y := pointer(b)
		for i := 0; i < 6; i++ {
			graphDrag = studio && i > 0 && y >= 158 && y <= 305
			if x >= 100+i*135 && x <= 177+i*135 && (graphDrag || studio && y >= 340 && y <= 433) {
				drag = i
				u("SetCapture", w)
				adjust(y)
				return 0
			}
		}
		return 0
	case 512:
		if drag >= 0 {
			_, y := pointer(b)
			adjust(y)
		}
		return 0
	case 533:
		drag = -1
		return 0
	case 514:
		if autoRunning {
			return 0
		}
		if drag >= 0 {
			drag = -1
			u("ReleaseCapture")
			return 0
		}
		x, y := pointer(b)
		for _, v := range items {
			if x >= v.x && x < v.x+v.w && y >= v.y && y < v.y+v.z {
				v.run()
				u("InvalidateRect", w, 0, 0)
				break
			}
		}
		return 0
	}
	return u("DefWindowProcW", w, msg, a, b)
}
func main() {
	runtime.LockOSThread()
	syncEQ()
	if len(os.Args) == 2 && os.Args[1] == "--wave-plugins" {
		if !strings.EqualFold(base, filepath.Join(os.Getenv("ProgramFiles"), "EqualizerAPO")) {
			os.Exit(2)
		}
		os.Exit(pluginHelper())
	}
	if dpi := user.NewProc("SetProcessDpiAwarenessContext"); dpi.Find() == nil {
		dpi.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	}
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 6)
	if int32(hr) >= 0 {
		defer ole.NewProc("CoUninitialize").Call()
	}
	refresh()
	if i := usbIndex(outputs); i >= 0 {
		current = i
		loadDevice()
	}
	inst, _, _ := ker.NewProc("GetModuleHandleW").Call(0)
	cls := wc{proc: syscall.NewCallback(wnd), inst: inst, icon: u("LoadIconW", inst, 1), cursor: u("LoadCursorW", 0, 32512), name: str("WaveAudioWindow")}
	if u("RegisterClassW", addr(&cls)) == 0 {
		return
	}
	r := rect{0, 0, 880, 570}
	style := uintptr(0xcf0000)
	u("AdjustWindowRect", addr(&r), style, 0)
	h = u("CreateWindowExW", 0, cls.name, str("Thunder 2.4"), style, 0x80000000, 0, uintptr(r.r-r.l), uintptr(r.b-r.t), 0, 0, inst, 0)
	if h == 0 {
		return
	}
	dark := uint32(1)
	attr := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if attr.Find() == nil {
		attr.Call(h, 20, addr(&dark), 4)
	}
	u("ShowWindow", h, 3)
	if missing, problem := plugins(); len(os.Args) == 1 && (!eqPresent() || missing || problem != "") {
		startAuto()
	}
	u("SetTimer", h, 1, 5000, 0)
	var m [12]uintptr
	defer runtime.KeepAlive(&m)
	for int32(u("GetMessageW", addr(&m), 0, 0, 0)) > 0 {
		u("TranslateMessage", addr(&m))
		u("DispatchMessageW", addr(&m))
	}
}
