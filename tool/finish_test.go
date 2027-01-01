package main

import (
    "io"
    "strings"
    "testing"
    "time"

    "gek-arcade/tool/internal/metrics"
)

func record() *metrics.Record {
    return metrics.NewRecord("001-a", metrics.Versions{}, "", "", time.Now())
}

func TestAskRetriesAndKeepsUnknown(t *testing.T) {
    r := record()
    r.DistAt = &r.StartedAt
    // outcome (empty isn't accepted), size (S after a typo), work_hours (unknown), ai_models, fun, two stuck items, and the input ends before known_bugs
    in := "\ncompleted\nhuge\nS\n\nmodel-a, model-b\n5\n20:no sound\n5:colors\n\n"
    if err := ask(strings.NewReader(in), io.Discard, r, true); err != nil {
        t.Fatal(err)
    }
    if r.Value("size") != "S" || r.Value("work_hours") != nil || r.Value("fun") != 5.0 || r.Value("known_bugs") != nil {
        t.Errorf("%v", r.Manual)
    }
    if n := len(r.Value("stuck").([]any)); n != 2 {
        t.Errorf("stuck has %d items", n)
    }
    if err := r.Check(); err != nil {
        t.Error(err)
    }
}

func TestAskLeavesLaterValuesForNextTime(t *testing.T) {
    r := record()
    var out strings.Builder
    if err := ask(strings.NewReader("completed\nunfinished\n"+strings.Repeat("\n", 50)), &out, r, true); err != nil {
        t.Fatal(err)
    }
    if strings.Contains(out.String(), "How many people you gave its own installer to") {
        t.Error("the first finish asked for a value known only after sharing")
    }
    out.Reset()
    if err := ask(strings.NewReader(strings.Repeat("\n", 50)), &out, r, false); err != nil {
        t.Fatal(err)
    }
    if !strings.Contains(out.String(), "How many people you gave its own installer to") {
        t.Error("the second finish doesn't ask for the values known after sharing")
    }
}

func TestApplySets(t *testing.T) {
    r := record()
    if _, err := applySets(r, []string{"--set", "stuck=20:sound = none", "--set=stuck=5:colors", "--set", "known_bugs=0", "--set", "cut_scope=なし"}); err != nil {
        t.Fatal(err)
    }
    if n := len(r.Value("stuck").([]any)); n != 2 || r.Value("known_bugs") != 0.0 || r.Value("cut_scope") != "" {
        t.Errorf("%v", r.Manual)
    }
    for _, bad := range [][]string{{"--set"}, {"fun=3"}, {"--set", "fun"}, {"--set", "funn=3"}, {"--set", "fun=9"}} {
        if _, err := applySets(record(), bad); err == nil {
            t.Errorf("accepted %v", bad)
        }
    }
}

func TestReadyNeedsOutcomeAndDist(t *testing.T) {
    r := record()
    r.DistAt = &r.StartedAt
    if err := ask(strings.NewReader(""), io.Discard, r, true); err != nil {
        t.Fatal(err)
    }
    if ready(r) == nil {
        t.Error("finished without an outcome")
    }
    r = record()
    if _, err := applySets(r, []string{"--set", "outcome=completed"}); err != nil {
        t.Fatal(err)
    }
    if ready(r) == nil {
        t.Error("completed without installers")
    }
    if _, err := applySets(r, []string{"--set", "outcome=unfinished"}); err != nil {
        t.Fatal(err)
    }
    if err := ready(r); err != nil {
        t.Error(err)
    }
}
