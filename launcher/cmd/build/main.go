// build makes the launcher with all games inside, and its installers, for Windows and macOS. It runs on both of them.
// It comes from the build of gek-stack's template, with a step for the games. Start it with arcade pack:
//
//    build <windows|macos|all|webview> <folder of a game>...
//
// webview makes the other launcher, the one in webview/ that plays the games as WebAssembly in one window. It's only for Windows.
//
// It needs Go and kompou. The name and the version of the launcher are in app.json, and those of the other one in webview/app.json.
//
// Environment variables:
//
//    SIGNING_MACOS=signing/macos.json        signing settings for the .pkg and the .dmg (kompou --signing)
//    SIGNING_WINDOWS=signing/windows.json    signing settings for the .msi files
//
// Without them, the installers aren't signed (only an .app built on macOS gets an ad hoc signature).
package main

import (
    "bytes"
    "encoding/json"
    "encoding/xml"
    "errors"
    "fmt"
    "log"
    "os"
    "os/exec"
    "path/filepath"
    "slices"
    "strings"
    "sync"
)

const (
    goWinres = "github.com/tc-hib/go-winres@v0.3.3"
    staging  = "build/staging/"
    licenses = staging + "THIRD_PARTY_LICENSES.txt"
    iconICO  = staging + "icon.ico"
)

func main() {
    log.SetFlags(0)
    if len(os.Args) < 3 || !slices.Contains([]string{"windows", "macos", "all", "webview"}, os.Args[1]) {
        log.Fatal("usage: build <windows|macos|all|webview> <folder of a game>...")
    }
    if err := check(); err != nil {
        log.Fatal(err)
    }
    what, games := os.Args[1], os.Args[2:]
    var err error
    if what == "webview" {
        err = buildWebview(games)
    } else {
        err = build(what != "macos", what != "windows", games)
    }
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("All done! Have a look in dist/")
}

// Each system has its own signing tools, so the settings are separate, too
var signWindows, signMac = os.Getenv("SIGNING_WINDOWS"), os.Getenv("SIGNING_MACOS")

// check looks for what the build needs before it changes anything.
func check() error {
    if _, err := exec.LookPath("kompou"); err != nil {
        return errors.New("can't find kompou. Please install it from https://cocotone.github.io/kompou/ and try again")
    }
    for _, s := range []string{signWindows, signMac} {
        if s != "" {
            if _, err := os.Stat(s); err != nil {
                return fmt.Errorf("can't read the signing settings: %w", err)
            }
        }
    }
    return nil
}

// prepare empties build/, and puts the icon and the licenses of the programs into it.
func prepare(app App, programs []program, games int) error {
    fmt.Printf("== %s %s with %d games\n", app.Name, app.Version, games)
    // Start from nothing, so that a game that was taken out can't stay in the installers
    if err := errors.Join(os.RemoveAll("build"), os.MkdirAll(staging, 0o755)); err != nil {
        return err
    }
    text, err := licenseText(app.Name, programs)
    if err != nil {
        return err
    }
    return errors.Join(write(licenses, text, 0o644), write(iconICO, ico(), 0o644))
}

func build(windows, macos bool, games []string) error {
    app, err := loadApp("app.json")
    if err != nil {
        return err
    }
    var programs []program
    for _, dir := range append([]string{"."}, games...) {
        programs = append(programs, program{dir, desktop})
    }
    if err := prepare(app, programs, len(games)); err != nil {
        return err
    }
    var steps []func() error
    if windows {
        steps = append(steps, func() error { return windowsExe(app, ".") })
    }
    if macos {
        for _, arch := range []string{"amd64", "arm64"} {
            steps = append(steps, func() error { return compile(".", "darwin", arch, app.Exe, "") })
        }
    }
    if err := parallel(steps...); err != nil {
        return err
    }
    for _, dir := range games {
        if err := addGame(dir, app, windows, macos); err != nil {
            return fmt.Errorf("%s: %w", filepath.Base(dir), err)
        }
    }
    if macos {
        if err := macApp(app); err != nil {
            return err
        }
    }
    return installers(app, "installer/installer.ts", windows, macos)
}

// installers makes the installers from a definition of Kompou.
func installers(app App, definition string, windows, macos bool) error {
    fmt.Println("== Installers")
    if err := os.MkdirAll("dist", 0o755); err != nil {
        return err
    }
    out := "dist/" + app.Exe + "-" + app.Version
    var steps []func() error
    pack := func(signing, file string, args ...string) {
        args = append([]string{"build", definition, "-o", out + file}, args...)
        if signing != "" {
            args = append(args, "--signing", signing)
        }
        steps = append(steps, func() error { return run(nil, "kompou", args...) })
    }
    if windows { // one .msi for each language
        if latin(app.Name + app.Maker) {
            pack(signWindows, "-windows-x64-en.msi", "--target", "msi", "--culture", "en-US")
        } else {
            fmt.Println("Going on without the English .msi: its character set can't hold the non-Latin letters in name or maker.")
        }
        pack(signWindows, "-windows-x64-ja.msi", "--target", "msi", "--culture", "ja-JP")
    }
    if macos {
        pack(signMac, "-macos-universal.pkg", "--target", "pkg")
        pack(signMac, "-macos-universal.dmg", "--target", "dmg")
    }
    return parallel(steps...)
}

// latin reports whether the character set of the English .msi is sure to hold every letter.
func latin(s string) bool {
    return !strings.ContainsFunc(s, func(r rune) bool { return r > '~' })
}

func target(goos, arch, file string) string { return "build/" + goos + "-" + arch + "/" + file }

// compile puts the output of go build for the program in dir into build/<GOOS>-<GOARCH>/.
func compile(dir, goos, arch, file, ldflags string) error {
    out, err := filepath.Abs(target(goos, arch, file))
    if err != nil {
        return err
    }
    return runIn(dir, []string{"CGO_ENABLED=0", "GOOS=" + goos, "GOARCH=" + arch},
        "go", "build", "-trimpath", "-ldflags", "-s -w"+ldflags, "-o", out, ".")
}

// bundle is the .app in the staging folder.
func bundle(app App) string { return staging + "macos/" + app.Name + ".app" }

// addGame compiles a game with the same options as its own build, and puts it where the launcher looks for it: into games/<ID>/,
// together with the files the launcher reads.
func addGame(dir string, app App, windows, macos bool) error {
    id := filepath.Base(dir)
    game, err := loadGame(dir)
    if err != nil {
        return err
    }
    fmt.Println("== Game", id)
    var steps []func() error
    var places []string
    if windows {
        to := staging + "windows/games/" + id + "/"
        places = append(places, to)
        file := id + "/" + game.Exe + ".exe"
        steps = append(steps, func() error {
            return errors.Join(compile(dir, "windows", "amd64", file, " -H windowsgui"), copyFile(to+game.Exe+".exe", target("windows", "amd64", file), 0o755))
        })
    }
    if macos {
        to := bundle(app) + "/Contents/Resources/games/" + id + "/"
        places = append(places, to)
        file := id + "/" + game.Exe
        steps = append(steps, func() error {
            err := parallel(
                func() error { return compile(dir, "darwin", "amd64", file, "") },
                func() error { return compile(dir, "darwin", "arm64", file, "") })
            if err != nil {
                return err
            }
            return writeUniversal(to+game.Exe, file)
        })
    }
    if err := parallel(steps...); err != nil {
        return err
    }
    for _, to := range places {
        if err := copyFile(to+"app.json", filepath.Join(dir, "app.json"), 0o644); err != nil {
            return err
        }
        if err := copyFile(to+"cabinet.json", filepath.Join(dir, "cabinet.json"), 0o644); err != nil && !errors.Is(err, os.ErrNotExist) {
            return err
        }
    }
    return nil
}

// loadGame reads the app.json of a game without changing it.
func loadGame(dir string) (app App, err error) {
    b, err := os.ReadFile(filepath.Join(dir, "app.json"))
    if err != nil {
        return app, err
    }
    if err := json.Unmarshal(b, &app); err != nil {
        return app, err
    }
    if !fileName.MatchString(app.Exe) {
        return app, errors.New("please use only plain letters, digits, - and _ in exe")
    }
    return app, nil
}

// writeUniversal joins the two macOS binaries of a program into one.
func writeUniversal(to, file string) error {
    amd64, err := os.ReadFile(target("darwin", "amd64", file))
    if err != nil {
        return err
    }
    arm64, err := os.ReadFile(target("darwin", "arm64", file))
    if err != nil {
        return err
    }
    bin, err := universal(amd64, arm64)
    if err != nil {
        return err
    }
    return write(to, bin, 0o755)
}

// windowsExe compiles the launcher in dir for Windows.
func windowsExe(app App, dir string) error {
    // The .syso with the icon and the version goes next to main.go, where go build finds it
    err := run(nil, "go", "run", goWinres, "simply", "--arch", "amd64", "--icon", iconICO, "--manifest", "gui",
        "--product-version", app.Version, "--file-version", app.Version, "--product-name", app.Name,
        "--file-description", app.Name, "--original-filename", app.Exe+".exe", "--out", dir+"/rsrc")
    if err != nil {
        return err
    }
    if err := compile(dir, "windows", "amd64", app.Exe+".exe", " -H windowsgui"); err != nil {
        return err
    }
    return copyFile(staging+"windows/"+app.Exe+".exe", target("windows", "amd64", app.Exe+".exe"), 0o755)
}

// macApp puts the launcher into the .app, next to the games that are there already.
func macApp(app App) error {
    plist, err := os.ReadFile("installer/Info.plist")
    if err != nil {
        return err
    }
    var name bytes.Buffer
    if err := xml.EscapeText(&name, []byte(app.Name)); err != nil {
        return err
    }
    info := strings.NewReplacer("@NAME@", name.String(), "@EXE@", app.Exe, "@ID@", app.Identifier, "@VERSION@", app.Version).Replace(string(plist))
    bundle := bundle(app)
    err = errors.Join(
        writeUniversal(bundle+"/Contents/MacOS/"+app.Exe, app.Exe),
        write(bundle+"/Contents/Info.plist", []byte(info), 0o644),
        write(bundle+"/Contents/Resources/icon.icns", icns(), 0o644),
        copyFile(bundle+"/Contents/Resources/THIRD_PARTY_LICENSES.txt", licenses, 0o644),
    )
    if err != nil {
        return err
    }
    if _, err := exec.LookPath("codesign"); err != nil {
        fmt.Println("There's no codesign here, so going on without signing the .app as a whole.")
        return nil
    }
    if err := run(nil, "codesign", "--force", "--sign", "-", bundle); err != nil {
        return err
    }
    return run(nil, "codesign", "--verify", "--strict", bundle)
}

// parallel runs the steps at the same time, waits for all of them, and then returns the errors.
func parallel(steps ...func() error) error {
    errs := make([]error, len(steps))
    var wg sync.WaitGroup
    for i, f := range steps {
        wg.Go(func() { errs[i] = f() })
    }
    wg.Wait()
    return errors.Join(errs...)
}

var printing sync.Mutex

// run runs a command. It shows the output at the end, so that parallel commands don't mix theirs.
func run(env []string, command string, args ...string) error {
    return runIn(".", env, command, args...)
}

func runIn(dir string, env []string, command string, args ...string) error {
    c := exec.Command(command, args...)
    c.Dir = dir
    c.Env = append(os.Environ(), env...)
    out, err := c.CombinedOutput()
    printing.Lock()
    defer printing.Unlock()
    os.Stdout.Write(out)
    if err != nil {
        return fmt.Errorf("%s %s: %w", command, args[0], err)
    }
    return nil
}

func write(path string, data []byte, mode os.FileMode) error {
    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
        return err
    }
    return os.WriteFile(path, data, mode)
}

func copyFile(to, from string, mode os.FileMode) error {
    b, err := os.ReadFile(from)
    if err != nil {
        return err
    }
    return write(to, b, mode)
}
