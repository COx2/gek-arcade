package main

import (
    "testing"

    "gek-arcade/tool/internal/metrics"
)

func TestOnlyCompletedGamesAreShared(t *testing.T) {
    started, checking, completed, unfinished := record(), record(), record(), record()
    checking.Excluded = metrics.ForChecking
    for r, outcome := range map[*metrics.Record]string{completed: "completed", unfinished: "unfinished"} {
        r.FinishedAt = &r.StartedAt
        r.Manual["outcome"] = outcome
    }
    for _, c := range []struct {
        name      string
        r         *metrics.Record
        check, in bool
    }{
        {"no record", nil, true, false},
        {"in progress", started, true, false},
        {"unfinished", unfinished, true, false},
        {"completed", completed, false, true},
        {"for checking", checking, false, false},
        {"for checking, with --check", checking, true, true},
    } {
        if why := leaveOut(c.r, c.check); (why == "") != c.in {
            t.Errorf("%s: %q", c.name, why)
        }
    }
}
