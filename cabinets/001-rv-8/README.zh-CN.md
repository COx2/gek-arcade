# RV-8

[English](README.md) | [日本語](README.ja.md) | 简体中文

外形像小型合成器的黑白棋，带一点斯德哥尔摩的风情。

- 棋盘是 8 步音序器。黑子奏出木琴般的音色，白子奏出贝斯。每枚棋子翻转时也会发出一个音。
- 屏幕里的小镇有 8 栋房子，每栋 8 扇窗，每扇窗对应棋盘上的一格。白子点亮灯光，黑子拉上窗帘。随着棋盘被填满，天色渐暗。
- 可以与电脑对战，也可以两人对战。难度有 fika（喝咖啡的时间）、lagom（恰到好处）和 storm（风暴）。

| 鼠标 | 按键 | 手柄 | 作用 |
| --- | --- | --- | --- |
| 点击方格 | 方向键，然后按 Enter 或空格 | 十字键或左摇杆，然后按 A | 落子。橙色的灯表示可以落子的位置 |
| 上下拖动、点击、右键点击或滚动旋钮 | 1 2 3 4（按住 Shift 反向） | LB RB 选择，LT RT 转动 | 难度（level）、速度（tempo）、氛围（mood）和音量（volume） |
| `new` `undo` | N、U | 长按 Start、B | 重新开始、撤销自己的上一步 |
| `black` / `white` / `both` | S | Y | 选择自己的颜色，或两人对战 |
| `loop` | L | X | 播放或停止音乐 |
| `full` | F | Back | 切换全屏 |

手柄的按键名称以 Xbox 手柄为准。使用其他手柄时，请按相同位置的按键，例如 A 对应 PlayStation 手柄的 × 键。

请在仓库根目录运行以下命令。在 Windows 上，请将 `./arcade` 换成 `.\arcade.cmd`。

```sh
./arcade run 001-rv-8                     # 玩游戏
./arcade exec 001-rv-8 go test ./...      # 测试
./arcade build 001-rv-8                   # 在 dist/ 中生成安装包
```

本游戏代码的使用条件请参阅[仓库的 README](../../README.zh-CN.md)。构建时会把安装包所含第三方软件的许可证文本收集到 `THIRD_PARTY_LICENSES.txt`。
