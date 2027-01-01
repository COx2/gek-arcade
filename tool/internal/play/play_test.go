package play

import (
    "errors"
    "os"
    "path/filepath"
    "slices"
    "strings"
    "testing"
    "time"
)

func TestSaveIn(t *testing.T) {
    got := saveIn([]string{"AppData=old", "HOME=home"}, "new", "windows")
    if !slices.Equal(got, []string{"HOME=home", "APPDATA=new"}) {
        t.Errorf("windows: %v", got)
    }
    got = saveIn([]string{"APPDATA=x", "HOME=old"}, "new", "darwin")
    if !slices.Equal(got, []string{"APPDATA=x", "HOME=new"}) {
        t.Errorf("darwin: %v", got)
    }
}

func TestRunReportsStartFailure(t *testing.T) {
    root := t.TempDir()
    r, err := Run(root, "001-x", filepath.Join(root, "missing.exe"))
    if err == nil || r.ExitCode != -1 {
        t.Errorf("r = %+v, err = %v", r, err)
    }
}

func TestLogAppends(t *testing.T) {
    root := t.TempDir()
    for _, r := range []struct {
        Result
        err error
    }{
        {Result{Started: time.Now(), Seconds: 3}, nil},
        {Result{Started: time.Now(), Seconds: 1, ExitCode: 2}, errors.New("x")},
        {Result{Started: time.Now(), ExitCode: -1}, errors.New("x")},
    } {
        if err := Log(root, "001-x", r.Result, r.err); err != nil {
            t.Fatal(err)
        }
    }
    b, _ := os.ReadFile(filepath.Join(root, ".local", "plays.jsonl"))
    lines := strings.Split(strings.TrimSpace(string(b)), "\n")
    if len(lines) != 3 || !strings.Contains(lines[0], `"ok"`) || !strings.Contains(lines[1], `"crashed"`) || !strings.Contains(lines[2], `"start_failed"`) {
        t.Errorf("%s", b)
    }
}
