package toolchain

import (
    "archive/tar"
    "compress/gzip"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "fmt"
    "io"
    "io/fs"
    "net/http"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "time"
)

// Ensure downloads only the tools that are missing. If all are there, it doesn't use the network.
// .toolchain/<name>-<version>/ appears only after everything up to the unpacking went well.
func (t *Toolchain) Ensure() error {
    if err := os.MkdirAll(t.Dir("tmp"), 0o755); err != nil {
        return err
    }
    if err := t.install(t.kompouDir(), t.fetchKompou); err != nil {
        return fmt.Errorf("can't get Kompou %s: %w", t.KompouVersion(), err)
    }
    if err := t.install(t.gekDir(), t.fetchGekStack); err != nil {
        return fmt.Errorf("can't get gek-stack %.7s: %w", t.GekStack(), err)
    }
    return nil
}

// install moves the folder that fetch made in a temporary folder to dir, but only if fetch succeeded.
func (t *Toolchain) install(dir string, fetch func(stage string) (string, error)) error {
    if exists(dir) {
        return nil
    }
    stage, err := os.MkdirTemp(t.Dir("tmp"), "install-")
    if err != nil {
        return err
    }
    defer os.RemoveAll(stage)
    made, err := fetch(stage)
    if err != nil {
        return err
    }
    // On Windows, moving can fail for a moment while a virus scanner has the new files open
    for range 20 {
        // if another arcade running at the same time was first, use its folder
        if err = os.Rename(made, dir); err == nil || exists(dir) {
            return nil
        }
        time.Sleep(250 * time.Millisecond)
    }
    return err
}

func exists(path string) bool {
    _, err := os.Stat(path)
    return err == nil
}

func (t *Toolchain) fetchKompou(stage string) (string, error) {
    name, pin := "install.sh", t.pins["KOMPOU_INSTALL_SH_SHA256"]
    if runtime.GOOS == "windows" {
        name, pin = "install.ps1", t.pins["KOMPOU_INSTALL_PS1_SHA256"]
    }
    script := filepath.Join(stage, name)
    url := "https://raw.githubusercontent.com/cocotone/kompou/" + t.pins["KOMPOU_COMMIT"] + "/" + name
    sum, err := download(url, script)
    if err != nil {
        return "", err
    }
    if sum != pin {
        return "", fmt.Errorf("SHA-256 of %s is %s, but toolchain.env says %s", name, sum, pin)
    }

    var c *exec.Cmd
    if runtime.GOOS == "windows" {
        c = exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"),
            "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script)
    } else {
        c = exec.Command("/bin/sh", script)
    }
    dir := filepath.Join(stage, "kompou")
    for _, kv := range t.Env() {
        // with the PSModulePath of PowerShell 7, the script can't load Get-FileHash
        if key, _, _ := strings.Cut(kv, "="); !strings.EqualFold(key, "PSModulePath") {
            c.Env = append(c.Env, kv)
        }
    }
    c.Env = append(c.Env, "KOMPOU_VERSION="+t.KompouVersion(), "KOMPOU_INSTALL="+dir, "KOMPOU_NO_MODIFY_PATH=1")
    c.Stdout, c.Stderr = os.Stderr, os.Stderr
    if err := c.Run(); err != nil {
        return "", fmt.Errorf("%s: %w", name, err)
    }
    return dir, nil
}

func (t *Toolchain) fetchGekStack(stage string) (string, error) {
    archive := filepath.Join(stage, "gek-stack.tar.gz")
    if _, err := download("https://github.com/COx2/gek-stack/archive/"+t.GekStack()+".tar.gz", archive); err != nil {
        return "", err
    }
    f, err := os.Open(archive)
    if err != nil {
        return "", err
    }
    defer f.Close()
    dir := filepath.Join(stage, "gek-stack")
    if err := untar(f, dir); err != nil {
        return "", err
    }
    if !exists(filepath.Join(dir, "template", "app.json")) {
        return "", errors.New("the archive has no template/app.json")
    }
    return dir, nil
}

// untar unpacks a tar.gz into dir, without the top folder that GitHub adds to its archives.
func untar(r io.Reader, dir string) error {
    gz, err := gzip.NewReader(r)
    if err != nil {
        return err
    }
    for tr := tar.NewReader(gz); ; {
        h, err := tr.Next()
        if err == io.EOF {
            return nil
        }
        if err != nil {
            return err
        }
        _, name, ok := strings.Cut(h.Name, "/")
        if !ok || name == "" || h.Typeflag != tar.TypeReg {
            continue
        }
        if !filepath.IsLocal(name) {
            return fmt.Errorf("a path in the archive leads outside: %s", h.Name)
        }
        path := filepath.Join(dir, filepath.FromSlash(name))
        if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
            return err
        }
        if err := writeFile(path, tr, h.FileInfo().Mode().Perm()); err != nil {
            return err
        }
    }
}

// download saves url to path and returns its SHA-256.
func download(url, path string) (string, error) {
    fmt.Fprintln(os.Stderr, "Downloading", url)
    client := http.Client{Timeout: 10 * time.Minute}
    res, err := client.Get(url)
    if err != nil {
        return "", err
    }
    defer res.Body.Close()
    if res.StatusCode != http.StatusOK {
        return "", fmt.Errorf("%s: %s", url, res.Status)
    }
    h := sha256.New()
    if err := writeFile(path, io.TeeReader(res.Body, h), 0o644); err != nil {
        return "", fmt.Errorf("%s: %w", url, err)
    }
    return hex.EncodeToString(h.Sum(nil)), nil
}

func writeFile(path string, r io.Reader, mode fs.FileMode) error {
    f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
    if err != nil {
        return err
    }
    _, err = io.Copy(f, r)
    return errors.Join(err, f.Close())
}
