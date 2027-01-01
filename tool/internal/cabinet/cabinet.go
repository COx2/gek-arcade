// Package cabinet finds the games in cabinets/ and makes new ones from the template.
package cabinet

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "errors"
    "fmt"
    "io/fs"
    "os"
    "path/filepath"
    "regexp"
    "slices"
    "strconv"
    "strings"

    "gek-arcade/tool/internal/source"
)

var idForm = regexp.MustCompile(`^(\d{3})-([a-z0-9]+(?:-[a-z0-9]+)*)$`)

// App is the part of app.json that arcade uses.
type App struct {
    Name, Exe, Version string
}

// Info is the content of cabinet.json, shown in the launcher and the READMEs. The keys of the maps are language tags.
type Info struct {
    Description map[string]string `json:"description"`
    Controls    map[string]string `json:"controls"`
}

// List returns the folders in cabinets/ named NNN-name, in the order of the numbers.
func List(root string) ([]string, error) {
    entries, err := os.ReadDir(filepath.Join(root, "cabinets"))
    if err != nil && !errors.Is(err, fs.ErrNotExist) {
        return nil, err
    }
    var ids []string
    for _, e := range entries {
        if e.IsDir() && idForm.MatchString(e.Name()) {
            ids = append(ids, e.Name())
        }
    }
    return ids, nil
}

// Find looks up a game by "001-name", "001", "1" or "name".
func Find(root, query string) (string, error) {
    ids, err := List(root)
    if err != nil {
        return "", err
    }
    number, numErr := strconv.Atoi(query)
    var found []string
    for _, id := range ids {
        m := idForm.FindStringSubmatch(id)
        n, _ := strconv.Atoi(m[1])
        if id == query || m[2] == query || numErr == nil && n == number {
            found = append(found, id)
        }
    }
    switch len(found) {
    case 0:
        return "", fmt.Errorf("there is no game %q in cabinets/", query)
    case 1:
        return found[0], nil
    }
    return "", fmt.Errorf("%q matches several games: %s", query, strings.Join(found, ", "))
}

// Dir returns the root of the game.
func Dir(root, id string) string { return filepath.Join(root, "cabinets", id) }

// LoadApp reads app.json.
func LoadApp(root, id string) (app App, err error) {
    file := filepath.Join(Dir(root, id), "app.json")
    b, err := os.ReadFile(file)
    if err != nil {
        return app, err
    }
    if err := json.Unmarshal(b, &app); err != nil {
        return app, fmt.Errorf("%s: %w", file, err)
    }
    if app.Name == "" || app.Exe == "" || app.Version == "" {
        return app, fmt.Errorf("%s: name, exe or version is empty", file)
    }
    return app, nil
}

// LoadInfo reads cabinet.json. It's not an error if there is none.
func LoadInfo(root, id string) (info Info, err error) {
    file := filepath.Join(Dir(root, id), "cabinet.json")
    b, err := os.ReadFile(file)
    if errors.Is(err, fs.ErrNotExist) {
        return info, nil
    }
    if err != nil {
        return info, err
    }
    if err := json.Unmarshal(b, &info); err != nil {
        return info, fmt.Errorf("%s: %w", file, err)
    }
    return info, nil
}

// CodeHash tells whether the code of a game differs from the template.
// It leaves out the tests and the build code (cmd/), and ignores line endings and tabs versus spaces.
func CodeHash(dir string) (string, error) {
    var files []string
    err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
        if err != nil {
            return err
        }
        rel, err := filepath.Rel(dir, path)
        if err != nil {
            return err
        }
        rel = filepath.ToSlash(rel)
        if d.IsDir() {
            if rel == "cmd" || rel == "build" || rel == "dist" {
                return filepath.SkipDir
            }
            return nil
        }
        if strings.HasSuffix(rel, ".go") && !strings.HasSuffix(rel, "_test.go") {
            files = append(files, rel)
        }
        return nil
    })
    if err != nil {
        return "", err
    }
    slices.Sort(files)
    h := sha256.New()
    for _, rel := range files {
        b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
        if err != nil {
            return "", err
        }
        b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
        b = bytes.ReplaceAll(b, []byte("\t"), []byte(source.Indent))
        fmt.Fprintf(h, "%s %d\n", rel, len(b))
        h.Write(b)
    }
    return hex.EncodeToString(h.Sum(nil)), nil
}
