# 启动器的工作原理

[English](launcher.md) | [日本語](launcher.ja.md) | 简体中文

本文说明 gek-arcade 的启动器如何构建、如何运行，面向想要修改启动器或查找问题原因的人。如果只想玩游戏，请看 [README](../README.zh-CN.md)。

启动器有两个，都显示游戏列表，并且可以同时安装。

| | 普通版 | WebView 版 |
| --- | --- | --- |
| 生成命令 | `arcade pack` | `arcade pack --webview` |
| 源代码 | `launcher/` | `launcher/webview/` |
| 画面由谁绘制 | Ebitengine | 系统 WebView 中的网页 |
| 游戏的形式 | 每个系统各自的程序 | WebAssembly（所有系统使用相同的文件） |
| 游戏在哪里运行 | 游戏自己的进程和窗口 | 启动器的窗口内 |
| 适合 | 运行速度 | 一切都在一个窗口内完成 |

不带命令启动 `arcade` 时打开的也是普通版。这时它运行的是 `cabinets/` 中的源代码，而不是编译好的程序。

## 构建系统

![构建系统的组成：输入、处理、输出](images/launcher-build-system.zh-CN.svg)

工作由三个程序分担。

- **`arcade pack`**（`tool/`）决定要生成什么。它读取 `metrics/games/` 中的记录，只选择已完成的游戏；加上 `--unfinished` 时也包含其余游戏。然后用 `.toolchain/` 中固定版本的 Go 和 Kompou 启动下一个程序。
- **`launcher/cmd/build`** 负责实际构建。它不了解游戏的记录，只接收目标系统和游戏的文件夹。
- **Kompou** 生成安装包。哪些文件放在哪里写在 `installer.ts` 中，每个启动器各有一份。

每个启动器也有自己的 `app.json`。其中的 `upgradeCode` 用来让 Windows 识别同一启动器的旧版本，因此绝不能更改。两个启动器的值不同，所以安装其中一个不会替换另一个。

每次都会从源代码重新编译游戏，不改动游戏的文件夹和记录。pack 不计入测量。

## 构建流水线

![构建步骤：检查和准备、pack 与 pack --webview 各自的编译、生成安装包](images/launcher-pipeline.zh-CN.svg)

1. **检查和准备。** 清空 `launcher/build/`，以免已经去掉的游戏留在安装包里。许可证文本来自所选程序在目标系统上实际使用的 Go 模块。
2. **编译。**
   - `pack` 把每个游戏编译成 Windows 程序，以及 Mac 两种 CPU 的程序。Mac 的两个程序会合并成一个文件。
   - `pack --webview` 只为启动器生成各系统的程序。每个游戏只针对 `js/wasm` 编译一次。连接游戏和浏览器的 `wasm_exec.js` 必须来自同一版本的 Go，因此从固定版本的 Go 中复制。
3. **排列文件。** 在 `launcher/build/staging/` 中按安装后的位置排列。启动器在以下位置查找游戏：

   | | Windows | macOS（`.app` 内部） |
   | --- | --- | --- |
   | 普通版 | `.exe` 旁边的 `games/<ID>/` | `Contents/Resources/games/<ID>/` |
   | WebView 版 | `.exe` 旁边的 `web/` | `Contents/Resources/web/` |

4. **生成安装包。** 在 `launcher/dist/` 中生成两个 `.msi`（英文和日文）、`.pkg`、`.dmg`，以及 macOS 的卸载程序。

Windows 和 macOS 都能生成全部内容。不过，对整个 `.app` 签名需要 `codesign`，因此只能在 Mac 上进行。要给安装包签名，请把签名设置文件的路径放入 `SIGNING_WINDOWS` 或 `SIGNING_MACOS`；不设置时，安装包没有签名。

## 系统架构

![三种游玩方式，以及 WebView 版的内部](images/launcher-architecture.zh-CN.svg)

### 普通版

启动器只显示列表，并等待游戏结束。每个游戏都是独立的进程，因此即使游戏崩溃，启动器也会保留，并在列表画面上显示游戏最后的输出。

- 由 `arcade` 启动时，它调用内部命令 `arcade play <id>`。该命令编译并运行游戏，把游玩情况写入 `.local/plays.jsonl`。存档位于 `.local/userdata/<id>/`，不会与已安装游戏的存档混在一起。
- 安装版启动编译好的程序，不做任何记录。存档位置与单独安装游戏时相同。

### WebView 版

Go 程序用 [glaze](https://github.com/crgimenes/glaze) 打开窗口，并在其中显示网页。Windows 使用 WebView2 运行时，macOS 使用自带的 WebKit。玩一个游戏时，依次发生以下事情：

1. `index.html` 从 `saves.go` 获取该游戏的所有存档文件。
2. 添加一个包含 `play.html` 的框架。`files.js` 把存档文件作为普通文件夹提供给游戏。
3. `play.html` 加载 `<ID>.wasm`，并用 `wasm_exec.js` 运行它。
4. 每当游戏关闭写入过的文件，文件内容就会交给 `saves.go`，按顺序逐个写入。
5. 游戏结束或返回列表时，框架会被移除，游戏占用的内存和声音也随之消失。如果游戏崩溃，列表画面会显示最后的输出。

游戏本身不为此做任何更改。浏览器缺少的功能在游戏外部补足：

| 内容 | 方法 | 原因 |
| --- | --- | --- |
| 文件 | `files.js` 接收 Go 的文件操作，`saves.go` 写入磁盘 | 浏览器没有文件夹，否则分数会丢失 |
| 页面的地址 | 使用专用地址 `gek-arcade://app/` | 不打开端口，其他程序无法访问 |
| 保护其他文件 | `saves.go` 只打开该游戏的文件夹 | 即使游戏有错误，也不会影响其他文件 |
| 声音 | `play.html` 让 Ebitengine 的音频驱动在剩余 43 ms 时（而不是 21 ms）就请求后续声音 | 声音与画面共用一个线程，只要有一帧变慢，声音就会中断 |
| 全屏 | 由 Go 程序放大窗口 | 浏览器的全屏按 Esc 就会退出，而游戏自己也使用 Esc |
| 启动器的按键 | `play.html` 先于游戏查看每个按键 | Ebitengine 会接收所有按键，连 ⌘Q 也不例外 |

各系统的差异位于 `window_windows.go` 和 `window_darwin.go` 中。

### WebView 版的限制

- WebAssembly 游戏在单个线程上运行。电脑玩家思考时，画面和声音可能会停顿。像 RV-8 那样在思考中加入短暂的间歇，就不会停顿。
- 运行速度比普通版慢。尤其是每帧用 Ebitengine 的 `vector` 绘制大量路径时，耗时会长到使声音中断。
- 无法使用浏览器没有的功能，例如启动其他程序，或读写用户的文件。
- 在 macOS 上用绿色按钮退出全屏后，游戏上方的栏可能仍然隐藏。请再按一次游戏的全屏键，或按 ⌘[ 返回列表。

## 在哪里修改

| 要修改的内容 | 查看位置 |
| --- | --- |
| 如何选择游戏、选项 | `tool/commands.go` 中的 `pack` |
| 构建步骤 | `launcher/cmd/build/main.go`，`--webview` 见 `webview.go` |
| 安装包的文件、快捷方式和文字 | `launcher/installer/`、`launcher/webview/installer/` |
| 普通版的画面 | `launcher/screen.go`（绘制）、`launcher/menu.go`（选择和启动） |
| WebView 版的画面 | `launcher/webview/web/index.html` |
| 游戏在 WebView 版中的运行方式 | `launcher/webview/web/play.html`、`files.js` |
| 分发新版本之前的版本号 | `launcher/app.json` 或 `launcher/webview/app.json` |

修改后，请运行测试，并生成一个 pack 试用。加上 `--check` 会包含游戏 000，因此即使没有已完成的游戏也能试用。

```sh
./arcade exec tool go test ./...
./arcade exec launcher go test ./...
./arcade pack --webview --check
```

测试不会打开窗口。按键、声音、全屏，以及重新启动后分数是否还在，请启动 `launcher/build/staging/` 中的启动器，玩一个游戏来确认。
