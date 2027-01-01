// arcade makes, runs, shares and measures the games.
// arcade (macOS) and arcade.cmd (Windows) in the root of the repository build it and call it.
package main

import (
    "errors"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"

    "gek-arcade/tool/internal/cabinet"
    "gek-arcade/tool/internal/metrics"
    "gek-arcade/tool/internal/toolchain"
)

const usage = `Usage: arcade [command]     (arcade.cmd on Windows)

  (none)                start the launcher
  setup                 get the tools ready in .toolchain/
  new <name>            make the next game from the template and record its start
                        --check makes the game for checking arcade itself (000), which isn't counted
  start <id>            record the start (not needed for games made with new)
  run <id>              run the game
  build <id> [windows|macos|all]
                        make the installers in dist/ (all if left out)
  finish <id> [--set key=value]...
                        record the completion. Run it again to add values that were unknown
  pack [windows|macos|all] [--webview] [--unfinished] [--check]
                        make the installers of the launcher with all completed games, in launcher/dist/
                        --webview makes another launcher instead, which plays the games as WebAssembly in one window (only windows)
                        --unfinished adds the games that are not completed, too
                        --check adds the game for checking arcade itself, to try the installers
  score                 rebuild SCORES and the lists of games in the READMEs
  exec <id|tool|launcher> <command>...
                        run the pinned go or kompou in that folder
  fmt <id|tool|launcher>
                        format the Go code in the style of this repository (4 spaces for each indent)
  clean                 delete .toolchain/

<id> can be 001-star-ring, 001, 1 or star-ring.
`

// app is what one run of the command uses.
type app struct {
    root  string
    tools *toolchain.Toolchain
    store metrics.Store
}

func main() {
    err := run(os.Args[1:])
    if err == nil {
        return
    }
    var exit *exec.ExitError
    if errors.As(err, &exit) && len(os.Args) > 1 && os.Args[1] == "exec" {
        os.Exit(exit.ExitCode()) // the command inside has explained it already, so only pass on the exit code
    }
    fmt.Fprintln(os.Stderr, "arcade:", err)
    os.Exit(1)
}

func run(args []string) error {
    // this executable is in <root>/.toolchain/bin/
    exe, err := os.Executable()
    if err != nil {
        return err
    }
    root := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
    tools, err := toolchain.Load(root)
    if err != nil {
        return err
    }
    a := &app{root: root, tools: tools, store: metrics.Store{Dir: filepath.Join(root, "metrics")}}
    return a.do(args)
}

// command is one command of arcade with its arguments already filled in.
type command struct {
    least, most int          // how many arguments it takes
    noTools     bool         // works without the tools in .toolchain/
    check       func() error // looks at the arguments before the tools are downloaded. nil if there is nothing to look at
    run         func() error
}

// commands returns all commands by name. arcade and bootstrap.ps1 list the same names, to stop at a typo before getting Go.
func (a *app) commands(args []string) map[string]command {
    var id, dir, target, excluded string
    var pack packOptions
    find := func() (err error) {
        id, err = cabinet.Find(a.root, args[0])
        return err
    }
    help := command{most: 1000, noTools: true, run: func() error {
        fmt.Print(usage)
        return nil
    }}
    return map[string]command{
        "":       {run: a.launcher},
        "help":   help,
        "-h":     help,
        "--help": help,
        "setup":  {run: a.setup},
        "new": {least: 1, most: 2, check: func() (err error) {
            id, excluded, err = a.nextGame(args)
            return err
        }, run: func() error { return a.new(id, excluded) }},
        "start": {least: 1, most: 1, check: find, run: func() error { return a.start(id) }},
        "run":   {least: 1, most: 1, check: find, run: func() error { return a.run(id) }},
        "play":  {least: 1, most: 1, check: find, run: func() error { return a.play(id) }}, // for the launcher. Adds the play to plays.jsonl
        "build": {least: 1, most: 2, check: func() (err error) {
            if target, err = buildTarget(args[1:]); err != nil {
                return err
            }
            return find()
        }, run: func() error { return a.build(id, target) }},
        "finish": {least: 1, most: 1000, noTools: true, run: func() error { return a.finish(args[0], args[1:]) }},
        "pack": {most: 4, check: func() (err error) {
            pack, err = readPackOptions(args)
            return err
        }, run: func() error { return a.pack(pack) }},
        "score": {noTools: true, run: a.score}, // only reads records
        "exec": {least: 2, most: 1000, check: func() (err error) {
            dir, err = a.folder(args[0])
            return err
        }, run: func() error { return a.exec(dir, args[1:]) }},
        "fmt": {least: 1, most: 1, noTools: true, run: func() error { return a.fmt(args[0]) }},
    }
}

// do checks the arguments, gets the missing tools only if the arguments are fine, and runs the command.
func (a *app) do(args []string) error {
    name := ""
    if len(args) > 0 {
        name, args = args[0], args[1:]
    }
    c, ok := a.commands(args)[name]
    if !ok {
        return fmt.Errorf("unknown command %q\n\n%s", name, usage)
    }
    if len(args) < c.least || len(args) > c.most {
        return fmt.Errorf("wrong number of arguments\n\n%s", usage)
    }
    if c.check != nil {
        if err := c.check(); err != nil {
            return err
        }
    }
    if !c.noTools {
        if err := a.tools.Ensure(); err != nil {
            return err
        }
    }
    return c.run()
}
