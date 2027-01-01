# Reversi Overdrive

English | [日本語](README.ja.md) | [简体中文](README.zh-CN.md)

Reversi in 3D, with far too many effects. It's drawn with [Tetra3D](https://github.com/SolarLune/tetra3d).

> **Warning:** This game has bright flashes and shaking pictures. Press C to turn on the calm mode, which reduces them.

- Every disc falls from the sky like a meteor. Lightning jumps from it to the discs it turns over, one combo at a time.
- Taking a corner calls for slow motion, a pillar of light and a camera that flies around the board.
- The fuller the board, the higher the overdrive, and the more instruments join the music.
- At the end, the discs fly into two towers to be counted. The lower one explodes.

| Key or mouse | What it does |
| --- | --- |
| Mouse, or arrows and Enter | Chooses in the menu, and puts down a disc |
| Hold the mouse button, Space or Enter | Fast-forward |
| C | Calm mode: fewer flashes, less shaking |
| M | Music on or off |
| F | Full screen |
| Esc | Back to the title |

Run these commands in the root of the repository. On Windows, use `.\arcade.cmd` in place of `./arcade`.

```sh
./arcade run 002-reversi-overdrive                     # play
./arcade exec 002-reversi-overdrive go test ./...      # test
./arcade build 002-reversi-overdrive                   # make the installers in dist/
```

For the terms of use of this game's code, see the [README of the repository](../../README.md). The build collects the third-party licenses for the installers in `THIRD_PARTY_LICENSES.txt`.
