package main

import (
    "encoding/json"
    "errors"
    "fmt"
    "io/fs"
    "os"
    "path"
    "path/filepath"
)

// saves keeps the files of the games in the same folders as when the games are installed by themselves.
// A game can't leave its own folder.
type saves struct {
    base    string            // the user's settings folder
    folders map[string]string // the name of the folder in base for each ID
}

func newSaves(web fs.FS, base string) (*saves, error) {
    b, err := fs.ReadFile(web, "games.json")
    if err != nil {
        return nil, err
    }
    var games []struct{ ID, Exe string }
    if err := json.Unmarshal(b, &games); err != nil {
        return nil, fmt.Errorf("games.json: %w", err)
    }
    s := &saves{base: base, folders: map[string]string{}}
    for _, g := range games {
        if g.Exe == "" || g.Exe == "." || g.Exe == ".." || g.Exe != filepath.Base(g.Exe) {
            return nil, fmt.Errorf("games.json has no usable exe for %s: %q", g.ID, g.Exe)
        }
        s.folders[g.ID] = g.Exe
    }
    return s, nil
}

// open returns the folder of a game. Without create, the error is fs.ErrNotExist if nothing has been saved yet.
func (s *saves) open(id string, create bool) (*os.Root, error) {
    name, ok := s.folders[id]
    if !ok {
        return nil, fmt.Errorf("there is no game %q", id)
    }
    dir := filepath.Join(s.base, name)
    if create {
        if err := os.MkdirAll(dir, 0o755); err != nil {
            return nil, err
        }
    }
    return os.OpenRoot(dir)
}

// load returns all files of a game. The names have slashes on every system.
func (s *saves) load(id string) (map[string][]byte, error) {
    files := map[string][]byte{}
    root, err := s.open(id, false)
    if errors.Is(err, fs.ErrNotExist) {
        return files, nil
    }
    if err != nil {
        return nil, err
    }
    defer root.Close()
    err = fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
        if err != nil || !d.Type().IsRegular() {
            return err
        }
        files[name], err = fs.ReadFile(root.FS(), name)
        return err
    })
    return files, err
}

func (s *saves) write(id, name string, data []byte) error {
    root, err := s.open(id, true)
    if err != nil {
        return err
    }
    defer root.Close()
    if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
        return err
    }
    return root.WriteFile(name, data, 0o644)
}

func (s *saves) remove(id, name string) error {
    root, err := s.open(id, false)
    if err != nil {
        return err
    }
    defer root.Close()
    return root.Remove(name)
}
