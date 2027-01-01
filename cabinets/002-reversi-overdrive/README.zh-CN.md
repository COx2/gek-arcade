# Reversi Overdrive

[English](README.md) | [日本語](README.ja.md) | 简体中文

特效过剩的 3D 黑白棋，使用 [Tetra3D](https://github.com/SolarLune/tetra3d) 绘制。

> **注意：** 本游戏有强烈的闪光和画面晃动。按 C 键可开启 CALM 模式来减弱这些效果。

- 每枚棋子都像陨石一样从天而降，闪电从落点跃向对方的棋子，一边累积连击一边翻转它们。
- 占领角落时会出现慢动作和光柱，镜头还会绕着棋盘飞行。
- 棋盘越满，OVERDRIVE 越高，加入音乐的乐器也越多。
- 最后，棋子会飞成两座塔来计数，较低的那座会爆炸。

| 按键、鼠标 | 作用 |
| --- | --- |
| 鼠标，或方向键和 Enter | 选择菜单、落子 |
| 按住鼠标键、空格或 Enter | 快进 |
| C | CALM 模式：减少闪光和晃动 |
| M | 打开或关闭音乐 |
| F | 切换全屏 |
| Esc | 返回标题 |

请在仓库根目录运行以下命令。在 Windows 上，请将 `./arcade` 换成 `.\arcade.cmd`。

```sh
./arcade run 002-reversi-overdrive                     # 玩游戏
./arcade exec 002-reversi-overdrive go test ./...      # 测试
./arcade build 002-reversi-overdrive                   # 在 dist/ 中生成安装包
```

本游戏代码的使用条件请参阅[仓库的 README](../../README.zh-CN.md)。构建时会把安装包所含第三方软件的许可证文本收集到 `THIRD_PARTY_LICENSES.txt`。
