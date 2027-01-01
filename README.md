# gek-arcade

English | [日本語](README.ja.md) | [简体中文](README.zh-CN.md)

![GEK ARCADE: one small game every Sunday. A row of arcade cabinets running RV-8 and Reversi Overdrive, and a dark one for next Sunday](docs/images/social-preview.png)

A tiny arcade of Sunday-made games, built with [gek-stack](https://github.com/COx2/gek-stack).

One small game joins the arcade every Sunday. It's also an experiment: how easily and cheaply can gek-stack (Go + Ebitengine + Kompou) get a game into people's hands? The results are in [SCORES](SCORES.md).

## Games

<!-- games:start -->

| Folder | Game | About | Status |
| --- | --- | --- | --- |
| [001-rv-8](cabinets/001-rv-8/) | RV-8 | Reversi on a small synthesizer. The board is a sequencer that plays your discs, and the 64 windows of a town by the water show them as well. | Completed |
| [002-reversi-overdrive](cabinets/002-reversi-overdrive/) | Reversi Overdrive | 3D reversi with far too many effects. Discs fall like meteors, lightning turns the others over, and chains (3 links a game) go on from there. The music gets wilder to the end. It has bright flashes; C makes it calm. | Completed |

<!-- games:end -->

## Play

You don't need to install Go or Kompou first. The first run downloads fixed versions of them into `.toolchain/` (about 1 GB). Any Go or Kompou on your system is left unused, and your PATH and shell settings stay as they are.

```sh
./arcade          # macOS
.\arcade.cmd      # Windows (both PowerShell and Command Prompt)
```

When the launcher opens, choose a game with ↑↓ and press Enter. When and how long you played is kept only in `.local/plays.jsonl` on your computer, and is never sent anywhere. Saved data, such as best scores, goes into `.local/`, too, so it's separate from that of an installed game.

### Without this repository

There are three kinds of installers. Each has a Kompou project of its own.

- **One game**: `./arcade build <id>` makes it from `cabinets/<id>/installer/`.
- **All in one**: `./arcade pack` puts the launcher and every completed game into one installer, from `launcher/installer/`. It doesn't record any plays. A game keeps its saved data in the same place as when it's installed by itself.
- **All in one, in one window**: `./arcade pack --webview` makes another launcher, from `launcher/webview/installer/`. It compiles the games to WebAssembly and plays them in its own window, using the WebView of the system: the WebView2 Runtime, which Windows 10 and 11 normally have, or the WebKit of macOS. The games run slower than in the other installers, and the picture can stop for a moment while a computer player is thinking. Saved data stays in the same place as above.

## Make

| Command | What it does |
| --- | --- |
| `setup` | Only gets the tools ready |
| `new <name>` | Makes the next game and records its start |
| `start <id>` | Records the start (not needed after `new`) |
| `run <id>` | Runs the game |
| `build <id> [windows\|macos\|all]` | Makes the installers in `cabinets/<id>/dist/` |
| `finish <id>` | Records the completion. Run it again to add values that were still unknown |
| `pack [windows\|macos\|all] [--webview] [--unfinished] [--check]` | Makes the all-in-one installers in `launcher/dist/`. `--webview` makes the one that plays in one window instead. `--unfinished` adds the games that aren't completed, too. `--check` adds game 000, only to try them out |
| `score` | Rebuilds `SCORES` and the lists of games in the READMEs, in all three languages |
| `exec <id\|tool\|launcher> <command>` | Runs the pinned go or kompou in that folder |
| `fmt <id\|tool\|launcher>` | Formats the Go code in the style of this repository |
| `clean` | Deletes `.toolchain/` |

The weekly routine and the rules for the records are in [CLAUDE.md](CLAUDE.md). The format for games made with other stacks is in [metrics/baselines/README.md](metrics/baselines/README.md).

### The whole picture

![The build system of gek-arcade: getting the tools, the weekly pipeline from new to score, the inside of build, the all-in-one installers, and the launcher](docs/images/pipeline.svg)

How the launchers are built and how they work inside is explained in [docs/launcher.md](docs/launcher.md).

### Money

This repository is public, so amounts of money stay out of git. To calculate costs, copy `metrics/config.example.json` to `metrics/config.json` and fill in the hourly rate (`hourly_rate`), the yearly fixed cost (`annual_fixed_cost`) and the number of games to divide it by (`fixed_cost_divisor`). The report with amounts is `metrics/private/SCORES.md`. `metrics/config.json`, `metrics/private/` and `.local/` exist only on your computer, so back them up if you need them.

## Where it has been tested

| OS | Status |
| --- | --- |
| Windows 11 (x64) | Tested |
| Windows (ARM64) | Not tested |
| macOS (Apple silicon and Intel) | **Not tested**. Measuring the startup time isn't supported, either |

## Terms of use

**No license is granted for this repository.**

- The code is public for viewing only. You may not use, modify or redistribute it.
- You are free to play the games with the installers that the author distributes.
- Third-party code and assets are covered by their own licenses.
- Pull requests are not accepted. Feedback and bug reports are welcome in Issues.
