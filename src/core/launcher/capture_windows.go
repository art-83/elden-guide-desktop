package launcher

import (
	"runtime"
	"unsafe"

	"github.com/art-83/elden-guide-desktop/src/models"
	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")
)

func captureWindow(library string) (models.GameFrame, error) {
	for _, pid := range processes() {
		if !loaded(pid, library) {
			continue
		}
		hwnd, _, _ := user32.NewProc("GetTopWindow").Call(0)
		next := user32.NewProc("GetWindow")
		for i := 0; hwnd != 0 && i < 4096; i++ {
			if gameWindow(hwnd, pid) {
				return captureClient(hwnd, pid)
			}
			hwnd, _, _ = next.Call(hwnd, 2)
		}
	}
	return models.GameFrame{}, errCapture
}

func gameWindow(hwnd uintptr, pid uint32) bool {
	var owner uint32
	h := windows.HWND(hwnd)
	windows.GetWindowThreadProcessId(h, &owner)
	if owner != pid || !windows.IsWindowVisible(h) {
		return false
	}
	minimized, _, _ := user32.NewProc("IsIconic").Call(hwnd)
	if minimized != 0 {
		return false
	}
	var text [256]uint16
	user32.NewProc("GetWindowTextW").Call(hwnd, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)))
	return gameTitle(windows.UTF16ToString(text[:]))
}

func captureClient(hwnd uintptr, pid uint32) (models.GameFrame, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var empty models.GameFrame
	var rect windows.Rect
	ok, _, _ := user32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	frame := models.GameFrame{Width: int(rect.Right), Height: int(rect.Bottom)}
	if ok == 0 || !frame.ValidSize() {
		return empty, errCapture
	}
	dc, _, _ := gdi32.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		return empty, errCapture
	}
	defer gdi32.NewProc("DeleteDC").Call(dc)
	// BITMAPINFOHEADER for a top-down, uncompressed 32-bit DIB.
	header := [10]int32{40, rect.Right, -rect.Bottom, 32<<16 | 1}
	var bits unsafe.Pointer
	bitmap, _, _ := gdi32.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return empty, errCapture
	}
	defer gdi32.NewProc("DeleteObject").Call(bitmap)
	selectObject := gdi32.NewProc("SelectObject")
	previous, _, _ := selectObject.Call(dc, bitmap)
	if previous == 0 || bits == nil {
		return empty, errCapture
	}
	defer selectObject.Call(dc, previous)
	if !gameWindow(hwnd, pid) {
		return empty, errCapture
	}
	pixels := unsafe.Slice((*byte)(bits), frame.Width*frame.Height*4)
	clear(pixels)
	// PW_CLIENTONLY | PW_RENDERFULLCONTENT. No screen DC fallback.
	ok, _, _ = user32.NewProc("PrintWindow").Call(hwnd, dc, 3)
	if ok == 0 || !gameWindow(hwnd, pid) {
		return empty, errCapture
	}
	gdi32.NewProc("GdiFlush").Call()
	frame.Pixels = append([]byte(nil), pixels...)
	return frame, nil
}
