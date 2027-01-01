// launcher lists games to choose and play. It works in two ways:
//
//    launcher <root of the repository> <arcade executable>    for developers, started by arcade without a command.
//                                                             Plays the sources in cabinets/.
//    GekArcade                                                for everyone, made by arcade pack.
//                                                             Plays the finished programs in the folder games.
package main

import (
    _ "embed"
    "encoding/json"
    "errors"
    "image"
    "log"
    "os"
    "path/filepath"
    "runtime"

    "github.com/hajimehoshi/ebiten/v2"

    "gek-arcade/launcher/internal/icon"
)

//go:embed app.json
var appJSON []byte

func main() {
    var app struct{ Name, Exe string }
    if err := json.Unmarshal(appJSON, &app); err != nil {
        log.Fatal(err)
    }
    if err := run(app.Name); err != nil && !errors.Is(err, ebiten.Termination) {
        // An installed launcher on Windows has no standard error output, so keep the error in a file as well
        if base, e := os.UserConfigDir(); e == nil && len(os.Args) == 1 {
            dir := filepath.Join(base, app.Exe)
            if os.MkdirAll(dir, 0o755) == nil {
                _ = os.WriteFile(filepath.Join(dir, "error.log"), []byte(err.Error()+"\n"), 0o644)
            }
        }
        log.Fatal(err)
    }
}

func run(title string) error {
    var m *menu
    switch len(os.Args) {
    case 1:
        exe, err := os.Executable()
        if err != nil {
            return err
        }
        dir := gamesFolder(exe, runtime.GOOS)
        m = newMenu(
            func() ([]cabinet, error) { return scan(dir) },
            func(id string) error { return playFinished(dir, id) },
        )
    case 3:
        root, arcade := os.Args[1], os.Args[2]
        m = newMenu(
            func() ([]cabinet, error) { return scan(filepath.Join(root, "cabinets")) },
            func(id string) error { return playSource(root, arcade, id) },
        )
    default:
        return errors.New("please start the launcher with arcade")
    }
    ebiten.SetWindowTitle(title)
    ebiten.SetWindowIcon([]image.Image{icon.Draw(16), icon.Draw(32), icon.Draw(48), icon.Draw(128)})
    ebiten.SetWindowSize(width, height)
    ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
    return ebiten.RunGame(&screen{menu: m})
}
