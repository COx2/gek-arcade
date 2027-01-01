package main

import (
    "os/exec"

    "github.com/crgimenes/glaze"
    "github.com/crgimenes/glaze/menu"
    "github.com/ebitengine/purego/objc"
)

// startHint says what may be missing if the window can't open. WKWebView is a part of macOS.
const startHint = ""

// fullscreen uses the full screen of macOS. The window can also enter and leave it by its green button, so look at the window
// instead of remembering.
type fullscreen struct{ window uintptr }

func (f *fullscreen) set(on bool) {
    const fullScreen = 1 << 14 // NSWindowStyleMaskFullScreen
    w := objc.ID(f.window)
    if now := objc.Send[uint](w, objc.RegisterName("styleMask"))&fullScreen != 0; now != on {
        w.Send(objc.RegisterName("toggleFullScreen:"), objc.ID(0))
    }
}

// windowSize is in points, so the scale of the display doesn't matter.
func windowSize(window uintptr) (width, height int) {
    screen := objc.ID(window).Send(objc.RegisterName("screen"))
    if screen == 0 {
        return pageWidth, pageHeight
    }
    room := objc.Send[struct{ X, Y, Width, Height float64 }](screen, objc.RegisterName("visibleFrame"))
    return fit(1, int(room.Width), int(room.Height))
}

// addMenu makes the menu bar. Without it, not even ⌘Q works.
func addMenu(title string, w glaze.WebView) error {
    page := func(js string) func() { return func() { w.Eval(js) } }
    _, err := menu.Set([]menu.Item{
        {Title: title, Submenu: []menu.Item{
            {Title: "Hide " + title, Shortcut: "cmd+h", Selector: "hide:"},
            {Separator: true},
            {Title: "Quit " + title, Shortcut: "cmd+q", Selector: "terminate:"},
        }},
        {Title: "Game", Submenu: []menu.Item{
            {Title: "Back to Games", Shortcut: "cmd+[", OnClick: page(`stop("")`)},
            {Title: "Full Screen", Shortcut: "ctrl+cmd+f", OnClick: page("fullScreen(!full)")},
        }},
        {Title: "Window", Submenu: []menu.Item{
            {Title: "Minimize", Shortcut: "cmd+m", Selector: "performMiniaturize:"},
            {Title: "Close", Shortcut: "cmd+w", Selector: "performClose:"},
        }},
    }, menu.Options{})
    return err
}

// report shows why the launcher can't start, because an .app has no standard error output that anyone sees.
func report(title string, err error) {
    _ = exec.Command("osascript", "-e", "on run argv", "-e", "display alert (item 1 of argv) message (item 2 of argv) as critical",
        "-e", "end run", title, "The launcher can't start:\n"+err.Error()).Run()
}
