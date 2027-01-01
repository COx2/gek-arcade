// webview is the launcher that plays all games inside its own window: a web page in the WebView of the system, with the games
// compiled to WebAssembly. It's made by arcade pack --webview, which puts the folder web next to the program:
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

    "github.com/crgimenes/glaze"
)

//go:embed app.json
var appJSON []byte

func main() {
    var app struct{ Name string }
    if err := json.Unmarshal(appJSON, &app); err != nil {
        log.Fatal(err)
    }
    if err := run(app.Name); err != nil {
        report(app.Name, err)
        log.Fatal(err)
    }
}

func run(title string) error {
    exe, err := os.Executable()
    if err != nil {
        return err
    }
    web, err := os.OpenRoot(filepath.Join(filepath.Dir(exe), "web"))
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
        return fmt.Errorf("%w\n\nThe launcher needs the Microsoft Edge WebView2 Runtime. You can get it from\n"+
            "https://developer.microsoft.com/microsoft-edge/webview2/", err)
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
    w.SetTitle(title)
    width, height := windowSize(uintptr(w.Window()))
    w.SetSize(width, height, glaze.HintNone)
    w.Navigate(scheme + "://app/index.html")
    w.Run()
    return nil
}
