package play

import (
    "syscall"
    "time"
    "unsafe"
)

var (
    user32              = syscall.NewLazyDLL("user32.dll")
    enumWindows         = user32.NewProc("EnumWindows")
    isWindowVisible     = user32.NewProc("IsWindowVisible")
    getWindowThreadPID  = user32.NewProc("GetWindowThreadProcessId")
    search              struct{ pid, found uint32 } // used only by the callback. Only one search runs at a time
    visibleWindowOfProc = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
        var pid uint32
        getWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
        if visible, _, _ := isWindowVisible.Call(hwnd); pid == search.pid && visible != 0 {
            search.found = 1
            return 0 // found, so stop here
        }
        return 1
    })
)

// untilWindow returns the milliseconds until a window of the process shows, or nil if the process ends without one.
func untilWindow(pid int, started time.Time, done <-chan struct{}) *int {
    search.pid, search.found = uint32(pid), 0
    tick := time.NewTicker(5 * time.Millisecond)
    defer tick.Stop()
    for {
        enumWindows.Call(visibleWindowOfProc, 0)
        if search.found != 0 {
            ms := int(time.Since(started).Milliseconds())
            return &ms
        }
        select {
        case <-done:
            return nil
        case <-tick.C:
        }
    }
}
