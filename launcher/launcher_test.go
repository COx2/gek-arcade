package main

import (
    "errors"
    "os"
    "path/filepath"
    "strings"
    "testing"
    "time"

    "github.com/hajimehoshi/ebiten/v2/text/v2"
)

func put(t *testing.T, root, path, text string) {
    t.Helper()
    path = filepath.Join(root, "cabinets", path)
    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
        t.Fatal(err)
    }
    if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
        t.Fatal(err)
    }
}

func TestScan(t *testing.T) {
    root := t.TempDir()
    if all, err := scan(filepath.Join(root, "cabinets")); len(all) != 0 || err != nil {
        t.Fatalf("without games: %v, %v", all, err)
    }
    put(t, root, "002-snake/app.json", `{"name":"Snake","version":"0.1.0","exe":"x"}`)
    put(t, root, "002-snake/cabinet.json", `{"description":{"en":"It grows","ja":"のびる"},"controls":{"en":"","ja":"矢印"}}`)
    put(t, root, "001-ring/app.json", `{"name":"Ring"}`)
    put(t, root, "003-broken/app.json", `{`)
    all, err := scan(filepath.Join(root, "cabinets"))
    if err != nil || len(all) != 3 {
        t.Fatalf("%v, %v", all, err)
    }
    if all[0].Name != "Ring" || all[1].Description != "It grows" || all[1].Controls != "矢印" || all[0].Problem != "" {
        t.Errorf("%+v", all)
    }
    if all[2].Problem == "" || all[2].Name != "003-broken" {
        t.Errorf("broken app.json: %+v", all[2])
    }
}

func settle(t *testing.T, m *menu) {
    t.Helper()
    for range 200 {
        if m.update(); m.playing == "" {
            return
        }
        time.Sleep(5 * time.Millisecond)
    }
    t.Fatal("it doesn't end")
}

func TestMenuShowsFailureAndKeepsGoing(t *testing.T) {
    list := []cabinet{{ID: "001-a"}, {ID: "002-b"}, {ID: "003-c", Problem: "broken"}}
    result := errors.New("it crashed")
    played := ""
    m := newMenu(func() ([]cabinet, error) { return list, nil }, func(id string) error { played = id; return result })
    m.move(1)
    m.start()
    m.move(1) // doesn't move while a game is running
    settle(t, m)
    if played != "002-b" || m.selected != 1 || !strings.Contains(m.problem, "crashed") {
        t.Errorf("played = %q, menu = %+v", played, m)
    }
    result = nil
    m.start()
    settle(t, m)
    if m.problem != "" {
        t.Errorf("the error is still there after a success: %q", m.problem)
    }
    m.move(1)
    m.start() // a game that can't be read doesn't start
    if m.playing != "" || m.problem != "broken" {
        t.Errorf("%+v", m)
    }
    m.move(1)
    if m.selected != 0 {
        t.Errorf("selected = %d", m.selected)
    }
}

func TestMenuWithoutGames(t *testing.T) {
    m := newMenu(func() ([]cabinet, error) { return nil, nil }, nil)
    m.move(1)
    m.start()
    m.update()
    m.reload()
    if m.playing != "" || m.selected != 0 {
        t.Errorf("%+v", m)
    }
}

func TestReloadKeepsSelection(t *testing.T) {
    list := []cabinet{{ID: "002-b"}, {ID: "003-c"}}
    m := newMenu(func() ([]cabinet, error) { return list, nil }, nil)
    m.move(1)
    list = []cabinet{{ID: "001-a"}, {ID: "002-b"}, {ID: "003-c"}}
    m.reload()
    if m.cabinets[m.selected].ID != "003-c" {
        t.Errorf("selected = %d", m.selected)
    }
    list = nil
    m.reload()
    if m.selected != 0 {
        t.Errorf("selected = %d", m.selected)
    }
}

func TestWrap(t *testing.T) {
    lines := wrap("あいうえお\nab", 2*fontSize)
    if got := strings.Join(lines, "/"); got != "あい/うえ/お/ab" {
        t.Error(got)
    }
    // Words stay whole, unless one is longer than a line
    lines = wrap("one two three abcdefghijkl", 8*fontSize/2)
    if got := strings.Join(lines, "/"); got != "one two/three/abcdefgh/ijkl" {
        t.Error(got)
    }
}

func TestGamesFolder(t *testing.T) {
    exe := filepath.Join("x", "GEK Arcade.app", "Contents", "MacOS", "GekArcade")
    if got := gamesFolder(exe, "darwin"); got != filepath.Join("x", "GEK Arcade.app", "Contents", "Resources", "games") {
        t.Error(got)
    }
    if got := gamesFolder(filepath.Join("x", "GekArcade.exe"), "windows"); got != filepath.Join("x", "games") {
        t.Error(got)
    }
}

func TestPlayFinishedReportsProblems(t *testing.T) {
    root := t.TempDir()
    games := filepath.Join(root, "cabinets")
    put(t, root, "001-gone/app.json", `{"name":"Gone","exe":"Gone"}`)
    put(t, root, "002-outside/app.json", `{"name":"Outside","exe":"../../evil"}`)
    for id, want := range map[string]string{"001-gone": "can't start", "002-outside": "no usable exe", "003-none": "app.json"} {
        if err := playFinished(games, id); err == nil || !strings.Contains(err.Error(), want) {
            t.Errorf("%s: %v", id, err)
        }
    }
}

func TestFontHasTheLetters(t *testing.T) {
    for _, r := range "↑↓…Az09é\\:日本語ゲームがありません。、「」ー指定されたファイルが見つかりません" {
        for _, g := range text.AppendGlyphs(nil, string(r), letter, nil) {
            if g.GID == 0 {
                t.Errorf("the font doesn't have %q", r)
            }
        }
    }
}
