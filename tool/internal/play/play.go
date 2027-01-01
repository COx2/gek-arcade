// Package play runs a game in a process of its own, and measures its startup and play time.
package play

import (
    "encoding/json"
    "errors"
    "fmt"
    "math"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "time"

    "gek-arcade/tool/internal/cabinet"
    "gek-arcade/tool/internal/toolchain"
)

// Compile builds the game into .toolchain/. It's separate from the build for sharing, and doesn't change the folder of the game.
func Compile(t *toolchain.Toolchain, id string) (string, error) {
    exe := t.Dir("bin", "cabinets", id)
    if runtime.GOOS == "windows" {
        exe += ".exe"
    }
    c := t.Command(cabinet.Dir(t.Root, id), "go", "build", "-buildvcs=false", "-trimpath", "-ldflags", "-s -w", "-o", exe, ".")
    c.Stdout, c.Stderr = os.Stderr, os.Stderr
    if err := c.Run(); err != nil {
        return "", fmt.Errorf("can't compile the game: %w", err)
    }
    return exe, nil
}

// Result is the result of one play.
type Result struct {
    Started   time.Time
    Seconds   float64
    StartupMS *int // from the start of the process until its window shows. nil if it can't be measured
    ExitCode  int  // -1 if the game didn't start
}

// Run starts the game and waits for its end. The working folder is the root of the game.
func Run(root, id, exe string) (Result, error) {
    data := filepath.Join(root, ".local", "userdata", id)
    if err := os.MkdirAll(data, 0o755); err != nil {
        return Result{}, err
    }
    c := exec.Command(exe)
    c.Dir = cabinet.Dir(root, id)
    c.Env = saveIn(os.Environ(), data, runtime.GOOS)
    c.Stdout, c.Stderr = os.Stdout, os.Stderr

    r := Result{Started: time.Now(), ExitCode: -1}
    if err := c.Start(); err != nil {
        return r, fmt.Errorf("can't start the game: %w", err)
    }
    done := make(chan struct{})
    startup := make(chan *int, 1)
    go func() { startup <- untilWindow(c.Process.Pid, r.Started, done) }()
    err := c.Wait()
    r.Seconds = math.Round(time.Since(r.Started).Seconds()*10) / 10
    close(done)
    r.StartupMS = <-startup
    r.ExitCode = c.ProcessState.ExitCode()
    if err != nil {
        return r, fmt.Errorf("the game crashed: %w", err)
    }
    return r, nil
}

// saveIn makes os.UserConfigDir() point into data, so that playing from arcade leaves nothing outside the repository.
func saveIn(env []string, data, goos string) []string {
    key := "HOME"
    if goos == "windows" {
        key = "APPDATA"
    }
    var out []string
    for _, kv := range env {
        if k, _, _ := strings.Cut(kv, "="); k != key && !(goos == "windows" && strings.EqualFold(k, key)) {
            out = append(out, kv)
        }
    }
    return append(out, key+"="+data)
}

// Log adds a play from the launcher to .local/plays.jsonl. It's never sent anywhere.
func Log(root, id string, r Result, playErr error) error {
    result := "ok"
    if r.ExitCode < 0 && r.Seconds == 0 {
        result = "start_failed"
    } else if playErr != nil {
        result = "crashed"
    }
    line, err := json.Marshal(struct {
        Game      string    `json:"game"`
        StartedAt time.Time `json:"started_at"`
        Seconds   float64   `json:"seconds"`
        Result    string    `json:"result"`
        ExitCode  int       `json:"exit_code"`
    }{id, r.Started.Truncate(time.Second), r.Seconds, result, r.ExitCode})
    if err != nil {
        return err
    }
    dir := filepath.Join(root, ".local")
    if err := os.MkdirAll(dir, 0o755); err != nil {
        return err
    }
    f, err := os.OpenFile(filepath.Join(dir, "plays.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
    if err != nil {
        return err
    }
    _, err = f.Write(append(line, '\n'))
    return errors.Join(err, f.Close())
}
