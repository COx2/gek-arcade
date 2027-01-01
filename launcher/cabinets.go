package main

import (
    "encoding/json"
    "errors"
    "io/fs"
    "os"
    "path/filepath"
)

// cabinet is one line of the list.
type cabinet struct {
    ID          string
    Name        string
    Version     string
    Description string
    Controls    string
    Problem     string // why the settings can't be read
}

// scan reads cabinets/*/app.json in the order of the numbers. A broken game stays in the list, so that the reason can be seen.
func scan(root string) ([]cabinet, error) {
    files, err := filepath.Glob(filepath.Join(root, "cabinets", "*", "app.json"))
    if err != nil {
        return nil, err
    }
    var all []cabinet
    for _, file := range files {
        dir := filepath.Dir(file)
        c := cabinet{ID: filepath.Base(dir)}
        var app struct{ Name, Version string }
        var info struct{ Description, Controls map[string]string }
        if err := load(file, &app); err != nil {
            c.Problem = "can't read app.json: " + err.Error()
        } else if err := load(filepath.Join(dir, "cabinet.json"), &info); err != nil && !errors.Is(err, fs.ErrNotExist) {
            c.Problem = "can't read cabinet.json: " + err.Error()
        }
        c.Name, c.Version = app.Name, app.Version
        c.Description, c.Controls = pick(info.Description), pick(info.Controls)
        if c.Name == "" {
            c.Name = c.ID
        }
        all = append(all, c)
    }
    return all, nil
}

// pick returns the English text, like the rest of the screen, or another language if there is none.
func pick(texts map[string]string) string {
    for _, tag := range []string{"en", "ja", "zh-CN"} {
        if s := texts[tag]; s != "" {
            return s
        }
    }
    return ""
}

func load(file string, v any) error {
    b, err := os.ReadFile(file)
    if err != nil {
        return err
    }
    return json.Unmarshal(b, v)
}
