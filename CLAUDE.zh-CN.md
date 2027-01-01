# gek-arcade

[English](CLAUDE.md) | [日本語](CLAUDE.ja.md) | 简体中文

Claude Code 读取的是英文版 `CLAUDE.md`。本译文供人阅读。

这个仓库每个星期日增加一个用 gek-stack（Go + Ebitengine + Kompou）制作的小游戏，目的是测量 gek-stack 的效果。

## 每周流程

new → 制作 → build → finish → score

1. `./arcade new <name>`（Windows 上为 `.\arcade.cmd`）。名称使用小写英文字母、数字和 `-`。此时会记录开始时间。
2. 制作游戏。用 `./arcade run <id>` 运行，用 `./arcade exec <id> go test ./...` 测试。同时用三种语言填写 `cabinet.json` 的 `description` 和 `controls`，以及游戏的 README。
3. `./arcade build <id>`。首次构建会在 `app.json` 中写入 `upgradeCode`。请务必提交，此后不要更改。
4. `./arcade finish <id>`。按照下文“finish 的提问方式”进行。
5. `./arcade score`。更新三种语言的 `SCORES` 和 README 中的游戏列表。

要一次分发全部游戏时，运行 `./arcade pack`。默认只包含已完成的游戏，加上 `--unfinished` 则包含其余游戏。加上 `--webview` 则改为生成把游戏编译成 WebAssembly、在一个窗口内游玩的启动器。每次分发新版本之前，都要提高 `launcher/app.json`（`--webview` 时为 `launcher/webview/app.json`）中的 `version`，否则 Windows 不会替换已安装的版本。

## 规则

- 必须通过 arcade（`run`、`build`、`exec`）使用 go 和 kompou。直接调用会使用系统中的版本，也不会计入测量。
- 不要更改指定游戏以外的文件夹。
- 游戏之间不共享代码。即使需要类似的代码，也写在该游戏内部。
- 每个游戏的规模应能在一天内完成。如果完不成，就缩小范围，并把削减的内容记录到 `cut_scope`。
- 不要手动编辑 `SCORES.md`、`SCORES.ja.md` 和 `SCORES.zh-CN.md`。README 中 `games:start` 与 `games:end` 之间的部分也一样。
- 不要为了让测量值更好看而做调整。失败和未完成的游戏也要保留在记录中（`outcome=unfinished`）。不要改写 `metrics/games/` 中自动记录的值。
- 不明的值保持为 null，绝不用 0 或猜测来填补。
- 不记录测试者姓名等个人信息。
- 不要在进入 git 的文件、提交信息或 Issue 中写金额。金额只能放在 `metrics/config.json` 和 `metrics/private/` 中。
- 不要创建 LICENSE 文件。

## 书写方式

- 代码注释和屏幕上显示的消息都用英文书写。
- 缩进使用空格，不使用制表符。Go 代码遵循 gofmt 的格式，只是把每个制表符换成 4 个空格。写完后用 `./arcade fmt <id|tool|launcher>` 整理。不要使用 gofmt 或 `go fmt`，因为它们会恢复制表符。`go.mod` 由 go 命令写入，可以保留制表符。
- 文档以英文（`README.md` 等）为主，并提供日文版（`.ja.md`）和中文版（`.zh-CN.md`）。更改其中一份时，三份内容要保持一致。

## finish 的提问方式

在终端中运行 `finish` 会以交互方式提问。由 Claude 代为记录时，不得猜测，必须向作者提问，再用 `--set` 传入。

```sh
./arcade finish 001 --set outcome=completed --set size=S --set work_hours=3.5 --set ai_models=<模型名> \
  --set fun=4 --set "stuck=20:没有声音" --set known_bugs=0 --set cut_scope=none
```

- 每个游戏的提问应在 5 分钟内完成。集中提问，不清楚的就跳过。
- 已知“没有”的写 `none`；不清楚的不要指定（或写 `null`）。
- `stuck` 的格式是“解决所用分钟数:内容”，重复指定可增加条数。之后补充时，要把想保留的条目全部写上。
- `finish` 结束时会列出尚未填写的项目。
- 分发后才知道的值（`recipients`、`players` 等）之后用同一命令补充。完成时间不会改变。
- `recipients` 和 `installed` 只统计该游戏自己的安装包，不包括全部合一的安装包。`players` 统计以任一方式玩过该游戏的所有人。
- `verified_os` 只写作者实际运行并确认过的系统。

## 工作原理

- `arcade` / `arcade.cmd` + `tool/bootstrap.ps1`：只负责检查命令名、准备固定版本的 Go，构建并调用 `tool/`（`clean` 也在这里执行）。其他处理都写在 `tool/`（只用标准库的 Go）中。
- 命令都在 `tool/main.go` 的表中。添加命令时，也要把名称加到 `arcade` 和 `bootstrap.ps1` 的列表中。参数检查写在 `check` 中，在下载 Kompou 和 gek-stack 之前完成。
- `toolchain.env`：固定的版本和哈希值。没有指示就不要更新。更新 Go 之后，要确认 `TEST_TELEMETRY_DIR`（Go 的内部变量，用来避免把统计信息写到仓库之外）仍然有效。
- 环境变量由 `tool/internal/toolchain/env.go` 生成。`arcade` 和 `bootstrap.ps1` 中也有用于构建 `tool/` 的相同设置，更改时三处要保持一致。
- 手动记录的项目由 `tool/internal/metrics/fields.go` 中的表决定，指标由 `values.go` 中的表决定。报告的文字以三种语言写在 `words.go` 中。
- `launcher/`：只负责列表和画面。由 arcade 启动时，运行的是源代码中的游戏，由内部命令 `arcade play <id>` 启动游戏并写入 `plays.jsonl`。通过全部合一的安装包安装时，它启动自己 `games` 文件夹中的成品，不做任何记录。
- 每个游戏在 `cabinets/<id>/installer/` 中有自己的 Kompou 项目，全部合一的安装包则使用 `launcher/installer/` 和 `launcher/webview/installer/` 中的项目。它们的 `upgradeCode` 各不相同，因此可以同时安装。`launcher/app.json` 和 `launcher/webview/app.json` 中的 `upgradeCode` 同样不要更改。
- `launcher/cmd/build` 会从源代码重新编译游戏，不改动游戏的文件夹和记录。全部合一的安装包不计入测量。启动器的字体及其许可证文本位于 `launcher/fonts/`，更换时两者要一起替换。
- `launcher/webview/`：`pack --webview` 的启动器。`main.go` 用 glaze 打开窗口，并显示旁边 `web` 文件夹（macOS 上位于 `Contents/Resources` 中）中的内容。各系统的差异在 `window_*.go` 中。每个游戏在一个框架（`web/play.html`）中运行，`web/files.js` 向游戏提供文件，`saves.go` 把它们保存在与单独安装的游戏相同的位置。游戏本身不为此做任何更改，因此如果游戏使用了浏览器没有的功能，也要在这里检查。
- `cabinets/000-template-check/`：未经改动的 template，用于验证 arcade 本身，不计入统计。
- 更改 `tool/` 或 `launcher/` 后，要确保 `./arcade exec tool go test ./...` 和 `./arcade exec launcher go test ./...` 通过。
- `docs/images/pipeline*.svg` 是构建系统的全貌图。流程有变化时，三份都要更新。
- `docs/launcher*.md` 和 `docs/images/launcher-*.svg` 说明启动器的构建方式和工作原理。更改启动器或 `launcher/cmd/build` 时，也要同步更新它们。
- `tool/bootstrap.ps1` 只用 ASCII 书写，因为 Windows PowerShell 5.1 会使其他字符变成乱码。
