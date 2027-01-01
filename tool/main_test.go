package main

import (
    "errors"
    "io/fs"
    "maps"
    "os"
    "path/filepath"
    "regexp"
    "slices"
    "strings"
    "testing"

    "gek-arcade/tool/internal/metrics"
    "gek-arcade/tool/internal/toolchain"
)

// The scripts stop at unknown commands before getting Go, so a command missing there could never be used.
func TestScriptsKnowTheSameCommands(t *testing.T) {
    want := []string{"clean"} // done by the scripts themselves
    for name := range maps.Keys((&app{}).commands(nil)) {
        if name != "" {
            want = append(want, name)
        }
    }
    slices.Sort(want)
    for _, file := range []string{"../arcade", "bootstrap.ps1"} {
        b, err := os.ReadFile(file)
        if err != nil {
            t.Fatal(err)
        }
        m := regexp.MustCompile(`(?m)^\$?commands ?= ?"([^"]*)"`).FindSubmatch(b)
        if m == nil {
            t.Errorf("%s has no list of commands", file)
            continue
        }
        got := strings.Fields(string(m[1]))
        slices.Sort(got)
        if !slices.Equal(got, want) {
            t.Errorf("%s knows %v, but the commands are %v", file, got, want)
        }
    }
}

func TestArgumentsAreCheckedBeforeGettingTools(t *testing.T) {
    root := t.TempDir()
    pins, err := os.ReadFile("../toolchain.env")
    if err != nil {
        t.Fatal(err)
    }
    err = errors.Join(
        os.WriteFile(filepath.Join(root, "toolchain.env"), pins, 0o644),
        os.WriteFile(filepath.Join(root, ".toolchain"), nil, 0o644), // a file in place of the folder, so that getting the tools fails at once
        os.MkdirAll(filepath.Join(root, "cabinets", "001-star-ring"), 0o755),
    )
    if err != nil {
        t.Fatal(err)
    }
    tools, err := toolchain.Load(root)
    if err != nil {
        t.Fatal(err)
    }
    a := &app{root: root, tools: tools, store: metrics.Store{Dir: filepath.Join(root, "metrics")}}
    for _, c := range []struct{ args, want string }{
        {"biuld 001", "unknown command"},
        {"setup now", "wrong number of arguments"},
        {"run", "wrong number of arguments"},
        {"new Star_Ring", "can't use the name"},
        {"new star-ring", "there is already a game"},
        {"new a b", "unexpected argument"},
        {"start 999", "there is no game"},
        {"run 999", "there is no game"},
        {"play 999", "there is no game"},
        {"build 999", "there is no game"},
        {"build 001 linux", "the OS to build for"},
        {"pack linux", "pack takes"},
        {"exec 999 go version", "there is no game"},
    } {
        if err := a.do(strings.Fields(c.args)); err == nil || !strings.Contains(err.Error(), c.want) {
            t.Errorf("%s: got %v, want %q", c.args, err, c.want)
        }
    }
    // With good arguments, they go on to get the tools.
    for _, args := range []string{"", "setup", "new moon", "new moon --check", "start 1", "run star-ring", "play 001", "build 001", "build 001 macos", "pack --unfinished windows", "exec tool go version"} {
        var path *fs.PathError
        if err := a.do(strings.Fields(args)); !errors.As(err, &path) || !strings.Contains(path.Path, ".toolchain") {
            t.Errorf("%s: got %v, want an error about .toolchain", args, err)
        }
    }
}
