# Template Check

English | [日本語](README.ja.md) | [简体中文](README.zh-CN.md)

The unchanged template of gek-stack, for checking arcade itself. It is not counted in the measurements.

Run these commands in the root of the repository. On Windows, use `.\arcade.cmd` in place of `./arcade`.

```sh
./arcade run 000-template-check                     # play
./arcade exec 000-template-check go test ./...      # test
./arcade build 000-template-check                   # make the installers in dist/
```

For the terms of use of this game's code, see the [README of the repository](../../README.md). The build collects the third-party licenses for the installers in `THIRD_PARTY_LICENSES.txt`.
