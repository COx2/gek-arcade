package main

import (
    "bytes"
    "fmt"
    "io/fs"
    "os"
    "os/exec"
    "path/filepath"
    "slices"
    "strings"
)

// program is the folder of a launcher or a game, and the systems it's compiled for, each as its GOOS and GOARCH.
type program struct {
    dir     string
    systems [][2]string
}

// desktop is for the programs that run on their own. Both kinds of Mac use the same modules.
var desktop = [][2]string{{"darwin", "arm64"}, {"windows", "amd64"}}

// licenseText collects the licenses of the Go modules that are part of the programs.
func licenseText(app string, programs []program) ([]byte, error) {
    var mods []string
    for _, p := range programs {
        list, err := modules(p)
        if err != nil {
            return nil, err
        }
        mods = append(mods, list...)
    }
    slices.Sort(mods)

    var b bytes.Buffer
    line := strings.Repeat("=", 78)
    b.WriteString(app + " - Third-party licenses\nThis program includes the following open source software.\n")
    for _, m := range slices.Compact(mods) {
        f := strings.Split(m, "\t")
        path, version, dir := f[0], f[1], f[2]
        files, err := licenseFiles(dir)
        if err != nil {
            return nil, err
        }
        if path == "golang.org/x/image" { // the Go fonts keep their license in a README
            files = append(files, filepath.FromSlash("font/gofont/ttfs/README"))
        }
        if len(files) == 0 {
            return nil, fmt.Errorf("can't find the license of %s", path)
        }
        fmt.Fprintf(&b, "\n\n%s\n%s %s\n%s\n\n", line, path, version, line)
        for _, name := range files {
            text, err := os.ReadFile(filepath.Join(dir, name))
            if err != nil {
                return nil, err
            }
            fmt.Fprintf(&b, "--- %s ---\n\n%s\n", filepath.ToSlash(name), text)
        }
    }

    font, err := os.ReadFile("fonts/OFL.txt")
    if err != nil {
        return nil, err
    }
    fmt.Fprintf(&b, "\n\n%s\nDotGothic16, the font of the launcher\n%s\n\n%s", line, line, font)

    root, err := goroot()
    if err != nil {
        return nil, err
    }
    text, err := os.ReadFile(filepath.Join(root, "LICENSE"))
    if err != nil { // Go from Homebrew keeps it one folder up
        if text, err = os.ReadFile(filepath.Join(root, "..", "LICENSE")); err != nil {
            return nil, err
        }
    }
    fmt.Fprintf(&b, "\n\n%s\nGo standard library and runtime\n%s\n\n%s", line, line, text)
    return b.Bytes(), nil
}

// goroot returns the folder of Go.
func goroot() (string, error) {
    root, err := exec.Command("go", "env", "GOROOT").Output()
    if err != nil {
        return "", fmt.Errorf("go env: %w", err)
    }
    return strings.TrimSpace(string(root)), nil
}

// modules lists the Go modules in a program, each as its path, version and folder.
func modules(p program) (mods []string, err error) {
    for _, t := range p.systems {
        c := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}", ".")
        c.Dir = p.dir
        c.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+t[0], "GOARCH="+t[1])
        c.Stderr = os.Stderr
        out, err := c.Output()
        if err != nil {
            return nil, fmt.Errorf("go list in %s: %w", p.dir, err)
        }
        for l := range strings.Lines(string(out)) {
            if l = strings.TrimSpace(l); l != "" {
                mods = append(mods, l)
            }
        }
    }
    return mods, nil
}

// licenseFiles finds the license files up to three levels deep in dir, as paths relative to dir.
func licenseFiles(dir string) (files []string, err error) {
    err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
        if err != nil {
            return err
        }
        rel, err := filepath.Rel(dir, p)
        if err != nil {
            return err
        }
        if d.IsDir() {
            if d.Name() == "testdata" || d.Name() == "examples" || strings.Count(rel, string(filepath.Separator)) >= 2 {
                return filepath.SkipDir
            }
            return nil
        }
        for _, prefix := range []string{"LICENSE", "LICENCE", "COPYING", "NOTICE", "OFL"} {
            if d.Type().IsRegular() && strings.HasPrefix(strings.ToUpper(d.Name()), prefix) {
                files = append(files, rel)
                break
            }
        }
        return nil
    })
    return files, err
}
