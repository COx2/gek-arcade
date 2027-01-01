# gek-arcade

English | [日本語](CLAUDE.ja.md) | [简体中文](CLAUDE.zh-CN.md)

A repository that gains one small game every Sunday, made with gek-stack (Go + Ebitengine + Kompou). Its purpose is to measure how well gek-stack works.

## The weekly routine

new → make the game → build → finish → score

1. `./arcade new <name>` (`.\arcade.cmd` on Windows). The name uses lowercase letters, digits and `-`. This records the start time.
2. Make the game. Run it with `./arcade run <id>` and test it with `./arcade exec <id> go test ./...`. Fill in `description` and `controls` in `cabinet.json` and the game's READMEs, in all three languages.
3. `./arcade build <id>`. The first build writes an `upgradeCode` into `app.json`. Always commit it, and never change it afterwards.
4. `./arcade finish <id>`. Follow "Asking for finish" below.
5. `./arcade score`. This updates `SCORES` and the lists of games in the READMEs, in all three languages.

To share everything at once, run `./arcade pack`. It takes only the completed games; `--unfinished` adds the others. `--webview` makes the launcher that plays them as WebAssembly in one window instead. Raise `version` in `launcher/app.json` (`launcher/webview/app.json` for `--webview`) before sharing each new pack, or Windows won't replace the installed one.

## Rules

- Always use go and kompou through arcade (`run`, `build`, `exec`). Calling them directly would use the system's versions and escape the measurements.
- Don't change folders other than the game you were asked to work on.
- Don't share code between games. If a game needs similar code, write it inside that game.
- Keep each game small enough to finish in one day. If it won't be finished, cut the scope and record what was cut in `cut_scope`.
- Don't edit `SCORES.md`, `SCORES.ja.md` or `SCORES.zh-CN.md` by hand. The same goes for the part between `games:start` and `games:end` in the READMEs.
- Don't adjust anything to make the measurements look better. Keep failures and unfinished games in the records, too (`outcome=unfinished`). Don't rewrite the automatic values in `metrics/games/`.
- Leave unknown values as null. Never fill them with 0 or a guess.
- Don't record personal information, such as the names of testers.
- Don't write amounts of money in files that go into git, commit messages or Issues. They belong only in `metrics/config.json` and `metrics/private/`.
- Don't create a LICENSE file.

## Style

- Write comments in the code and messages on the screen in English.
- Indent with spaces, not tabs. Go code follows gofmt, except that each tab is replaced with 4 spaces. Run `./arcade fmt <id|tool|launcher>` when you are done. Don't use gofmt or `go fmt`, because they bring the tabs back. `go.mod` may keep its tabs, because the go command writes it.
- Documents are primarily in English (`README.md` and so on), with Japanese (`.ja.md`) and Chinese (`.zh-CN.md`) versions. When you change one, bring all three in line.

## Asking for finish

Run in a terminal, `finish` asks its questions interactively. When Claude records the values instead, it must always ask the author and never guess, and then pass the answers with `--set`.

```sh
./arcade finish 001 --set outcome=completed --set size=S --set work_hours=3.5 --set ai_models=<model> \
  --set fun=4 --set "stuck=20:no sound" --set known_bugs=0 --set cut_scope=none
```

- Keep the questions within 5 minutes per game. Ask them together, and skip what the author doesn't know.
- Use `none` for what is known to be nothing. For what is unknown, leave the key out (or use `null`).
- `stuck` is "minutes until solved:what happened", and repeating it adds more items. When adding to it later, pass all the items you want to keep.
- `finish` ends with a list of what hasn't been entered yet.
- Add the values known only after sharing (`recipients`, `players` and so on) later with the same command. The time of completion doesn't change.
- `recipients` and `installed` count only the game's own installer, not the all-in-one. `players` counts everyone who played the game, in either way.
- In `verified_os`, list only the OSes on which the author actually ran the game.

## How it works

- `arcade` / `arcade.cmd` + `tool/bootstrap.ps1`: only check the name of the command, get the pinned Go, build `tool/` and call it (and do `clean`). Everything else goes into `tool/` (Go, standard library only).
- The commands are in the table in `tool/main.go`. When you add one, add its name to the lists in `arcade` and `bootstrap.ps1`, too. Put checks of the arguments in `check`, so that they run before Kompou and gek-stack are downloaded.
- `toolchain.env`: pinned versions and hashes. Don't update it unless asked. After updating Go, check that `TEST_TELEMETRY_DIR` still works (an internal variable of Go, used to keep its statistics inside the repository).
- `tool/internal/toolchain/env.go` makes the environment variables. `arcade` and `bootstrap.ps1` have the same settings for building `tool/`. Keep the three in line.
- The tables in `tool/internal/metrics/fields.go` (values entered by hand) and `values.go` (metrics) decide what is recorded. The words of the report are in `words.go`, in three languages.
- `launcher/`: only the list and the screen. Started by arcade, it plays the sources: the internal command `arcade play <id>` starts the game and writes `plays.jsonl`. Installed from a pack, it starts the finished programs in its folder `games` and records nothing.
- Each game has its own Kompou project in `cabinets/<id>/installer/`, and the all-in-ones have theirs in `launcher/installer/` and `launcher/webview/installer/`. They don't share an `upgradeCode`, so all can be installed side by side. Never change the ones in `launcher/app.json` and `launcher/webview/app.json`, either.
- `launcher/cmd/build` compiles the games again from their sources and doesn't touch their folders or records. Packs aren't part of the measurements. The font of the launcher and its license are in `launcher/fonts/`. Replace both together.
- `launcher/webview/`: the launcher of `pack --webview`. `main.go` opens the window with glaze and serves the folder `web` next to it (in `Contents/Resources` on macOS). What differs between the systems is in `window_*.go`. Each game runs in a frame (`web/play.html`), and `web/files.js` gives it files, which `saves.go` keeps where the installed game does. The games themselves aren't changed for it, so check a game there, too, if it uses anything that a browser doesn't have.
- `cabinets/000-template-check/`: the unchanged template, for checking arcade itself. It isn't counted.
- After changing `tool/` or `launcher/`, make sure `./arcade exec tool go test ./...` and `./arcade exec launcher go test ./...` pass.
- `docs/images/pipeline*.svg` show the whole build system. When the flow changes, update all three.
- `docs/launcher*.md` and `docs/images/launcher-*.svg` explain how the launchers are built and how they work. When you change a launcher or `launcher/cmd/build`, bring them in line, too.
- Write `tool/bootstrap.ps1` in ASCII only, because Windows PowerShell 5.1 garbles other characters.
