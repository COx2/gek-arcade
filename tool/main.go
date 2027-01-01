// arcade makes, runs, shares and measures the games.
// arcade (macOS) and arcade.cmd (Windows) in the root of the repository build it and call it.
package main

import (
    "errors"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"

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
  pack [windows|macos|all] [--unfinished] [--check]
                        make the installers of the launcher with all completed games, in launcher/dist/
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

    name := ""
    if len(args) > 0 {
        name, args = args[0], args[1:]
    }
    need := func(least, most int) error {
        if len(args) < least || len(args) > most {
            return fmt.Errorf("wrong number of arguments\n\n%s", usage)
        }
        return nil
    }
    switch name {
    case "help", "-h", "--help":
        fmt.Print(usage)
        return nil
    case "score": // only reads records, so it needs no tools
        if err := need(0, 0); err != nil {
            return err
        }
        return a.score()
    case "fmt":
        if err := need(1, 1); err != nil {
            return err
        }
        return a.fmt(args[0])
    case "finish":
        if err := need(1, 1000); err != nil {
            return err
        }
        return a.finish(args[0], args[1:])
    }

    commands := map[string]struct {
        least, most int
        run         func() error
    }{
        "":      {0, 0, a.launcher},
        "setup": {0, 0, a.setup},
        "new":   {1, 2, func() error { return a.new(args) }},
        "start": {1, 1, func() error { return a.start(args[0]) }},
        "run":   {1, 1, func() error { return a.run(args[0]) }},
        "play":  {1, 1, func() error { return a.play(args[0]) }}, // for the launcher. Adds the play to plays.jsonl
        "build": {1, 2, func() error { return a.build(args[0], args[1:]) }},
        "pack":  {0, 3, func() error { return a.pack(args) }},
        "exec":  {2, 1000, func() error { return a.exec(args[0], args[1:]) }},
    }
    c, ok := commands[name]
    if !ok {
        return fmt.Errorf("unknown command %q\n\n%s", name, usage)
    }
    if err := need(c.least, c.most); err != nil {
        return err
    }
    if err := tools.Ensure(); err != nil {
        return err
    }
    return c.run()
}
