# RV-8

English | [日本語](README.ja.md) | [简体中文](README.zh-CN.md)

Reversi in the shape of a small synthesizer, with a taste of Stockholm.

- The board is an 8-step sequencer. Black discs play a mallet, and white ones play the bass. Each disc that turns over plays a note, too.
- The town on the display has 8 houses with 8 windows each: one window for each square of the board. White discs turn the light on, and black ones close the curtains. The day goes by as the board fills up.
- Play against the computer or with a friend. The levels are called fika (a coffee break), lagom (just right) and storm.

| Mouse | Key | Gamepad | What it does |
| --- | --- | --- | --- |
| Click a pad | Arrows, then Enter or Space | D-pad or left stick, then A | Puts a disc there. Orange lights show where you can |
| Knobs: drag up or down, click, right-click or scroll | 1 2 3 4, with Shift to go back | LB RB choose one, LT RT turn it | Level, tempo, mood and volume |
| `new` `undo` | N, U | Hold Start, B | Starts again, takes back your last move |
| `black` / `white` / `both` | S | Y | Chooses your side, or two players |
| `loop` | L | X | Starts and stops the music |
| `full` | F | Back | Switches to full screen |

The letters are those of an Xbox controller. On other gamepads, use the button in the same place, for example the cross of a PlayStation controller for A.

Run these commands in the root of the repository. On Windows, use `.\arcade.cmd` in place of `./arcade`.

```sh
./arcade run 001-rv-8                     # play
./arcade exec 001-rv-8 go test ./...      # test
./arcade build 001-rv-8                   # make the installers in dist/
```

For the terms of use of this game's code, see the [README of the repository](../../README.md). The build collects the third-party licenses for the installers in `THIRD_PARTY_LICENSES.txt`.
