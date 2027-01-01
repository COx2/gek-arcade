// Reversi Overdrive is a game of reversi with far too many effects, drawn with Tetra3D. Its name and version are in app.json.
package main

import (
    _ "embed"
    "encoding/json"
    "errors"
    "image"
    "log"
    "os"
    "path/filepath"

    "github.com/hajimehoshi/ebiten/v2"

    "yourgame/internal/game"
    "yourgame/internal/icon"
    "yourgame/internal/sound"
)

//go:embed app.json
var appJSON []byte

func main() {
    var app struct{ Name, Exe string }
    if err := json.Unmarshal(appJSON, &app); err != nil {
        log.Fatal(err)
    }
    // Errors go into the user's settings folder, not where the game is installed
    var dir string
    if base, err := os.UserConfigDir(); err == nil {
        dir = filepath.Join(base, app.Exe)
    }
    ebiten.SetWindowTitle(app.Name)
    ebiten.SetWindowIcon([]image.Image{icon.Draw(16), icon.Draw(32), icon.Draw(48), icon.Draw(128)})
    // Leave some room around the window on small displays
    mw, mh := ebiten.Monitor().Size()
    size := min(1, 0.85*float64(mw)/game.Width, 0.85*float64(mh)/game.Height)
    ebiten.SetWindowSize(int(game.Width*size), int(game.Height*size))
    ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
    if err := ebiten.RunGame(game.New(sound.New())); err != nil && !errors.Is(err, ebiten.Termination) {
        // A game on Windows has no standard error output, so keep the error in a file as well
        if dir != "" && os.MkdirAll(dir, 0o755) == nil {
            _ = os.WriteFile(filepath.Join(dir, "error.log"), []byte(err.Error()+"\n"), 0o644)
        }
        log.Fatal(err)
    }
}
