package main

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

const apoURL = "https://sourceforge.net/projects/equalizerapo/"

var ole = syscall.NewLazyDLL("ole32.dll")

func clipboardURL() bool {
	if u("OpenClipboard", h) == 0 {
		return false
	}
	defer u("CloseClipboard")
	b, _ := syscall.UTF16FromString(apoURL)
	mem, _, _ := ker.NewProc("GlobalAlloc").Call(2, uintptr(2*len(b)))
	if mem == 0 {
		return false
	}
	p, _, _ := ker.NewProc("GlobalLock").Call(mem)
	if p != 0 {
		ker.NewProc("RtlMoveMemory").Call(p, addr(&b[0]), uintptr(len(b)*2))
		ker.NewProc("GlobalUnlock").Call(mem)
		if u("EmptyClipboard") != 0 && u("SetClipboardData", 13, mem) != 0 {
			return true
		}
	}
	ker.NewProc("GlobalFree").Call(mem)
	return false
}
func getEQ() {
	switch choices([]string{"Open Equalizer APO download page", "Copy download link", "Show address for manual download"}, -1) {
	case 0:
		open(apoURL)
	case 1:
		if clipboardURL() {
			status = "Link copied. Paste it into your browser with Ctrl + V."
		} else {
			manual()
		}
	case 2:
		manual()
	}
}
func manual() {
	status = apoURL
	u("MessageBoxW", h, str("Open this address in your browser:\n\n"+apoURL+"\n\nYou can also use the link in START.txt."), str("Equalizer APO download"), 64)
}
func open(target string) {
	v, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(h, 0, str(target), 0, 0, 1)
	if v > 32 {
		return
	}
	if target == apoURL {
		if u("MessageBoxW", h, str("Windows could not open the browser. Copy the address to the clipboard?\n\n"+apoURL), str("Equalizer APO"), 0x24) == 6 && clipboardURL() {
			status = "Link copied. Paste it into your browser with Ctrl + V."
			return
		}
		manual()
		return
	}
	status = fmt.Sprintf("Windows open error %d. Check the app or file association.", v)
}

type comObject struct{ table *[9]uintptr }

func (c *comObject) call(i int, args ...uintptr) bool {
	result, _, _ := syscall.SyscallN(c.table[i], append([]uintptr{addr(c)}, args...)...)
	return int32(result) >= 0
}
func deviceLabel(id string) string {
	var cls = syscall.GUID{Data1: 0xbcde0395, Data2: 0xe52f, Data3: 0x467c, Data4: [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	var iid = syscall.GUID{Data1: 0xa95664d2, Data2: 0x9614, Data3: 0x4f35, Data4: [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	var en, dev, props *comObject
	result, _, _ := ole.NewProc("CoCreateInstance").Call(addr(&cls), 0, 1, addr(&iid), addr(&en))
	if int32(result) < 0 || en == nil {
		return ""
	}
	defer en.call(2)
	if !en.call(5, str("{0.0.0.00000000}."+strings.ToLower(id)), addr(&dev)) || dev == nil {
		return ""
	}
	defer dev.call(2)
	if !dev.call(4, 0, addr(&props)) || props == nil {
		return ""
	}
	defer props.call(2)
	key := struct {
		fmtid syscall.GUID
		pid   uint32
	}{syscall.GUID{Data1: 0xa45c254e, Data2: 0xdf1c, Data3: 0x4efd, Data4: [8]byte{0x80, 0x20, 0x67, 0xd1, 0x46, 0xa8, 0x50, 0xe0}}, 14}
	var v struct {
		kind     uint16
		reserved [3]uint16
		txt      *uint16
		extra    uintptr
	}
	if !props.call(5, addr(&key), addr(&v)) {
		return ""
	}
	defer ole.NewProc("PropVariantClear").Call(addr(&v))
	if v.kind != 31 || v.txt == nil {
		return ""
	}
	n := 0
	for n < 1024 && *(*uint16)(unsafe.Add(unsafe.Pointer(v.txt), n*2)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(v.txt, n))
}
