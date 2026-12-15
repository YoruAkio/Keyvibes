//go:build darwin

package input

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	kCGEventLeftMouseDown  = 1
	kCGEventRightMouseDown = 3
	kCGEventKeyDown        = 10
	kCGEventKeyUp          = 11
	kCGEventOtherMouseDown = 25

	kCGEventTapDisabledByTimeout   = 0xFFFFFFFE
	kCGEventTapDisabledByUserInput = 0xFFFFFFFF

	kCGSessionEventTap          = 1
	kCGHeadInsertEventTap       = 0
	kCGEventTapOptionListenOnly = 1

	kCGKeyboardEventAutorepeat = 8
	kCGKeyboardEventKeycode    = 9
	kCGMouseEventButtonNumber  = 3

	kCGEventFlagMaskControl   = 0x00040000
	kCGEventFlagMaskAlternate = 0x00080000
)

type platformState struct {
	mu      sync.Mutex
	runLoop uintptr
	tap     uintptr
	source  uintptr
	done    chan struct{}
}

var (
	cgLoadOnce sync.Once
	cgLoadErr  error

	cfMachPortCreateRunLoopSource func(alloc uintptr, port uintptr, order int) uintptr
	cfRunLoopGetCurrent           func() uintptr
	cfRunLoopAddSource            func(rl, src, mode uintptr)
	cfRunLoopRemoveSource         func(rl, src, mode uintptr)
	cfRunLoopRun                  func()
	cfRunLoopStop                 func(rl uintptr)
	cfRunLoopWakeUp               func(rl uintptr)
	cfRunLoopSourceSignal         func(src uintptr)
	cfRelease                     func(obj uintptr)
	cfRunLoopCommonModes          uintptr

	cgEventTapCreate             func(tap, place, options uint32, events uint64, callback, userInfo uintptr) uintptr
	cgEventTapEnable             func(tap uintptr, enable bool)
	cgEventGetIntegerValueField  func(event uintptr, field uint32) int64
	cgEventGetFlags              func(event uintptr) uint64
	cgPreflightListenEventAccess func() bool
	cgRequestListenEventAccess   func() bool
)

func loadCoreGraphics() error {
	cgLoadOnce.Do(func() {
		libCF, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL|purego.RTLD_NOW)
		if err != nil {
			cgLoadErr = err
			return
		}
		libCG, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_GLOBAL|purego.RTLD_NOW)
		if err != nil {
			cgLoadErr = err
			return
		}
		libAS, _ := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_GLOBAL|purego.RTLD_NOW)

		bindCG := func(fn any, name string) error {
			addr, err := purego.Dlsym(libCG, name)
			if err != nil && libAS != 0 {
				addr, err = purego.Dlsym(libAS, name)
			}
			if err != nil {
				return fmt.Errorf("looking up %s: %w", name, err)
			}
			purego.RegisterFunc(fn, addr)
			return nil
		}

		purego.RegisterLibFunc(&cfMachPortCreateRunLoopSource, libCF, "CFMachPortCreateRunLoopSource")
		purego.RegisterLibFunc(&cfRunLoopGetCurrent, libCF, "CFRunLoopGetCurrent")
		purego.RegisterLibFunc(&cfRunLoopAddSource, libCF, "CFRunLoopAddSource")
		purego.RegisterLibFunc(&cfRunLoopRemoveSource, libCF, "CFRunLoopRemoveSource")
		purego.RegisterLibFunc(&cfRunLoopRun, libCF, "CFRunLoopRun")
		purego.RegisterLibFunc(&cfRunLoopStop, libCF, "CFRunLoopStop")
		purego.RegisterLibFunc(&cfRunLoopWakeUp, libCF, "CFRunLoopWakeUp")
		purego.RegisterLibFunc(&cfRunLoopSourceSignal, libCF, "CFRunLoopSourceSignal")
		purego.RegisterLibFunc(&cfRelease, libCF, "CFRelease")

		p, err := purego.Dlsym(libCF, "kCFRunLoopCommonModes")
		if err != nil {
			cgLoadErr = err
			return
		}
		cfRunLoopCommonModes = *(*uintptr)(unsafe.Pointer(p))

		if err := bindCG(&cgEventTapCreate, "CGEventTapCreate"); err != nil {
			cgLoadErr = err
			return
		}
		if err := bindCG(&cgEventTapEnable, "CGEventTapEnable"); err != nil {
			cgLoadErr = err
			return
		}
		if err := bindCG(&cgEventGetIntegerValueField, "CGEventGetIntegerValueField"); err != nil {
			cgLoadErr = err
			return
		}
		if err := bindCG(&cgEventGetFlags, "CGEventGetFlags"); err != nil {
			cgLoadErr = err
			return
		}
		if err := bindCG(&cgPreflightListenEventAccess, "CGPreflightListenEventAccess"); err != nil {
			cgLoadErr = err
			return
		}
		if err := bindCG(&cgRequestListenEventAccess, "CGRequestListenEventAccess"); err != nil {
			cgLoadErr = err
			return
		}
	})
	return cgLoadErr
}

var activeDarwinListener atomic.Pointer[Listener]

var darwinEventCallback = purego.NewCallback(darwinHandleEvent)

func darwinHandleEvent(proxy, eventType, event, refcon uintptr) uintptr {
	l := activeDarwinListener.Load()
	if l == nil {
		return event
	}
	t := uint32(eventType)
	if t == kCGEventTapDisabledByTimeout || t == kCGEventTapDisabledByUserInput {
		l.platform.mu.Lock()
		tap := l.platform.tap
		l.platform.mu.Unlock()
		if tap != 0 {
			cgEventTapEnable(tap, true)
		}
		return event
	}

	switch t {
	case kCGEventKeyDown:
		keycode := uint32(cgEventGetIntegerValueField(event, kCGKeyboardEventKeycode))
		autorepeat := cgEventGetIntegerValueField(event, kCGKeyboardEventAutorepeat) != 0
		if !autorepeat && l.pressKey(uint16(keycode)) {
			if key := darwinKeycodeToKey(keycode); key != "" {
				flags := cgEventGetFlags(event)
				if key == "77" &&
					flags&kCGEventFlagMaskControl != 0 &&
					flags&kCGEventFlagMaskAlternate != 0 {
					if l.hotkeyHandler != nil {
						l.hotkeyHandler("toggle_mute")
					}
				}
				if l.keyHandler != nil {
					l.keyHandler(key, true)
				}
			}
		}
	case kCGEventKeyUp:
		keycode := uint32(cgEventGetIntegerValueField(event, kCGKeyboardEventKeycode))
		l.releaseKey(uint16(keycode))
	case kCGEventLeftMouseDown, kCGEventRightMouseDown, kCGEventOtherMouseDown:
		btn := uint32(cgEventGetIntegerValueField(event, kCGMouseEventButtonNumber))
		if l.debounce(uint16(0x200 + btn)) {
			if name := darwinMouseButton(btn); name != "" && l.mouseHandler != nil {
				l.mouseHandler(name, true)
			}
		}
	}
	return event
}

func (l *Listener) startPlatform() error {
	if err := loadCoreGraphics(); err != nil {
		return err
	}
	if !cgPreflightListenEventAccess() {
		_ = cgRequestListenEventAccess()
		return errors.New("input monitoring permission is required; enable Keyvibes in System Settings > Privacy & Security > Input Monitoring and restart")
	}
	activeDarwinListener.Store(l)
	started := make(chan error, 1)
	done := make(chan struct{})
	l.platform.mu.Lock()
	l.platform.done = done
	l.platform.mu.Unlock()

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)

		mask := uint64(1)<<kCGEventKeyDown |
			uint64(1)<<kCGEventKeyUp |
			uint64(1)<<kCGEventLeftMouseDown |
			uint64(1)<<kCGEventRightMouseDown |
			uint64(1)<<kCGEventOtherMouseDown
		tap := cgEventTapCreate(kCGSessionEventTap, kCGHeadInsertEventTap, kCGEventTapOptionListenOnly, mask, darwinEventCallback, 0)
		if tap == 0 {
			started <- errors.New("failed to create macOS event tap; check Input Monitoring permission")
			return
		}
		source := cfMachPortCreateRunLoopSource(0, tap, 0)
		if source == 0 {
			cfRelease(tap)
			started <- errors.New("failed to create event tap run loop source")
			return
		}
		rl := cfRunLoopGetCurrent()
		l.platform.mu.Lock()
		l.platform.runLoop = rl
		l.platform.tap = tap
		l.platform.source = source
		l.platform.mu.Unlock()
		cfRunLoopAddSource(rl, source, cfRunLoopCommonModes)
		cgEventTapEnable(tap, true)
		started <- nil

		cfRunLoopRun()

		cgEventTapEnable(tap, false)
		cfRunLoopRemoveSource(rl, source, cfRunLoopCommonModes)
		cfRelease(source)
		cfRelease(tap)
		l.platform.mu.Lock()
		l.platform.runLoop = 0
		l.platform.tap = 0
		l.platform.source = 0
		l.platform.mu.Unlock()
	}()

	err := <-started
	if err != nil {
		activeDarwinListener.CompareAndSwap(l, nil)
	}
	return err
}

func (l *Listener) stopPlatform() {
	l.platform.mu.Lock()
	rl := l.platform.runLoop
	src := l.platform.source
	done := l.platform.done
	l.platform.mu.Unlock()
	if rl != 0 {
		cfRunLoopStop(rl)
		if src != 0 {
			cfRunLoopSourceSignal(src)
		}
		cfRunLoopWakeUp(rl)
	}
	if done != nil {
		<-done
	}
	activeDarwinListener.CompareAndSwap(l, nil)
}
