package main

import (
    "encoding/json"
    "errors"
    "fmt"
    "os"
    "path/filepath"
)

const (
    webviewDir = "webview"
    webFolder  = staging + "web/" // copied to where each launcher looks for it
)

// webGame is one entry of games.json, the list that the page of the launcher shows.
type webGame struct {
    ID          string            `json:"id"`
    Name        string            `json:"name"`
    Version     string            `json:"version"`
    Exe         string            `json:"exe"` // the folder for saved data has this name, as in the game itself
    Description map[string]string `json:"description"`
    Controls    map[string]string `json:"controls"`
}

// buildWebview makes the launcher in webview/ with all games compiled to WebAssembly, and its installers.
func buildWebview(windows, macos bool, games []string) error {
    app, err := loadApp(webviewDir + "/app.json")
    if err != nil {
        return err
    }
    programs := []program{{webviewDir, desktop}}
    for _, dir := range games {
        programs = append(programs, program{dir, [][2]string{{"js", "wasm"}}})
    }
    if err := prepare(app, programs, len(games)); err != nil {
        return err
    }

    fmt.Println("== The launcher and the games as WebAssembly")
    steps := []func() error{copyPage}
    if windows {
        steps = append(steps, func() error { return windowsExe(app, webviewDir) })
    }
    if macos {
        for _, arch := range []string{"amd64", "arm64"} {
            steps = append(steps, func() error { return compile(webviewDir, "darwin", arch, app.Exe, "") })
        }
    }
    list := []webGame{}
    for _, dir := range games {
        g, err := loadWebGame(dir)
        if err != nil {
            return fmt.Errorf("%s: %w", filepath.Base(dir), err)
        }
        list = append(list, g)
        file := g.ID + ".wasm"
        steps = append(steps, func() error {
            return errors.Join(compile(dir, "js", "wasm", file, ""), copyFile(webFolder+"games/"+file, target("js", "wasm", file), 0o644))
        })
    }
    if err := parallel(steps...); err != nil {
        return err
    }
    b, err := json.MarshalIndent(list, "", "  ")
    if err != nil {
        return err
    }
    if err := write(webFolder+"games.json", append(b, '\n'), 0o644); err != nil {
        return err
    }
    if windows {
        if err := os.CopyFS(staging+"windows/web", os.DirFS(webFolder)); err != nil {
            return err
        }
    }
    if macos { // the page has to be there before the .app is signed
        if err := os.CopyFS(bundle(app)+"/Contents/Resources/web", os.DirFS(webFolder)); err != nil {
            return err
        }
        if err := macApp(app); err != nil {
            return err
        }
    }
    return installers(app, webviewDir+"/installer/installer.ts", windows, macos)
}

// copyPage collects the files of the page that don't depend on the games.
func copyPage() error {
    root, err := goroot()
    if err != nil {
        return err
    }
    err = errors.Join(
        // It has to come from the same Go as the games
        copyFile(webFolder+"wasm_exec.js", filepath.Join(root, "lib", "wasm", "wasm_exec.js"), 0o644),
        copyFile(webFolder+"DotGothic16-Regular.ttf", "fonts/DotGothic16-Regular.ttf", 0o644),
    )
    for _, name := range []string{"index.html", "play.html", "files.js"} {
        err = errors.Join(err, copyFile(webFolder+name, webviewDir+"/web/"+name, 0o644))
    }
    return err
}

// loadWebGame reads the settings of a game without changing them.
func loadWebGame(dir string) (g webGame, err error) {
    app, err := loadGame(dir)
    if err != nil {
        return g, err
    }
    b, err := os.ReadFile(filepath.Join(dir, "cabinet.json"))
    if err == nil {
        err = json.Unmarshal(b, &g)
    }
    if err != nil && !errors.Is(err, os.ErrNotExist) {
        return g, fmt.Errorf("cabinet.json: %w", err)
    }
    g.ID, g.Name, g.Version, g.Exe = filepath.Base(dir), app.Name, app.Version, app.Exe
    return g, nil
}
