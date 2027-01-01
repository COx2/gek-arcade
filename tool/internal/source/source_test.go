package source

import (
    "bytes"
    "io/fs"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestFormatKeepsTabsInStrings(t *testing.T) {
    src := "package p\n\n// f is:\n//\n//\tcode\nfunc f() string {\n\tif true { // why\n\t\treturn `a\n\tb` + \"\t\"\n\t}\n\treturn \"\"\n}\n"
    want := "package p\n\n// f is:\n//\n//    code\nfunc f() string {\n    if true { // why\n        return `a\n\tb` + \"\t\"\n    }\n    return \"\"\n}\n"
    got, err := Format([]byte(src))
    if err != nil || string(got) != want {
        t.Fatalf("%v\n%s", err, got)
    }
    if again, err := Format(got); err != nil || !bytes.Equal(again, got) {
        t.Errorf("changed the second time: %v\n%s", err, again)
    }
}

// The repository's own code must be in this style. arcade fmt puts it right.
func TestRepositoryIsFormatted(t *testing.T) {
    for _, dir := range []string{"../../../tool", "../../../launcher", "../../../cabinets"} {
        err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
            if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
                return err
            }
            b, err := os.ReadFile(path)
            if err != nil {
                return err
            }
            b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
            if want, err := Format(b); err != nil || !bytes.Equal(b, want) {
                t.Errorf("%s: needs arcade fmt %v", path, err)
            }
            return nil
        })
        if err != nil && !os.IsNotExist(err) {
            t.Fatal(err)
        }
    }
}
