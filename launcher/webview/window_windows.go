package main

import (
    "unsafe"

    "github.com/crgimenes/glaze"
    "golang.org/x/sys/windows"
)

// startHint says what may be missing if the window can't open.
const startHint = "\n\nThe launcher needs the Microsoft Edge WebView2 Runtime. You can get it from\n" +
    "https://developer.microsoft.com/microsoft-edge/webview2/"

var (
    user32             = windows.NewLazySystemDLL("user32.dll")
    getDpiForWindow    = user32.NewProc("GetDpiForWindow")
    getMonitorInfo     = user32.NewProc("GetMonitorInfoW")
    getWindowLong      = user32.NewProc("GetWindowLongPtrW")
    getWindowPlacement = user32.NewProc("GetWindowPlacement")
    monitorFromWindow  = user32.NewProc("MonitorFromWindow")
    setWindowLong      = user32.NewProc("SetWindowLongPtrW")
    setWindowPlacement = user32.NewProc("SetWindowPlacement")
    setWindowPos       = user32.NewProc("SetWindowPos")
)

type rect struct{ left, top, right, bottom int32 }

type monitorInfo struct {
    size          uint32
    monitor, work rect
    flags         uint32
}

type windowPlacement struct {
    size, flags, show uint32
    points            [4]int32
    normal            rect
}

func monitorOf(window uintptr) monitorInfo {
    const nearest = 2 // MONITOR_DEFAULTTONEAREST
    m := monitorInfo{}
    m.size = uint32(unsafe.Sizeof(m))
    handle, _, _ := monitorFromWindow.Call(window, nearest)
    getMonitorInfo.Call(handle, uintptr(unsafe.Pointer(&m)))
    return m
}

// fullscreen makes the window cover the whole display, and brings it back.
type fullscreen struct {
    window uintptr
    on     bool
    style  uintptr
    place  windowPlacement
}

func (f *fullscreen) set(on bool) {
    const (
        style            = ^uintptr(15) // GWL_STYLE, which is -16
        overlappedWindow = 0x00CF0000   // WS_OVERLAPPEDWINDOW: the title bar and the borders
        frameChanged     = 0x0020       // SWP_FRAMECHANGED
        noMoveSizeZOrder = 0x0001 | 0x0002 | 0x0004
    )
    if on == f.on {
        return
    }
    f.on = on
    if !on {
        setWindowLong.Call(f.window, style, f.style)
        setWindowPlacement.Call(f.window, uintptr(unsafe.Pointer(&f.place)))
        setWindowPos.Call(f.window, 0, 0, 0, 0, 0, noMoveSizeZOrder|frameChanged)
        return
    }
    f.style, _, _ = getWindowLong.Call(f.window, style)
    f.place.size = uint32(unsafe.Sizeof(f.place))
    getWindowPlacement.Call(f.window, uintptr(unsafe.Pointer(&f.place)))
    r := monitorOf(f.window).monitor
    setWindowLong.Call(f.window, style, f.style&^overlappedWindow)
    setWindowPos.Call(f.window, 0, uintptr(r.left), uintptr(r.top), uintptr(r.right-r.left), uintptr(r.bottom-r.top), frameChanged)
}

func windowSize(window uintptr) (width, height int) {
    scale := 1.0
    if dpi, _, _ := getDpiForWindow.Call(window); dpi > 0 {
        scale = float64(dpi) / 96
    }
    work := monitorOf(window).work
    if work.right == work.left {
        return fit(scale, pageWidth, pageHeight)
    }
    return fit(scale, int(work.right-work.left), int(work.bottom-work.top))
}

// addMenu does nothing: a window on Windows needs no menu bar.
func addMenu(string, glaze.WebView) error { return nil }

// report shows why the launcher can't start, because a program with a window has no standard error output.
func report(title string, err error) {
    t, _ := windows.UTF16PtrFromString("The launcher can't start:\n" + err.Error())
    c, _ := windows.UTF16PtrFromString(title)
    windows.MessageBox(0, t, c, windows.MB_ICONERROR)
}
