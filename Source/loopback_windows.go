package main

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// All COM calls stay on one thread. Separate from the UI's shared GDI pointer pool.
type audioCOM struct{ vtable *[15]uintptr }

func (c *audioCOM) invoke(slot int, args ...uintptr) int32 {
	v, _, _ := syscall.SyscallN(c.vtable[slot], append([]uintptr{uintptr(unsafe.Pointer(c))}, args...)...)
	runtime.KeepAlive(c)
	return int32(v)
}

type update struct {
	elapsed, active int
	done            bool
	result          tuneResult
	err             string
}
type job struct {
	stop   context.CancelFunc
	ch     chan update
	id     string
	latest update
}

var listening *job

func observe(ctx context.Context, id string, ears, virtual bool, out chan update) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	send := func(p update) {
		select {
		case out <- p:
		case <-ctx.Done():
		}
	}
	fail := func(stage string, hr int32) {
		send(update{done: true, err: fmt.Sprintf("%s (0x%08X). Check the Windows output.", stage, uint32(hr))})
	}
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		fail("Audio setup", int32(hr))
		return
	}
	defer ole.NewProc("CoUninitialize").Call()
	var pin runtime.Pinner
	defer pin.Unpin()
	addrOf := func(p unsafe.Pointer) uintptr { pin.Pin(p); return uintptr(p) }
	cls := syscall.GUID{Data1: 0xbcde0395, Data2: 0xe52f, Data3: 0x467c, Data4: [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	iid := syscall.GUID{Data1: 0xa95664d2, Data2: 0x9614, Data3: 0x4f35, Data4: [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	clientID := syscall.GUID{Data1: 0x1cb9ad4c, Data2: 0xdbfa, Data3: 0x4c32, Data4: [8]byte{0xb1, 0x78, 0xc2, 0xf5, 0x68, 0xa7, 0x03, 0xb2}}
	captureID := syscall.GUID{Data1: 0xc8adbd64, Data2: 0xe71e, Data3: 0x48a0, Data4: [8]byte{0xa4, 0xde, 0x18, 0x5c, 0x39, 0x5c, 0xd3, 0x17}}
	var en, dev, cl, cap *audioCOM
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(addrOf(unsafe.Pointer(&cls)), 0, 1, addrOf(unsafe.Pointer(&iid)), addrOf(unsafe.Pointer(&en)))
	if int32(hr) < 0 || en == nil {
		fail("Output list", int32(hr))
		return
	}
	defer en.invoke(2)
	endpoint, _ := syscall.UTF16PtrFromString("{0.0.0.00000000}." + strings.ToLower(id))
	if e := en.invoke(5, addrOf(unsafe.Pointer(endpoint)), addrOf(unsafe.Pointer(&dev))); e < 0 || dev == nil {
		fail("Output unavailable", e)
		return
	}
	defer dev.invoke(2)
	if e := dev.invoke(3, addrOf(unsafe.Pointer(&clientID)), 1, 0, addrOf(unsafe.Pointer(&cl))); e < 0 || cl == nil {
		fail("Audio client", e)
		return
	}
	defer cl.invoke(2)
	var fmtptr *byte
	if e := cl.invoke(8, addrOf(unsafe.Pointer(&fmtptr))); e < 0 || fmtptr == nil {
		fail("Mix format", e)
		return
	}
	defer ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(fmtptr)))
	raw := unsafe.Slice(fmtptr, 18)
	if raw[0] == 254 && raw[1] == 255 && raw[16] >= 22 {
		raw = unsafe.Slice(fmtptr, 40)
	}
	f, ok := parseMixFormat(raw)
	if !ok {
		send(update{done: true, err: "Unsupported playback format. Try stereo PCM."})
		return
	}
	// Shared render endpoint only. AUDCLNT_STREAMFLAGS_LOOPBACK.
	if e := cl.invoke(3, 0, 0x20000, 2000000, 0, uintptr(unsafe.Pointer(fmtptr)), 0); e < 0 {
		fail("Loopback unavailable", e)
		return
	}
	if e := cl.invoke(14, addrOf(unsafe.Pointer(&captureID)), addrOf(unsafe.Pointer(&cap))); e < 0 || cap == nil {
		fail("Loopback stream", e)
		return
	}
	defer cap.invoke(2)
	var data *byte
	var count, flags uint32
	dest, frames, fl := addrOf(unsafe.Pointer(&data)), addrOf(unsafe.Pointer(&count)), addrOf(unsafe.Pointer(&flags))
	if e := cl.invoke(10); e < 0 {
		fail("Playback analysis", e)
		return
	}
	defer cl.invoke(11)
	a := newSpectrum(f.rate)
	start := time.Now()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	prev := -1
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		for n := 0; n < 128; n++ {
			count = 0
			flags = 0
			data = nil
			e := cap.invoke(3, dest, frames, fl, 0, 0)
			if e < 0 {
				fail("Playback interrupted", e)
				return
			}
			if count == 0 {
				break
			}
			if flags&2 == 0 && data != nil && count <= uint32(f.rate) {
				a.packet(f, unsafe.Slice(data, int(count)*f.stride))
			}
			if e = cap.invoke(4, uintptr(count)); e < 0 {
				fail("Output changed", e)
				return
			}
		}
		sec := int(time.Since(start) / time.Second)
		if sec >= 60 {
			break
		}
		if sec != prev {
			prev = sec
			send(update{elapsed: sec, active: a.active / 10})
		}
	}
	result, valid := a.suggest(ears, virtual)
	if !valid {
		send(update{done: true, err: "Too little audio. Play sound on this output and retry Dynamic."})
		return
	}
	send(update{done: true, result: result})
}
