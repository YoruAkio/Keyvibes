//go:build windows

package input

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

const (
	whKeyboardLL = 13
	whMouseLL    = 14

	wmKeyDown    = 0x0100
	wmKeyUp      = 0x0101
	wmSysKeyDown = 0x0104
	wmSysKeyUp   = 0x0105

	llkhfInjected        = 0x10
	llkhfLowerILInjected = 0x02
	llmhfInjected        = 0x01
	llmhfLowerILInjected = 0x02

	wmQuit = 0x0012
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procSetWindowsHookExW   = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procPeekMessageW        = user32.NewProc("PeekMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procPostThreadMessageW  = user32.NewProc("PostThreadMessageW")
	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	procGetCurrentThreadId  = kernel32.NewProc("GetCurrentThreadId")
)

type platformState struct {
	mu       sync.Mutex
	threadID uint32
	done     chan struct{}
}

type kbdLLHookStruct struct {
	vkCode      uint32
	scanCode    uint32
	flags       uint32
	time        uint32
	dwExtraInfo uintptr
}

type msllHookStruct struct {
	pt          struct{ X, Y int32 }
	mouseData   uint32
	flags       uint32
	time        uint32
	dwExtraInfo uintptr
}

type winMSG struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ X, Y int32 }
}

var activeWindowsListener atomic.Pointer[Listener]

var (
	kbdHookProc   = syscall.NewCallback(windowsKeyboardProc)
	mouseHookProc = syscall.NewCallback(windowsMouseProc)
)

func windowsKeyboardProc(nCode int, wParam, lParam uintptr) uintptr {
	if nCode >= 0 {
		if l := activeWindowsListener.Load(); l != nil {
			k := (*kbdLLHookStruct)(unsafe.Pointer(lParam))
			if k.flags&(llkhfInjected|llkhfLowerILInjected) == 0 {
				switch uint32(wParam) {
				case wmKeyDown, wmSysKeyDown:
					if l.pressKey(uint16(k.vkCode)) {
						if key := windowsVKToKey(k.vkCode); key != "" {
							if key == "77" &&
								l.anyPressed(0x11, 0xA2, 0xA3) &&
								l.anyPressed(0x12, 0xA4, 0xA5) {
								if l.hotkeyHandler != nil {
									l.hotkeyHandler("toggle_mute")
								}
							}
							if l.keyHandler != nil {
								l.keyHandler(key, true)
							}
						}
					}
				case wmKeyUp, wmSysKeyUp:
					l.releaseKey(uint16(k.vkCode))
				}
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func windowsMouseProc(nCode int, wParam, lParam uintptr) uintptr {
	if nCode >= 0 {
		if l := activeWindowsListener.Load(); l != nil {
			m := (*msllHookStruct)(unsafe.Pointer(lParam))
			if m.flags&(llmhfInjected|llmhfLowerILInjected) == 0 {
				wp := uint32(wParam)
				if btn := windowsMouseButton(wp); btn != "" {
					code := uint16(0x100)
					switch wp {
					case wmLButtonDown:
						code = 0x101
					case wmRButtonDown:
						code = 0x102
					case wmMButtonDown:
						code = 0x103
					case wmXButtonDown:
						code = 0x104 + uint16(m.mouseData>>16)
					}
					if l.debounce(code) && l.mouseHandler != nil {
						l.mouseHandler(btn, true)
					}
				}
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func (l *Listener) startPlatform() error {
	activeWindowsListener.Store(l)
	ready := make(chan error, 1)
	done := make(chan struct{})
	l.platform.mu.Lock()
	l.platform.done = done
	l.platform.mu.Unlock()

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)

		hmod, _, _ := procGetModuleHandleW.Call(0)
		kbd, _, kerr := procSetWindowsHookExW.Call(whKeyboardLL, kbdHookProc, hmod, 0)
		if kbd == 0 {
			ready <- fmt.Errorf("keyboard hook failed: %w", kerr)
			return
		}
		mouse, _, merr := procSetWindowsHookExW.Call(whMouseLL, mouseHookProc, hmod, 0)
		if mouse == 0 {
			procUnhookWindowsHookEx.Call(kbd)
			ready <- fmt.Errorf("mouse hook failed: %w", merr)
			return
		}

		// create the thread message queue before publishing the thread id so Stop can post WM_QUIT
		var msg winMSG
		procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)
		tid, _, _ := procGetCurrentThreadId.Call()
		l.platform.mu.Lock()
		l.platform.threadID = uint32(tid)
		l.platform.mu.Unlock()
		ready <- nil

		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
		procUnhookWindowsHookEx.Call(kbd)
		procUnhookWindowsHookEx.Call(mouse)
		l.platform.mu.Lock()
		l.platform.threadID = 0
		l.platform.mu.Unlock()
	}()

	if err := <-ready; err != nil {
		activeWindowsListener.CompareAndSwap(l, nil)
		return err
	}
	return nil
}

func (l *Listener) stopPlatform() {
	l.platform.mu.Lock()
	tid := l.platform.threadID
	done := l.platform.done
	l.platform.mu.Unlock()
	if tid != 0 {
		procPostThreadMessageW.Call(uintptr(tid), wmQuit, 0, 0)
	}
	if done != nil {
		<-done
	}
	activeWindowsListener.CompareAndSwap(l, nil)
}
