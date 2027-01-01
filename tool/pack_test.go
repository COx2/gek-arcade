package main

import (
    "strings"
    "testing"

    "gek-arcade/tool/internal/metrics"
)

func TestWhichGamesArePacked(t *testing.T) {
    started, checking, completed, unfinished := record(), record(), record(), record()
    checking.Excluded = metrics.ForChecking
    for r, outcome := range map[*metrics.Record]string{completed: "completed", unfinished: "unfinished"} {
        r.FinishedAt = &r.StartedAt
        r.Manual["outcome"] = outcome
    }
    for _, c := range []struct {
        name           string
        r              *metrics.Record
        check, all, in bool
    }{
        {"no record", nil, true, false, false},
        {"in progress", started, true, false, false},
        {"unfinished", unfinished, true, false, false},
        {"completed", completed, false, false, true},
        {"no record, with --unfinished", nil, false, true, true},
        {"in progress, with --unfinished", started, false, true, true},
        {"unfinished, with --unfinished", unfinished, false, true, true},
        {"completed, with --unfinished", completed, false, true, true},
        {"for checking", checking, false, false, false},
        {"for checking, with --unfinished", checking, false, true, false},
        {"for checking, with --check", checking, true, false, true},
    } {
        if why := leaveOut(c.r, c.check, c.all); (why == "") != c.in {
            t.Errorf("%s: %q", c.name, why)
        }
    }
}

func TestPackOptions(t *testing.T) {
    for _, c := range []struct {
        args string
        want packOptions
    }{
        {"", packOptions{target: "all"}},
        {"macos --unfinished", packOptions{target: "macos", unfinished: true}},
        {"--webview", packOptions{target: "webview"}},
        {"--webview windows --check --unfinished", packOptions{target: "webview", check: true, unfinished: true}},
    } {
        if got, err := readPackOptions(strings.Fields(c.args)); err != nil || got != c.want {
            t.Errorf("%q: %+v, %v", c.args, got, err)
        }
    }
    for _, args := range []string{"--webview macos", "all --webview", "webview", "linux"} {
        if got, err := readPackOptions(strings.Fields(args)); err == nil {
            t.Errorf("no error for %q: %+v", args, got)
        }
    }
}
