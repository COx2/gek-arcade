package main

import (
    "errors"
    "fmt"
    "io/fs"
    "math"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "time"

    "gek-arcade/tool/internal/cabinet"
    "gek-arcade/tool/internal/lang"
    "gek-arcade/tool/internal/metrics"
    "gek-arcade/tool/internal/play"
    "gek-arcade/tool/internal/source"
)

func (a *app) setup() error {
    fmt.Printf("The tools are ready: Go %s, Kompou %s, gek-stack %.7s\n", a.tools.GoVersion(), a.tools.KompouVersion(), a.tools.GekStack())
    return nil
}

func (a *app) versions() metrics.Versions {
    return metrics.Versions{GekStack: a.tools.GekStack(), Go: a.tools.GoVersion(), Kompou: a.tools.KompouVersion()}
}

// nextGame reads the arguments of new and returns the ID of the game to make.
func (a *app) nextGame(args []string) (id, excluded string, err error) {
    name := ""
    for _, arg := range args {
        if arg == "--check" {
            excluded = metrics.ForChecking
        } else if name == "" {
            name = arg
        } else {
            return "", "", fmt.Errorf("unexpected argument %q", arg)
        }
    }
    id, err = cabinet.NextID(a.root, name, excluded != "")
    return id, excluded, err
}

func (a *app) new(id, excluded string) error {
    started := time.Now()
    if err := cabinet.Create(a.root, a.tools.Template(), a.tools.Dir("tmp"), id); err != nil {
        return err
    }
    if err := a.record(id, excluded, started); err != nil {
        return err
    }
    fmt.Printf("Made cabinets/%s and recorded its start.\nNext: arcade run %s\n", id, id)
    return nil
}

// record saves the start of a game together with the hash of the template.
func (a *app) record(id, excluded string, started time.Time) error {
    hash, err := cabinet.CodeHash(a.tools.Template())
    if err != nil {
        return err
    }
    return a.store.Save(metrics.NewRecord(id, a.versions(), hash, excluded, started))
}

func (a *app) start(id string) error {
    r, err := a.store.Load(id)
    if err == nil {
        fmt.Printf("%s was already started at %s. Nothing has changed.\n", id, r.StartedAt.Format("2006-01-02 15:04"))
        return nil
    }
    if !errors.Is(err, fs.ErrNotExist) {
        return err
    }
    if err := a.record(id, "", time.Now()); err != nil {
        return err
    }
    fmt.Printf("Recorded the start of %s.\n", id)
    return nil
}

// loadForMeasuring loads the record of a game. Without a record it returns nil, and the game runs unmeasured.
func (a *app) loadForMeasuring(id string) (*metrics.Record, error) {
    r, err := a.store.Load(id)
    if errors.Is(err, fs.ErrNotExist) {
        fmt.Fprintf(os.Stderr, "Note: the start of %s is not recorded, so nothing is measured (arcade start %s)\n", id, id)
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    if r.FinishedAt != nil {
        fmt.Fprintf(os.Stderr, "%s is already finished, so its measurements stay as they are.\n", id)
        return nil, nil
    }
    return r, nil
}

func (a *app) run(id string) error {
    if _, err := a.loadForMeasuring(id); err != nil {
        return err
    }
    hash, err := cabinet.CodeHash(cabinet.Dir(a.root, id)) // checked first, so that edits during the play don't count
    if err != nil {
        return err
    }
    exe, err := play.Compile(a.tools, id)
    if err != nil {
        return errors.Join(err, a.update(id, func(r *metrics.Record) { r.CompileFailures++ }))
    }
    result, err := play.Run(a.root, id, exe)
    return errors.Join(err, a.update(id, func(r *metrics.Record) {
        r.Ran(result.Started, result.Seconds, result.StartupMS, err == nil, hash != r.TemplateHash)
    }))
}

// update reads the record again before changing it, so that it keeps what another arcade wrote during the play.
func (a *app) update(id string, change func(*metrics.Record)) error {
    r, err := a.store.Load(id)
    if errors.Is(err, fs.ErrNotExist) {
        return nil
    }
    if err != nil {
        return err
    }
    if r.FinishedAt != nil {
        return nil
    }
    change(r)
    return a.store.Save(r)
}

func (a *app) play(id string) error {
    exe, err := play.Compile(a.tools, id)
    if err != nil {
        return err
    }
    result, err := play.Run(a.root, id, exe)
    return errors.Join(err, play.Log(a.root, id, result, err))
}

// buildTarget returns the OS to build for, from what follows the game in the arguments of build.
func buildTarget(rest []string) (string, error) {
    if len(rest) == 0 {
        return "all", nil
    }
    switch rest[0] {
    case "windows", "macos", "all":
        return rest[0], nil
    }
    return "", fmt.Errorf("the OS to build for must be windows, macos or all, not %q", rest[0])
}

func (a *app) build(id, target string) error {
    if _, err := a.loadForMeasuring(id); err != nil {
        return err
    }
    dir := cabinet.Dir(a.root, id)
    var c *exec.Cmd
    if runtime.GOOS == "windows" {
        c = a.tools.Command(dir, filepath.Join(dir, "scripts", "build.bat"), target)
    } else { // passed to bash, because a commit from Windows may lack the executable bit
        c = a.tools.Command(dir, "/bin/bash", filepath.Join(dir, "scripts", "build.sh"), target)
    }
    c.Stdout, c.Stderr = os.Stdout, os.Stderr
    started := time.Now()
    buildErr := c.Run()
    b := metrics.Build{At: started.Truncate(time.Second), On: runtime.GOOS + "/" + runtime.GOARCH, Target: target,
        Seconds: math.Round(time.Since(started).Seconds()*10) / 10, Outputs: []metrics.Output{}}
    if buildErr == nil {
        b.Outputs, buildErr = outputs(filepath.Join(dir, "dist"), started)
    }
    b.OK = buildErr == nil
    if err := a.update(id, func(r *metrics.Record) { r.Built(b, a.versions()) }); err != nil {
        return errors.Join(buildErr, err)
    }
    if buildErr != nil {
        return fmt.Errorf("the build failed after %.1f s: %w", b.Seconds, buildErr)
    }
    fmt.Printf("\ncabinets/%s/dist/ (%.1f s)\n", id, b.Seconds)
    for _, o := range b.Outputs {
        fmt.Printf("  %6.1f MB  %s\n", float64(o.Bytes)/1e6, o.File)
    }
    return nil
}

// packOptions are the arguments of pack.
type packOptions struct {
    target     string // windows, macos or all, or webview for the launcher with the games as WebAssembly
    check      bool   // adds the game for checking arcade
    unfinished bool   // adds the games that are not completed
}

func readPackOptions(args []string) (packOptions, error) {
    o := packOptions{}
    webview := false
    for _, arg := range args {
        switch arg {
        case "--check":
            o.check = true
        case "--unfinished":
            o.unfinished = true
        case "--webview":
            webview = true
        case "windows", "macos", "all":
            o.target = arg
        default:
            return o, fmt.Errorf("pack takes windows, macos or all, --webview, --unfinished and --check, not %q", arg)
        }
    }
    switch {
    case webview && o.target != "" && o.target != "windows":
        return o, fmt.Errorf("pack --webview is only for windows for now, not %s", o.target)
    case webview:
        o.target = "webview"
    case o.target == "":
        o.target = "all"
    }
    return o, nil
}

// pack makes installers with the launcher and all completed games inside, for people who only want to play.
// With --unfinished, the games that are not completed go in, too.
func (a *app) pack(o packOptions) error {
    ids, err := cabinet.List(a.root)
    if err != nil {
        return err
    }
    command := []string{"run", "./cmd/build", o.target}
    for _, id := range ids {
        r, err := a.store.Load(id)
        if err != nil && !errors.Is(err, fs.ErrNotExist) {
            return err
        }
        if why := leaveOut(r, o.check, o.unfinished); why != "" {
            fmt.Printf("Leaving out %s: %s\n", id, why)
            continue
        }
        if why := leaveOut(r, o.check, false); why != "" {
            fmt.Printf("Adding %s, which is not completed: %s\n", id, why)
        }
        command = append(command, cabinet.Dir(a.root, id))
    }
    if len(command) == 3 {
        return errors.New("there are no completed games to pack yet. To pack the other games, too, add --unfinished")
    }
    dir := filepath.Join(a.root, "launcher")
    c := a.tools.Command(dir, "go", command...)
    c.Stdout, c.Stderr = os.Stdout, os.Stderr
    started := time.Now()
    if err := c.Run(); err != nil {
        return fmt.Errorf("can't pack the launcher: %w", err)
    }
    files, err := outputs(filepath.Join(dir, "dist"), started)
    if err != nil {
        return err
    }
    fmt.Printf("\nlauncher/dist/ (%.1f s)\n", time.Since(started).Seconds())
    for _, o := range files {
        fmt.Printf("  %6.1f MB  %s\n", float64(o.Bytes)/1e6, o.File)
    }
    return nil
}

// leaveOut returns why a game doesn't go into the pack, or nothing if it does. r is nil without a record.
// check lets the game for checking arcade in, and all the games that are not completed.
func leaveOut(r *metrics.Record, check, all bool) string {
    switch {
    case r == nil:
        if all {
            return ""
        }
        return "its start is not recorded"
    case r.Excluded != "":
        if check && r.Excluded == metrics.ForChecking {
            return ""
        }
        return "it isn't a game to share"
    case r.Status() != metrics.Completed && !all:
        return metrics.StatusName(r.Status(), lang.En)
    }
    return ""
}

// outputs returns the files this build wrote into dist/, without those of earlier versions.
func outputs(dist string, since time.Time) ([]metrics.Output, error) {
    entries, err := os.ReadDir(dist)
    if err != nil {
        return nil, err
    }
    out := []metrics.Output{}
    for _, e := range entries {
        info, err := e.Info()
        if err != nil {
            return nil, err
        }
        if info.Mode().IsRegular() && !info.ModTime().Before(since.Truncate(time.Second)) {
            out = append(out, metrics.Output{File: e.Name(), Bytes: info.Size()})
        }
    }
    if len(out) == 0 {
        return out, errors.New("there are no new files in dist/")
    }
    return out, nil
}

// folder returns the folder of a game, of tool/ or of launcher/.
func (a *app) folder(where string) (string, error) {
    if where == "tool" || where == "launcher" {
        return filepath.Join(a.root, where), nil
    }
    id, err := cabinet.Find(a.root, where)
    return cabinet.Dir(a.root, id), err
}

func (a *app) fmt(where string) error {
    dir, err := a.folder(where)
    if err != nil {
        return err
    }
    changed, err := source.FormatDir(dir)
    for _, file := range changed {
        fmt.Println(file)
    }
    return err
}

func (a *app) exec(dir string, command []string) error {
    c := a.tools.Command(dir, command[0], command[1:]...)
    c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
    return c.Run()
}

func (a *app) launcher() error {
    exe := a.tools.Dir("bin", "launcher")
    if runtime.GOOS == "windows" {
        exe += ".exe"
    }
    build := a.tools.Command(filepath.Join(a.root, "launcher"), "go", "build", "-buildvcs=false", "-o", exe, ".")
    build.Stdout, build.Stderr = os.Stderr, os.Stderr
    if err := build.Run(); err != nil {
        return fmt.Errorf("can't build the launcher: %w", err)
    }
    self, err := os.Executable()
    if err != nil {
        return err
    }
    c := exec.Command(exe, a.root, self)
    c.Stdout, c.Stderr = os.Stdout, os.Stderr
    if err := c.Run(); err != nil {
        return fmt.Errorf("the launcher crashed: %w", err)
    }
    return nil
}

func (a *app) score() error {
    records, err1 := a.store.LoadAll()
    baselines, err2 := a.store.LoadBaselines()
    config, err3 := a.store.LoadConfig()
    if err := errors.Join(err1, err2, err3); err != nil { // leaving out unreadable records silently would hide failures from the report
        return fmt.Errorf("there are problems in the records, so SCORES.md has not changed:\n%w", err)
    }
    report := metrics.Report{Records: records, Baselines: baselines}
    full := metrics.Report{Records: records, Baselines: baselines, Config: config, Money: true}
    for _, l := range lang.All {
        err := errors.Join(
            metrics.WriteFile(filepath.Join(a.root, l.File("SCORES")), []byte(report.Render(l))),
            metrics.WriteFile(filepath.Join(a.root, "metrics", "private", l.File("SCORES")), []byte(full.Render(l))),
            a.listInReadme(records, l),
        )
        if err != nil {
            return err
        }
    }
    fmt.Println("Made SCORES.md (public) and metrics/private/SCORES.md (with amounts of money, not in git) in three languages.")
    if config == nil {
        fmt.Println("metrics/config.json isn't set, so costs are not calculated.")
    }
    return nil
}

const listStart, listEnd = "<!-- games:start -->\n", "<!-- games:end -->"

// listInReadme rebuilds the list of games between the marks in a README.
func (a *app) listInReadme(records []*metrics.Record, l lang.Lang) error {
    file := filepath.Join(a.root, l.File("README"))
    b, err := os.ReadFile(file)
    if err != nil {
        return err
    }
    text := strings.ReplaceAll(string(b), "\r\n", "\n")
    before, rest, ok1 := strings.Cut(text, listStart)
    _, after, ok2 := strings.Cut(rest, listEnd)
    if !ok1 || !ok2 {
        return fmt.Errorf("%s lacks the marks games:start and games:end for the list of games", file)
    }
    status := map[string]*metrics.Record{}
    for _, r := range records {
        status[r.ID] = r
    }
    ids, err := cabinet.List(a.root)
    if err != nil {
        return err
    }
    rows := ""
    clean := strings.NewReplacer("|", "\\|", "\n", " ", "<", "&lt;")
    for _, id := range ids {
        r := status[id]
        if r != nil && r.Excluded != "" {
            continue
        }
        app, err := cabinet.LoadApp(a.root, id)
        if err != nil {
            return err
        }
        info, err := cabinet.LoadInfo(a.root, id)
        if err != nil {
            return err
        }
        state := lang.Text{"no record", "記録なし", "无记录"}.In(l)
        if r != nil {
            state = metrics.StatusName(r.Status(), l)
        }
        rows += fmt.Sprintf("| [%s](cabinets/%s/) | %s | %s | %s |\n", id, id, clean.Replace(app.Name), clean.Replace(lang.Pick(info.Description, l)), state)
    }
    if rows == "" {
        rows = lang.Text{"None yet. Look forward to the first Sunday.", "まだありません。最初の日曜日をお楽しみに。", "还没有。敬请期待第一个星期日。"}.In(l) + "\n"
    } else {
        head := lang.Text{"Folder | Game | About | Status", "フォルダ | ゲーム | 内容 | 状態", "文件夹 | 游戏 | 内容 | 状态"}.In(l)
        rows = "| " + head + " |\n| --- | --- | --- | --- |\n" + rows
    }
    if next := before + listStart + "\n" + rows + "\n" + listEnd + after; next != text {
        return metrics.WriteFile(file, []byte(next))
    }
    return nil
}
