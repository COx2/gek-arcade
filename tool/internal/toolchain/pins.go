// Package toolchain puts the tools pinned in toolchain.env into .toolchain/, and makes the environment for child processes.
// Only Go comes earlier, from arcade and bootstrap.ps1, because building this program needs it.
package toolchain

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"
)

// Toolchain is the set of tools of one repository.
type Toolchain struct {
    Root string // root of the repository
    pins map[string]string
}

// Load reads toolchain.env.
func Load(root string) (*Toolchain, error) {
    file := filepath.Join(root, "toolchain.env")
    b, err := os.ReadFile(file)
    if err != nil {
        return nil, err
    }
    pins := map[string]string{}
    for i, line := range strings.Split(string(b), "\n") {
        line = strings.TrimSpace(line)
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }
        key, value, ok := strings.Cut(line, "=")
        if !ok || key == "" || value == "" {
            return nil, fmt.Errorf("%s:%d: not of the form KEY=VALUE", file, i+1)
        }
        pins[key] = value
    }
    for _, key := range []string{"GO_VERSION", "KOMPOU_VERSION", "KOMPOU_COMMIT", "KOMPOU_INSTALL_SH_SHA256", "KOMPOU_INSTALL_PS1_SHA256", "GEK_STACK_COMMIT"} {
        if pins[key] == "" {
            return nil, fmt.Errorf("%s: %s is missing", file, key)
        }
    }
    return &Toolchain{Root: root, pins: pins}, nil
}

func (t *Toolchain) GoVersion() string     { return t.pins["GO_VERSION"] }
func (t *Toolchain) KompouVersion() string { return t.pins["KOMPOU_VERSION"] }
func (t *Toolchain) GekStack() string      { return t.pins["GEK_STACK_COMMIT"] }

// Dir returns a path under .toolchain/.
func (t *Toolchain) Dir(elem ...string) string {
    return filepath.Join(append([]string{t.Root, ".toolchain"}, elem...)...)
}

func (t *Toolchain) goroot() string    { return t.Dir("go-" + t.GoVersion()) }
func (t *Toolchain) kompouDir() string { return t.Dir("kompou-" + t.KompouVersion()) }
func (t *Toolchain) gekDir() string    { return t.Dir("gek-stack-" + t.GekStack()) }

// Template is the template/ folder of gek-stack.
func (t *Toolchain) Template() string { return filepath.Join(t.gekDir(), "template") }
