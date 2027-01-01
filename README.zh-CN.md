# gek-arcade

[English](README.md) | [日本語](README.ja.md) | 简体中文

![GEK ARCADE：每个星期日一个小游戏。并排的街机上运行着 RV-8 和 Reversi Overdrive，旁边一台熄灯的街机等待下个星期日的游戏](docs/images/social-preview.png)

这是一个每个星期日增加一个小游戏的“游戏厅”，游戏用 [gek-stack](https://github.com/COx2/gek-stack) 制作。它同时也是一项实验：用 gek-stack（Go + Ebitengine + Kompou）能多轻松、多低成本地让别人玩到游戏？结果见 [SCORES](SCORES.zh-CN.md)。

## 游戏列表

<!-- games:start -->

| 文件夹 | 游戏 | 内容 | 状态 |
| --- | --- | --- | --- |
| [001-rv-8](cabinets/001-rv-8/) | RV-8 | 外形像小型合成器的黑白棋。棋盘就是音序器，棋子会直接变成音乐。屏幕里的水边小镇有 64 扇窗，随棋子亮起。 | 已完成 |
| [002-reversi-overdrive](cabinets/002-reversi-overdrive/) | Reversi Overdrive | 特效过剩的 3D 黑白棋。棋子像陨石一样落下，闪电翻转对方的棋子，每局 3 次的连锁让翻转继续延伸，音乐越到后面越激烈。画面有强烈闪光，按 C 可减弱。 | 已完成 |

<!-- games:end -->

## 玩法

无需事先安装 Go 或 Kompou。首次运行时会把固定版本下载到 `.toolchain/`（约 1 GB）。不会使用系统中已有的 Go 和 Kompou，也不会更改 PATH 或 shell 设置。

```sh
./arcade          # macOS
.\arcade.cmd      # Windows（PowerShell 和命令提示符均可）
```

启动器打开后，用 ↑↓ 选择，按 Enter 开始游戏。游玩的时间和时长只保存在本机的 `.local/plays.jsonl` 中，不会发送到任何地方。最高分等存档也保存在 `.local/` 中，因此与通过安装包安装的版本相互独立。

### 不使用本仓库游玩

安装包有三种，各有独立的 Kompou 项目。

- **单个游戏**：`./arcade build <id>` 根据 `cabinets/<id>/installer/` 生成。
- **全部合一**：`./arcade pack` 把启动器和所有已完成的游戏放进一个安装包，定义位于 `launcher/installer/`。它不记录游玩情况。游戏的存档位置与单独安装时相同。
- **在一个窗口内游玩的全部合一**：`./arcade pack --webview` 根据 `launcher/webview/installer/` 生成另一个启动器。它把游戏编译成 WebAssembly，并在启动器自己的窗口中运行，使用系统的 WebView：Windows 上是 10 和 11 通常自带的 WebView2 运行时，macOS 上是自带的 WebKit。运行速度比其他安装包的版本慢，电脑玩家思考时画面可能会短暂停顿。存档位置与上面相同。

## 制作

| 命令 | 作用 |
| --- | --- |
| `setup` | 只准备工具 |
| `new <name>` | 创建下一个编号的游戏，并记录开始时间 |
| `start <id>` | 记录开始时间（用 `new` 创建的游戏不需要） |
| `run <id>` | 运行游戏 |
| `build <id> [windows\|macos\|all]` | 在 `cabinets/<id>/dist/` 中生成安装包 |
| `finish <id>` | 记录完成。再次运行可补充尚未填写的值 |
| `pack [windows\|macos\|all] [--webview] [--unfinished] [--check]` | 在 `launcher/dist/` 中生成全部合一的安装包。`--webview` 则改为生成在一个窗口内游玩的版本。`--unfinished` 会同时加入未完成的游戏。`--check` 会加入游戏 000，仅供试用 |
| `score` | 重新生成三种语言的 `SCORES` 和 README 中的游戏列表 |
| `exec <id\|tool\|launcher> <命令>` | 在该文件夹中运行固定版本的 go 或 kompou |
| `fmt <id\|tool\|launcher>` | 按本仓库的格式整理 Go 代码 |
| `clean` | 删除 `.toolchain/` |

每周的流程和记录规则见 [CLAUDE.zh-CN.md](CLAUDE.zh-CN.md)，对比对象的记录格式见 [metrics/baselines/README.zh-CN.md](metrics/baselines/README.zh-CN.md)。

### 全貌

![gek-arcade 的构建系统：准备工具、从 new 到 score 的每周流程、build 的内部、全部合一的安装包、启动器](docs/images/pipeline.zh-CN.svg)

启动器的构建方式和内部原理见 [docs/launcher.zh-CN.md](docs/launcher.zh-CN.md)。

### 金额设置

本仓库是公开的，因此金额不会进入 git。如需计算，请将 `metrics/config.example.json` 复制为 `metrics/config.json`，并填写时薪（`hourly_rate`）、年度固定成本（`annual_fixed_cost`）和用于分摊固定成本的游戏数量（`fixed_cost_divisor`）。包含金额的报告位于 `metrics/private/SCORES.zh-CN.md`。`metrics/config.json`、`metrics/private/` 和 `.local/` 只存在于本机，如有需要请自行备份。

## 验证情况

| 系统 | 情况 |
| --- | --- |
| Windows 11（x64） | 已验证 |
| Windows（ARM64） | 未验证 |
| macOS（Apple 芯片、Intel） | **未验证**。也不支持测量启动时间 |

## 使用条件

**本仓库未授予任何许可证。**

- 代码仅供浏览，不允许使用、修改或再分发。
- 可以自由地通过作者分发的安装包玩游戏。
- 第三方的代码和素材适用各自的许可证。
- 不接受 Pull Request。欢迎在 Issue 中提出感想和问题报告。
