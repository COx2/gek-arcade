package toolchain

import (
    "archive/tar"
    "bytes"
    "compress/gzip"
    "errors"
    "os"
    "path/filepath"
    "slices"
    "strings"
    "testing"
)

func load(t *testing.T) *Toolchain {
    t.Helper()
    b, err := os.ReadFile("../../../toolchain.env")
    if err != nil {
        t.Fatal(err)
    }
    root := t.TempDir()
    if err := os.WriteFile(filepath.Join(root, "toolchain.env"), b, 0o644); err != nil {
        t.Fatal(err)
    }
    tc, err := Load(root)
    if err != nil {
        t.Fatal(err)
    }
    if err := os.MkdirAll(tc.Dir("tmp"), 0o755); err != nil {
        t.Fatal(err)
    }
    return tc
}

func TestEnvReplacesLocalSettings(t *testing.T) {
    tc := load(t)
    env := tc.env([]string{"Path=C:\\old", "GOOS=plan9", "GOFLAGS=-mod=mod", "GoPrivate=x", "KOMPOU_ESBUILD=x",
        "GITHUB_PATH=x", "GOOGLE_APPLICATION_CREDENTIALS=keep", "HOME=keep"}, "windows")
    for _, kv := range env {
        key, value, _ := strings.Cut(kv, "=")
        switch strings.ToUpper(key) {
        case "GOOS", "GOPRIVATE", "KOMPOU_ESBUILD", "GITHUB_PATH":
            t.Errorf("%s is still there", kv)
        case "PATH":
            if !strings.HasPrefix(value, tc.goroot()) || !strings.HasSuffix(value, "C:\\old") {
                t.Errorf("PATH = %s", value)
            }
        }
    }
    for _, want := range []string{"GOFLAGS=-modcacherw", "GOTOOLCHAIN=local", "GOENV=off", "HOME=keep", "GOOGLE_APPLICATION_CREDENTIALS=keep"} {
        if !slices.Contains(env, want) {
            t.Errorf("%s is missing", want)
        }
    }
}

func TestInstallLeavesNothingAfterFailure(t *testing.T) {
    tc := load(t)
    dir := tc.Dir("thing-1")
    err := tc.install(dir, func(stage string) (string, error) {
        made := filepath.Join(stage, "thing")
        if err := os.MkdirAll(made, 0o755); err != nil {
            t.Fatal(err)
        }
        return made, errors.New("failed halfway")
    })
    if err == nil || exists(dir) {
        t.Fatalf("err = %v, exists = %v", err, exists(dir))
    }
    if left, _ := os.ReadDir(tc.Dir("tmp")); len(left) != 0 {
        t.Errorf("temporary folders are still there: %v", left)
    }
}

func TestInstallReusesWhatIsThere(t *testing.T) {
    tc := load(t)
    dir := tc.Dir("thing-1")
    if err := os.MkdirAll(dir, 0o755); err != nil {
        t.Fatal(err)
    }
    err := tc.install(dir, func(string) (string, error) { t.Error("tried to get it again"); return "", nil })
    if err != nil {
        t.Fatal(err)
    }
}

func TestUntarRejectsOutsidePaths(t *testing.T) {
    var b bytes.Buffer
    gz := gzip.NewWriter(&b)
    tw := tar.NewWriter(gz)
    _ = tw.WriteHeader(&tar.Header{Name: "top/../../evil", Typeflag: tar.TypeReg, Mode: 0o644})
    tw.Close()
    gz.Close()
    if err := untar(&b, t.TempDir()); err == nil {
        t.Error("accepted a path that leads outside")
    }
}
