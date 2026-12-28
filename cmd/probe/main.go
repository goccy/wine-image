//go:build windows

// Command probe is a Windows program that uses what the image has to
// provide: the registry, files, the user's directories, COM, windows, drawing,
// TLS and certificates.
// It prints a line for each and exits with 1 if one does not work.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	crypt32  = syscall.NewLazyDLL("crypt32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	secur32  = syscall.NewLazyDLL("secur32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
)

func main() {
	// A window's messages come to the thread that made it.
	runtime.LockOSThread()
	failed := false
	for _, probe := range []struct {
		name string
		run  func() error
	}{
		{"registry", registry},
		{"file with a Japanese name", japaneseFile},
		{"read-only file", readOnlyFile},
		{"directories of the user", userDirectories},
		{"COM", com},
		{"window and messages", window},
		{"text drawing", drawing},
		{"root certificates", rootCertificates},
		{"TLS", tls},
	} {
		if err := probe.run(); err != nil {
			failed = true
			fmt.Printf("FAIL %s: %v\n", probe.name, err)
			continue
		}
		fmt.Printf("ok   %s\n", probe.name)
	}
	if failed {
		os.Exit(1)
	}
}

func utf16(s string) uintptr {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		panic(err)
	}
	return uintptr(unsafe.Pointer(p))
}

func registry() error {
	const currentUser, allAccess, dword = 0x80000001, 0xF003F, 4
	var key uintptr
	if r, _, _ := advapi32.NewProc("RegCreateKeyExW").Call(currentUser, utf16(`Software\Probe`), 0, 0, 0,
		allAccess, 0, uintptr(unsafe.Pointer(&key)), 0); r != 0 {
		return fmt.Errorf("RegCreateKeyEx: %w", syscall.Errno(r))
	}
	value := uint32(42)
	if r, _, _ := advapi32.NewProc("RegSetValueExW").Call(key, utf16("value"), 0, dword,
		uintptr(unsafe.Pointer(&value)), 4); r != 0 {
		return fmt.Errorf("RegSetValueEx: %w", syscall.Errno(r))
	}
	var got uint32
	size := uint32(4)
	if r, _, _ := advapi32.NewProc("RegQueryValueExW").Call(key, utf16("value"), 0, 0,
		uintptr(unsafe.Pointer(&got)), uintptr(unsafe.Pointer(&size))); r != 0 {
		return fmt.Errorf("RegQueryValueEx: %w", syscall.Errno(r))
	}
	if got != value {
		return fmt.Errorf("read %d, wrote %d", got, value)
	}
	return nil
}

func japaneseFile() error {
	const name = "日本語.txt"
	dir, err := os.MkdirTemp("", "probe")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) != 1 || entries[0].Name() != name {
		return fmt.Errorf("the directory has %v", entries)
	}
	return nil
}

// readOnlyFile writes to a read-only file, which is to be refused.
func readOnlyFile() error {
	dir, err := os.MkdirTemp("", "probe")
	if err != nil {
		return err
	}
	name := filepath.Join(dir, "file")
	if err := os.WriteFile(name, []byte("x"), 0o400); err != nil {
		return err
	}
	if err := os.WriteFile(name, []byte("y"), 0o600); !errors.Is(err, os.ErrPermission) {
		return fmt.Errorf("writing to it: %v, want %v", err, os.ErrPermission)
	}
	return nil
}

// userDirectories looks for the profile of the user who runs the program, in
// which the registry has the directory for temporary files.
func userDirectories() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if want := filepath.Join(`C:\users`, os.Getenv("USERNAME")); home != want {
		return fmt.Errorf("the profile is %s, want %s", home, want)
	}
	if want := filepath.Join(home, `AppData\Local\Temp`); os.TempDir() != want {
		return fmt.Errorf("the directory for temporary files is %s, want %s", os.TempDir(), want)
	}
	_, err = os.Stat(home)
	return err
}

func com() error {
	const apartmentThreaded, inprocServer = 2, 1
	shellLink := syscall.GUID{Data1: 0x00021401, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iShellLinkW := syscall.GUID{Data1: 0x000214F9, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	if r, _, _ := ole32.NewProc("CoInitializeEx").Call(0, apartmentThreaded); int32(r) < 0 {
		return fmt.Errorf("CoInitializeEx: %#x", uint32(r))
	}
	var object uintptr
	if r, _, _ := ole32.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&shellLink)), 0, inprocServer,
		uintptr(unsafe.Pointer(&iShellLinkW)), uintptr(unsafe.Pointer(&object))); int32(r) < 0 {
		return fmt.Errorf("CoCreateInstance: %#x", uint32(r))
	}
	return nil
}

type wndClassEx struct {
	size, style                                       uint32
	proc                                              uintptr
	classExtra, windowExtra                           int32
	instance, icon, cursor, background, menu, name, _ uintptr
}

type message struct {
	window         uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

// window makes a window with a button, clicks it and waits for its message.
func window() error {
	const command, buttonClick, overlapped, child = 0x0111, 0x00F5, 0x00CF0000, 0x40000000
	defWindowProc := user32.NewProc("DefWindowProcW")
	postQuitMessage := user32.NewProc("PostQuitMessage")
	clicked := false
	proc := syscall.NewCallback(func(window uintptr, msg uint32, wParam, lParam uintptr) uintptr {
		if msg == command {
			clicked = true
			postQuitMessage.Call(0)
			return 0
		}
		r, _, _ := defWindowProc.Call(window, uintptr(msg), wParam, lParam)
		return r
	})
	class := wndClassEx{proc: proc, name: utf16("Probe")}
	class.size = uint32(unsafe.Sizeof(class))
	if r, _, err := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %w", err)
	}
	createWindow := user32.NewProc("CreateWindowExW")
	parent, _, err := createWindow.Call(0, utf16("Probe"), utf16("Probe"), overlapped, 10, 10, 300, 200, 0, 0, 0, 0)
	if parent == 0 {
		return fmt.Errorf("CreateWindowEx: %w", err)
	}
	button, _, err := createWindow.Call(0, utf16("BUTTON"), utf16("OK"), child, 10, 10, 80, 30, parent, 1, 0, 0)
	if button == 0 {
		return fmt.Errorf("CreateWindowEx of a button: %w", err)
	}
	if r, _, err := user32.NewProc("PostMessageW").Call(button, buttonClick, 0, 0); r == 0 {
		return fmt.Errorf("PostMessage: %w", err)
	}
	getMessage := user32.NewProc("GetMessageW")
	dispatchMessage := user32.NewProc("DispatchMessageW")
	for {
		var msg message
		r, _, err := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) < 0 {
			return fmt.Errorf("GetMessage: %w", err)
		}
		if r == 0 {
			break
		}
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
	if !clicked {
		return errors.New("the button's click did not arrive")
	}
	return nil
}

// drawing draws text into a bitmap, which needs a font.
func drawing() error {
	const width, height, whiteness = 200, 50, 0xFF0062
	dc, _, err := gdi32.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		return fmt.Errorf("CreateCompatibleDC: %w", err)
	}
	header := struct {
		size          uint32
		width, height int32
		planes, bits  uint16
		_             [6]uint32
	}{size: 40, width: width, height: -height, planes: 1, bits: 32}
	var pixels *[width * height]uint32
	bitmap, _, err := gdi32.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&header)), 0,
		uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bitmap == 0 {
		return fmt.Errorf("CreateDIBSection: %w", err)
	}
	gdi32.NewProc("SelectObject").Call(dc, bitmap)
	gdi32.NewProc("PatBlt").Call(dc, 0, 0, width, height, whiteness)
	gdi32.NewProc("TextOutW").Call(dc, 5, 5, utf16("Hello"), 5)
	gdi32.NewProc("GdiFlush").Call()
	for _, pixel := range pixels {
		if pixel&0xFFFFFF != 0xFFFFFF {
			return nil
		}
	}
	return errors.New("the bitmap is still white")
}

func rootCertificates() error {
	store, _, err := crypt32.NewProc("CertOpenSystemStoreW").Call(0, utf16("ROOT"))
	if store == 0 {
		return fmt.Errorf("CertOpenSystemStore: %w", err)
	}
	next := crypt32.NewProc("CertEnumCertificatesInStore")
	count := 0
	for certificate, _, _ := next.Call(store, 0); certificate != 0; certificate, _, _ = next.Call(store, certificate) {
		count++
	}
	// A CA bundle has more than a hundred; Wine has a few of its own.
	if count < 100 {
		return fmt.Errorf("the store has %d", count)
	}
	return nil
}

// tls makes the credentials of a TLS client, for which Wine opens GnuTLS.
func tls() error {
	const outbound = 2
	var credentials [2]uintptr
	var expiry int64
	if r, _, _ := secur32.NewProc("AcquireCredentialsHandleW").Call(0,
		utf16("Microsoft Unified Security Protocol Provider"), outbound, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&credentials)), uintptr(unsafe.Pointer(&expiry))); r != 0 {
		return fmt.Errorf("AcquireCredentialsHandle: %#x", uint32(r))
	}
	return nil
}
