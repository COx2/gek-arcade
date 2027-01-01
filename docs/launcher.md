# The launchers

English | [日本語](launcher.ja.md) | [简体中文](launcher.zh-CN.md)

This page explains how the launchers of gek-arcade are built and how they work. It's for people who want to change them or to find the cause of a problem. To just play, see the [README](../README.md).

There are two launchers. Both show the same kind of list, and both can be installed side by side.

| | Normal | WebView |
| --- | --- | --- |
| Made by | `arcade pack` | `arcade pack --webview` |
| Sources | `launcher/` | `launcher/webview/` |
| The screen is drawn by | Ebitengine | A web page in the WebView of the system |
| Games are | Programs for each system | WebAssembly, the same files for all systems |
| A game runs in | A process and a window of its own | The window of the launcher |
| Good for | Speed | Keeping everything in one window |

The normal one is also what opens when you start `arcade` without a command. Then it plays the sources in `cabinets/` instead of finished programs.

## Build system

![The parts of the build system: what goes in, what does the work, and what comes out](images/launcher-build-system.svg)

Three programs share the work.

- **`arcade pack`** (`tool/`) decides what to build. It reads the records in `metrics/games/` and takes only completed games, or the others, too, with `--unfinished`. Then it starts the next program with the pinned Go and Kompou from `.toolchain/`.
- **`launcher/cmd/build`** does the building. It knows nothing about the records. It only gets the systems and the folders of the games.
- **Kompou** makes the installers. What goes where is written in `installer.ts`, one for each launcher.

Each launcher has an `app.json` of its own. Its `upgradeCode` is how Windows recognizes an earlier version of the same launcher, so it must never change. Since the two are different, neither launcher replaces the other.

The games are compiled again from their sources each time. Their folders and records stay as they are, and a pack isn't part of the measurements.

## Build pipeline

![The steps of the build: check and prepare, compile for pack or for pack --webview, and make the installers](images/launcher-pipeline.svg)

1. **Check and prepare.** `launcher/build/` is emptied, so that a game that was taken out can't stay in the installers. The licenses come from the Go modules that the chosen programs really use on their systems.
2. **Compile.**
   - `pack` makes a program of each game for Windows, and for both CPUs of the Mac. The two for the Mac are joined into one file.
   - `pack --webview` does the same only for the launcher. Each game is compiled once, for `js/wasm`. `wasm_exec.js`, which connects it to the browser, has to come from the same version of Go, so it's copied from the pinned one.
3. **Lay out the files** in `launcher/build/staging/`, as they will be after the installation. The programs look for their games there:

   | | Windows | macOS (inside the `.app`) |
   | --- | --- | --- |
   | Normal | `games/<ID>/` next to the `.exe` | `Contents/Resources/games/<ID>/` |
   | WebView | `web/` next to the `.exe` | `Contents/Resources/web/` |

4. **Make the installers** in `launcher/dist/`: two `.msi` files (English and Japanese), a `.pkg` and a `.dmg`, and an uninstaller for macOS.

Windows and macOS can both build everything. Only a Mac can sign the `.app` as a whole, though, because that needs `codesign`. To sign the installers, put the path of the signing settings into `SIGNING_WINDOWS` or `SIGNING_MACOS`. Without them, they stay unsigned.

## System architecture

![Three ways to play, and the parts inside the launcher with the WebView](images/launcher-architecture.svg)

### The normal launcher

The launcher only shows the list and waits for the game to end. Each game is a process of its own, so a crash doesn't take the launcher with it, and the last output of the game appears in the list.

- Started by `arcade`, it runs the internal command `arcade play <id>`. That compiles the game and writes the play to `.local/plays.jsonl`. Saved data goes into `.local/userdata/<id>/`, apart from that of an installed game.
- Installed, it starts the finished programs and records nothing. Saved data goes where the game keeps it when it's installed by itself.

### The launcher with the WebView

A Go program opens the window with [glaze](https://github.com/crgimenes/glaze) and shows a page in it. Windows uses the WebView2 Runtime, and macOS its own WebKit. This is what happens when you play a game:

1. `index.html` asks `saves.go` for all saved files of the game.
2. It adds a frame with `play.html`. `files.js` shows the saved files to the game as an ordinary folder.
3. `play.html` loads `<ID>.wasm` and starts it with `wasm_exec.js`.
4. Each time the game closes a file it has written, the file goes to `saves.go`, one after another.
5. When the game ends, or you go back to the list, the frame is removed, and the memory and the sound of the game go with it. After a crash, the list shows the last output.

The games aren't changed for this. What a browser lacks is made up for around them:

| What | How | Why |
| --- | --- | --- |
| Files | Go's calls for files end up in `files.js`, and `saves.go` writes to the disk | A browser has no folders, so scores would be lost |
| Access to the page | The page has an address of its own, `gek-arcade://app/` | Other programs can't reach it, as no port is open |
| Protection of other files | `saves.go` opens only the folder of the game | A mistake in a game can't touch anything else |
| Sound | `play.html` lets Ebitengine's audio driver ask for more sound earlier, with 43 ms left instead of 21 | The sound shares a thread with the picture, so one slow frame would make a gap |
| Full screen | The Go program makes the window larger | The browser's own full screen ends at Esc, which games use themselves |
| Keys of the launcher | `play.html` looks at each key before the game does | Ebitengine keeps every key for itself, even ⌘Q |

What differs between the systems is in `window_windows.go` and `window_darwin.go`.

### Limits of the WebView

- WebAssembly runs a game on a single thread. While a computer player is thinking, the picture and the sound can stop, unless the game takes short breaks for them, as RV-8 does.
- Games run slower than as programs. Above all, drawing many paths of Ebitengine's `vector` in every frame takes long enough to break up the sound.
- A game can't use what a browser doesn't have, such as other programs or the files of the user.
- On macOS, leaving full screen with the green button can leave the bar above the game hidden. Press the key of the game for full screen once more, or go back to the list with ⌘[.

## Where to change what

| To change | Look at |
| --- | --- |
| Which games are packed, and the options | `pack` in `tool/commands.go` |
| The steps of the build | `launcher/cmd/build/main.go`, and `webview.go` for `--webview` |
| Files, shortcuts and texts of the installers | `launcher/installer/`, `launcher/webview/installer/` |
| The screen of the normal launcher | `launcher/screen.go` (drawing), `launcher/menu.go` (choosing and starting) |
| The screen of the WebView launcher | `launcher/webview/web/index.html` |
| How a game runs in the WebView | `launcher/webview/web/play.html`, `files.js` |
| The version, before sharing a new pack | `launcher/app.json` or `launcher/webview/app.json` |

Afterwards, run the tests, and make a pack to try it. `--check` adds game 000, so you can do this even without a completed game.

```sh
./arcade exec tool go test ./...
./arcade exec launcher go test ./...
./arcade pack --webview --check
```

The tests don't open a window. Start the launcher in `launcher/build/staging/` and play a game to check the rest: keys, sound, full screen, and whether scores are still there after a restart.
