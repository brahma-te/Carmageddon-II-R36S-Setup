//go:build windows && !handheld

package main

import (
	"fmt"
	"os/exec"
	"syscall"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")
var bar uintptr

func wide(s string) *uint16 { return syscall.StringToUTF16Ptr(s) }
func guiInit() bool {
	user.NewProc("SetProcessDPIAware").Call()
	ole.NewProc("OleInitialize").Call(0)
	return true
}

type browseInfo struct {
	owner, root     uintptr
	display         *uint16
	text            *uint16
	flags           uint32
	callback, param uintptr
	image           int32
}

func choose() string {
	var display, path [32768]uint16
	b := browseInfo{display: &display[0], text: syscall.StringToUTF16Ptr(hint), flags: 0x51}
	item, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&b)))
	if item == 0 {
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(item)
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(item, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(path[:])
}

func message(body string, kind uintptr) uintptr {
	value, _, _ := user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(body))), uintptr(unsafe.Pointer(wide(title))), kind|0x10000)
	return value
}
func retry(msg string) bool {
	return message(msg+"\n\nRetry to choose another game folder.", 0x35) == 4
}
func begin() {
	width, height := uintptr(540), uintptr(118)
	x, _, _ := user.NewProc("GetSystemMetrics").Call(0)
	y, _, _ := user.NewProc("GetSystemMetrics").Call(1)
	bar, _, _ = user.NewProc("CreateWindowExW").Call(0x8, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("Checking the GOG folder..."))),
		0x10C00201, (x-width)/2, (y-height)/2, width, height, 0, 0, 0, 0)
	user.NewProc("UpdateWindow").Call(bar)
}
func update(p int, s string) {
	user.NewProc("SetWindowTextW").Call(bar, uintptr(unsafe.Pointer(wide(fmt.Sprintf("R36S    /    %s    %d%%", s, p)))))
	user.NewProc("UpdateWindow").Call(bar)
}
func finish() { user.NewProc("DestroyWindow").Call(bar) }
func success(path string) {
	message("Ready! Copy BOTH items in the folder that opens into the ports folder on your games card.\n\n"+path+"\n\nOn your R36S, open Ports > Carmageddon II - R36S.\nIf you already have c2r36s on the card, back it up first.", 0x40)
	_ = exec.Command("explorer.exe", path).Start()
}
