// launcher lists the games in cabinets/ to choose and play. arcade starts it when called without arguments.
//
//    launcher <root of the repository> <arcade executable>
package main

import (
    "errors"
    "fmt"
    "log"
    "os"
    "os/exec"
    "strings"

    "github.com/hajimehoshi/ebiten/v2"
)

func main() {
    if len(os.Args) != 3 {
        log.Fatal("please start the launcher with arcade")
    }
    root, arcade := os.Args[1], os.Args[2]
    m := newMenu(
        func() ([]cabinet, error) { return scan(root) },
        func(id string) error { return play(root, arcade, id) },
    )
    ebiten.SetWindowTitle("gek-arcade")
    ebiten.SetWindowSize(width, height)
    ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
    if err := ebiten.RunGame(&screen{menu: m}); err != nil && !errors.Is(err, ebiten.Termination) {
        log.Fatal(err)
    }
}

// play runs arcade play in a process of its own and waits until the game ends.
// arcade play compiles the game, sets its working folder and adds the play to plays.jsonl.
func play(root, arcade, id string) error {
    c := exec.Command(arcade, "play", id)
    c.Dir = root
    out, err := c.CombinedOutput()
    if err == nil {
        return nil
    }
    if text := strings.TrimSpace(string(out)); text != "" {
        return errors.New(text)
    }
    return fmt.Errorf("arcade play: %w", err)
}
