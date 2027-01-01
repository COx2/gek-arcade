package main

import (
    "encoding/json"
    "errors"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
)

// playSource runs arcade play in a process of its own and waits until the game ends.
// arcade play compiles the game, sets its working folder and adds the play to plays.jsonl.
func playSource(root, arcade, id string) error {
    c := exec.Command(arcade, "play", id)
    c.Dir = root
    return wait(c)
}

// playFinished runs a compiled game in a process of its own and waits until it ends. The working folder is the one of
// the game. Plays aren't recorded, and scores go where the game keeps them when it's installed by itself.
func playFinished(games, id string) error {
    dir := filepath.Join(games, id)
    var app struct{ Exe string }
    if err := load(filepath.Join(dir, "app.json"), &app); err != nil {
        return err
    }
    if app.Exe == "" || app.Exe != filepath.Base(app.Exe) {
        return fmt.Errorf("app.json has no usable exe: %q", app.Exe)
    }
    exe := filepath.Join(dir, app.Exe)
    if runtime.GOOS == "windows" {
        exe += ".exe"
    }
    c := exec.Command(exe)
    c.Dir = dir
    return wait(c)
}

// wait runs the command. If it fails, the error holds what the command wrote.
func wait(c *exec.Cmd) error {
    out, err := c.CombinedOutput()
    if err == nil {
        return nil
    }
    var exit *exec.ExitError
    if !errors.As(err, &exit) {
        return fmt.Errorf("can't start the game: %w", err)
    }
    if text := strings.TrimSpace(string(out)); text != "" {
        return errors.New(text)
    }
    return fmt.Errorf("the game crashed: %w", err)
}

// gamesFolder returns the folder of the finished games, as cmd/build lays it out around the launcher.
func gamesFolder(exe, goos string) string {
    if real, err := filepath.EvalSymlinks(exe); err == nil {
        exe = real
    }
    if goos == "darwin" { // GEK Arcade.app/Contents/MacOS/GekArcade
        return filepath.Join(filepath.Dir(filepath.Dir(exe)), "Resources", "games")
    }
    return filepath.Join(filepath.Dir(exe), "games")
}

func load(file string, v any) error {
    b, err := os.ReadFile(file)
    if err != nil {
        return err
    }
    return json.Unmarshal(b, v)
}
