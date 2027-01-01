package cabinet

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func write(t *testing.T, path, text string) {
    t.Helper()
    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
        t.Fatal(err)
    }
    if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
        t.Fatal(err)
    }
}

const templateApp = `{
  "name": "YourGame",
  "exe": "YourGame",
  "version": "0.1.0",
  "maker": "Your Name",
  "identifier": "com.example.yourgame",
  "upgradeCode": "",
  "later": "kept"
}
`

func TestCreate(t *testing.T) {
    root, template := t.TempDir(), t.TempDir()
    write(t, filepath.Join(template, "app.json"), templateApp)
    write(t, filepath.Join(template, "LICENSE"), "0BSD")
    write(t, filepath.Join(template, "main.go"), "package main\n\nfunc main() {\n\tprintln()\n}\n")
    if err := Create(root, template, t.TempDir(), "001-star-ring"); err != nil {
        t.Fatal(err)
    }
    dir := Dir(root, "001-star-ring")
    b, err := os.ReadFile(filepath.Join(dir, "app.json"))
    if err != nil {
        t.Fatal(err)
    }
    want := strings.NewReplacer(`"name": "YourGame"`, `"name": "Star Ring"`, `"exe": "YourGame"`, `"exe": "StarRing"`,
        "Your Name", "COx2", "com.example.yourgame", "io.github.cox2.star-ring").Replace(templateApp)
    if string(b) != want {
        t.Errorf("app.json = %s", b)
    }
    if _, err := os.Stat(filepath.Join(dir, "LICENSE")); err == nil {
        t.Error("LICENSE is still there")
    }
    for _, name := range []string{"README.md", "README.ja.md", "README.zh-CN.md"} {
        b, err := os.ReadFile(filepath.Join(dir, name))
        if err != nil || strings.Contains(string(b), "@") || !strings.Contains(string(b), "001-star-ring") {
            t.Errorf("%s: %v\n%s", name, err, b)
        }
    }
    code, _ := os.ReadFile(filepath.Join(dir, "main.go"))
    if !strings.Contains(string(code), "\n    println()") {
        t.Errorf("not indented with spaces: %q", code)
    }
    before, err := CodeHash(template)
    if err != nil {
        t.Fatal(err)
    }
    if after, _ := CodeHash(dir); after != before {
        t.Error("the hash of a new game differs from the template")
    }
    write(t, filepath.Join(dir, "main.go"), strings.ReplaceAll(string(code), "\n", "\r\n"))
    if after, _ := CodeHash(dir); after != before {
        t.Error("line endings alone changed the hash")
    }
    write(t, filepath.Join(dir, "main.go"), "package main\n\nvar x int\n")
    if after, _ := CodeHash(dir); after == before {
        t.Error("changing the code didn't change the hash")
    }
}

func TestNextID(t *testing.T) {
    root := t.TempDir()
    check := func(name string, isCheck bool, want string) {
        t.Helper()
        got, err := NextID(root, name, isCheck)
        if got != want || (err != nil) != (want == "") {
            t.Errorf("NextID(%q, %v) = %q, %v", name, isCheck, got, err)
        }
    }
    check("first", false, "001-first")
    check("probe", true, "000-probe")
    write(t, filepath.Join(root, "cabinets", "000-probe", "app.json"), "{}")
    check("other", true, "")
    check("first", false, "001-first")
    write(t, filepath.Join(root, "metrics", "games", "004-gone.json"), "{}")
    check("next", false, "005-next")
    check("gone", false, "")
    for _, bad := range []string{"", "Star", "a--b", "-a", "a/b", "..", "星"} {
        check(bad, false, "")
    }
}

func TestFind(t *testing.T) {
    root := t.TempDir()
    for _, id := range []string{"001-ring", "012-snake", "notes"} {
        write(t, filepath.Join(root, "cabinets", id, "app.json"), "{}")
    }
    for query, want := range map[string]string{"1": "001-ring", "001": "001-ring", "snake": "012-snake", "012-snake": "012-snake", "2": "", "notes": ""} {
        if got, err := Find(root, query); got != want || (err != nil) != (want == "") {
            t.Errorf("Find(%q) = %q, %v", query, got, err)
        }
    }
}
