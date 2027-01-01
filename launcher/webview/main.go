// webview is the launcher that plays all games inside its own window: a web page in the WebView of the system, with the games
// compiled to WebAssembly. It's made by arcade pack --webview, which puts the folder web next to the program, or into the Resources of the .app on macOS:
//
//    index.html, play.html, files.js    from the folder web here
//    wasm_exec.js                       from Go
//    games.json, games/<ID>.wasm        the list of the games, and the games
package main

import (
    _ "embed"
    "encoding/json"
    "fmt"
    "log"
    "os"
    "path/filepath"
    "runtime"

    "github.com/crgimenes/glaze"
)

//go:embed app.json
var appJSON []byte

// The window has to be made on the first thread of the program on macOS, and the main function stays there only with this.
func init() { runtime.LockOSThread() }

func main() {
    var app struct{ Name, Exe string }
    if err := json.Unmarshal(appJSON, &app); err != nil {
        log.Fatal(err)
    }
    if err := run(app.Name); err != nil {
        if base, e := os.UserConfigDir(); e == nil {
            dir := filepath.Join(base, app.Exe)
            if os.MkdirAll(dir, 0o755) == nil {
                _ = os.WriteFile(filepath.Join(dir, "error.log"), []byte(err.Error()+"\n"), 0o644)
            }
        }
        report(app.Name, err)
        log.Fatal(err)
    }
}

// webFolder returns the folder of the page, as cmd/build lays it out around the program.
func webFolder(exe, goos string) string {
    if real, err := filepath.EvalSymlinks(exe); err == nil {
        exe = real
    }
    if goos == "darwin" { // GEK Arcade WebView.app/Contents/MacOS/GekArcadeWebView
        return filepath.Join(filepath.Dir(filepath.Dir(exe)), "Resources", "web")
    }
    return filepath.Join(filepath.Dir(exe), "web")
}

func run(title string) error {
    exe, err := os.Executable()
    if err != nil {
        return err
    }
    web, err := os.OpenRoot(webFolder(exe, runtime.GOOS))
    if err != nil {
        return err
    }
    defer web.Close()
    base, err := os.UserConfigDir()
    if err != nil {
        return err
    }
    saved, err := newSaves(web.FS(), base)
    if err != nil {
        return err
    }

    // The page comes from a scheme of its own, so no port is open to other programs
    w, err := glaze.NewWithOptions(glaze.Options{SchemeHandlers: map[string]glaze.SchemeHandler{scheme: serve(web.FS())}})
    if err != nil {
        return fmt.Errorf("%w%s", err, startHint)
    }
    defer w.Destroy()
    full := fullscreen{window: uintptr(w.Window())}
    for name, f := range map[string]any{
        "loadSaves":     saved.load,
        "writeSave":     saved.write,
        "removeSave":    saved.remove,
        "setFullscreen": func(on bool) error { w.Dispatch(func() { full.set(on) }); return nil },
    } {
        if err := w.Bind(name, f); err != nil {
            return err
        }
    }
    if err := addMenu(title, w); err != nil {
        return err
    }
    w.SetTitle(title)
    width, height := windowSize(uintptr(w.Window()))
    w.SetSize(width, height, glaze.HintNone)
    w.Navigate(scheme + "://app/index.html")
    w.Run()
    return nil
}
