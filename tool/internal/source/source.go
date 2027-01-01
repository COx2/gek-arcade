// Package source formats Go code in the style of this repository: gofmt, but with 4 spaces in place of each tab.
package source

import (
    "bytes"
    "go/format"
    "go/scanner"
    "go/token"
    "io/fs"
    "os"
    "path/filepath"
    "strings"
)

// Indent takes the place of a tab.
const Indent = "    "

// Format returns the code in the style of this repository.
func Format(src []byte) ([]byte, error) {
    src, err := format.Source(src)
    if err != nil {
        return nil, err
    }
    // Tabs inside strings are part of the program, so they stay
    var out bytes.Buffer
    fset := token.NewFileSet()
    file := fset.AddFile("", -1, len(src))
    var s scanner.Scanner
    s.Init(file, src, nil, scanner.ScanComments)
    done := 0
    expand := func(to int) {
        out.Write(bytes.ReplaceAll(src[done:to], []byte("\t"), []byte(Indent)))
        done = to
    }
    for {
        pos, tok, literal := s.Scan()
        if tok == token.EOF {
            expand(len(src))
            return out.Bytes(), nil
        }
        if tok == token.STRING || tok == token.CHAR {
            start := file.Offset(pos)
            expand(start)
            done = start + len(literal)
            out.Write(src[start:done])
        }
    }
}

// FormatDir formats all Go files under dir, and returns the ones that changed.
func FormatDir(dir string) (changed []string, err error) {
    err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
        if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
            return err
        }
        before, err := os.ReadFile(path)
        if err != nil {
            return err
        }
        after, err := Format(before)
        if err != nil {
            return &fs.PathError{Op: "format", Path: path, Err: err}
        }
        if bytes.Equal(before, after) {
            return nil
        }
        changed = append(changed, path)
        return os.WriteFile(path, after, 0o644)
    })
    return changed, err
}
