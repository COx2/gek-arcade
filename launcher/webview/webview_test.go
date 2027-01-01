package main

import (
    "os"
    "path/filepath"
    "testing"
    "testing/fstest"

    "github.com/crgimenes/glaze"
)

func page(games string) fstest.MapFS {
    return fstest.MapFS{"games.json": {Data: []byte(games)}, "games/001-ring.wasm": {Data: []byte("wasm")}}
}

func TestServe(t *testing.T) {
    get := serve(page("[]"))
    if r := get(&glaze.SchemeRequest{URL: scheme + "://app/games/001-ring.wasm?x#y"}); r == nil || string(r.Body) != "wasm" || r.MIMEType != "application/wasm" {
        t.Errorf("%+v", r)
    }
    for _, path := range []string{"", "games", "none.js", "../secret", "%2e%2e/secret"} {
        if r := get(&glaze.SchemeRequest{URL: scheme + "://app/" + path}); r != nil {
            t.Errorf("%q: %+v", path, r)
        }
    }
}

func TestSaves(t *testing.T) {
    base := t.TempDir()
    s, err := newSaves(page(`[{"id":"001-ring","exe":"Ring"}]`), base)
    if err != nil {
        t.Fatal(err)
    }
    if files, err := s.load("001-ring"); err != nil || len(files) != 0 {
        t.Errorf("before the first save: %v, %v", files, err)
    }
    for name, text := range map[string]string{"best.txt": "12\n", "levels/one.json": "{}"} {
        if err := s.write("001-ring", name, []byte(text)); err != nil {
            t.Fatal(err)
        }
    }
    // The same place as for the game installed by itself
    if b, err := os.ReadFile(filepath.Join(base, "Ring", "best.txt")); err != nil || string(b) != "12\n" {
        t.Errorf("%q, %v", b, err)
    }
    if err := s.remove("001-ring", "best.txt"); err != nil {
        t.Error(err)
    }
    if files, err := s.load("001-ring"); err != nil || len(files) != 1 || string(files["levels/one.json"]) != "{}" {
        t.Errorf("%q, %v", files, err)
    }
}

func TestSavesStayInTheirFolder(t *testing.T) {
    base := t.TempDir()
    s, err := newSaves(page(`[{"id":"001-ring","exe":"Ring"}]`), base)
    if err != nil {
        t.Fatal(err)
    }
    for _, name := range []string{"../out.txt", "a/../../out.txt", filepath.ToSlash(filepath.Join(base, "out.txt"))} {
        if s.write("001-ring", name, nil) == nil {
            t.Errorf("no error for %q", name)
        }
    }
    if s.write("002-none", "a.txt", nil) == nil {
        t.Error("no error for a game that isn't there")
    }
    if _, err := os.Stat(filepath.Join(base, "out.txt")); err == nil {
        t.Error("a file is outside the folder")
    }
    for _, exe := range []string{"", ".", "..", "../x", "a/b"} {
        if _, err := newSaves(page(`[{"id":"001-ring","exe":"`+exe+`"}]`), base); err == nil {
            t.Errorf("no error for the exe %q", exe)
        }
    }
}

func TestWebFolder(t *testing.T) {
    exe := filepath.Join("x", "GEK Arcade WebView.app", "Contents", "MacOS", "GekArcadeWebView")
    if got := webFolder(exe, "darwin"); got != filepath.Join("x", "GEK Arcade WebView.app", "Contents", "Resources", "web") {
        t.Error(got)
    }
    if got := webFolder(filepath.Join("x", "GekArcadeWebView.exe"), "windows"); got != filepath.Join("x", "web") {
        t.Error(got)
    }
}

func TestFit(t *testing.T) {
    if w, h := fit(1.5, 3840, 2100); w != 1920 || h != 1140 {
        t.Error(w, h)
    }
    if w, h := fit(1, 1024, 768); w > 1024 || h > 768 || w < 800 {
        t.Error(w, h)
    }
}
