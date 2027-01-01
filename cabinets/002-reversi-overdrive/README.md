# Reversi Overdrive

English | [日本語](README.ja.md) | [简体中文](README.zh-CN.md)

Reversi in 3D, with far too many effects. It's drawn with [Tetra3D](https://github.com/SolarLune/tetra3d).

> **Warning:** This game has bright flashes and shaking pictures. Press C (Y on a gamepad) to turn on the calm mode, which reduces them.

- Every disc falls from the sky like a meteor. Lightning jumps from it to the discs it turns over, one combo at a time.
- Taking a corner calls for slow motion, a pillar of light and a camera that flies around the board.
- The fuller the board, the higher the overdrive, and the more instruments join the music.
- At the end, the discs fly into two towers to be counted. The lower one explodes.

## The reversi chain

There is one rule that ordinary reversi doesn't have. With a chain, the discs that were just turned over work like discs that were just put down, so they turn over others, too.

- Each side has 3 charges for a whole game. Each link of a chain uses one of them.
- So you can set off one chain with 3 links, or 3 chains with one link each, or anything in between.
- Choose the length (up to the charges you have left) before you put down the disc. The discs that will turn over float, and lines show the way of the chain.
- Links that turn nothing over are free.
- A chain doesn't change where you can play. The computer has 3 charges, too.

| Key or mouse | Gamepad | What it does |
| --- | --- | --- |
| Mouse, or arrows and Enter | D-pad or left stick, and A | Chooses in the menu, and puts down a disc |
| X or right click | X | Makes the chain of the next move longer: 1, 2, 3, off |
| Hold the mouse button, Space or Enter | Hold A | Fast-forward |
| C | Y | Calm mode: fewer flashes, less shaking |
| M | RB | Music on or off |
| F | Back | Full screen |
| Esc | Start | Back to the title |

The letters are those of an Xbox controller. On other gamepads, use the button in the same place, for example the cross of a PlayStation controller for A. In the title, Start begins the game, too.

Run these commands in the root of the repository. On Windows, use `.\arcade.cmd` in place of `./arcade`.

```sh
./arcade run 002-reversi-overdrive                     # play
./arcade exec 002-reversi-overdrive go test ./...      # test
./arcade build 002-reversi-overdrive                   # make the installers in dist/
```

For the terms of use of this game's code, see the [README of the repository](../../README.md). The build collects the third-party licenses for the installers in `THIRD_PARTY_LICENSES.txt`.
