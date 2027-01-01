package toolchain

import (
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
)

// Env returns the environment of child processes that call go or kompou. This process and the user's settings stay as they are.
// arcade and bootstrap.ps1 have the same settings for building this tool.
func (t *Toolchain) Env() []string {
    return t.env(os.Environ(), runtime.GOOS)
}

func (t *Toolchain) env(base []string, goos string) []string {
    kompouBin := t.kompouDir()
    if goos != "windows" {
        kompouBin = filepath.Join(kompouBin, "bin")
    }
    path := ""
    var env []string
    for _, kv := range base {
        key, value, _ := strings.Cut(kv, "=")
        if goos == "windows" {
            key = strings.ToUpper(key) // names of variables aren't case-sensitive on Windows (such as Path)
        }
        if key == "PATH" {
            path = value
        } else if !dropped(key) {
            env = append(env, kv)
        }
    }
    tmp := t.Dir("tmp")
    return append(env,
        "PATH="+strings.Join([]string{filepath.Join(t.goroot(), "bin"), kompouBin, path}, string(os.PathListSeparator)),
        "GOROOT="+t.goroot(),
        "GOTOOLCHAIN=local",
        "GOENV=off",
        "GOWORK=off",
        "GOFLAGS=-modcacherw",
        "GOPATH="+t.Dir("gopath"),
        "GOMODCACHE="+t.Dir("gopath", "pkg", "mod"),
        "GOCACHE="+t.Dir("gocache"),
        // Works without a C compiler, as gek-stack's own build does
        "CGO_ENABLED=0",
        // The go command writes its statistics into the user's settings folder. There is no official setting to move them.
        // This variable is for Go's own tests, so check that it still works after updating Go
        "TEST_TELEMETRY_DIR="+t.Dir("telemetry"),
        "TMP="+tmp, "TEMP="+tmp, "TMPDIR="+tmp,
    )
}

// dropped picks the variables that could change the result of a build or where it writes. Child processes don't get them.
func dropped(key string) bool {
    switch key {
    case "CGO_ENABLED", "TEST_TELEMETRY_DIR", "TMP", "TEMP", "TMPDIR",
        "GITHUB_PATH": // with this, Kompou's installer writes to it even when told not to change PATH
        return true
    }
    return strings.HasPrefix(key, "GO") && !strings.HasPrefix(key, "GOOGLE") || strings.HasPrefix(key, "KOMPOU_")
}

// Command makes a command that uses only the pinned tools: go and kompou are the ones in .toolchain/.
func (t *Toolchain) Command(dir, name string, args ...string) *exec.Cmd {
    exe := ""
    if runtime.GOOS == "windows" {
        exe = ".exe"
    }
    switch name { // exec.Command would search the PATH of this process, so give it the full path
    case "go":
        name = filepath.Join(t.goroot(), "bin", "go"+exe)
    case "kompou":
        if runtime.GOOS == "windows" {
            name = filepath.Join(t.kompouDir(), "kompou.exe")
        } else {
            name = filepath.Join(t.kompouDir(), "bin", "kompou")
        }
    }
    c := exec.Command(name, args...)
    c.Dir = dir
    c.Env = t.Env()
    return c
}
