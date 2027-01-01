# Template Check

[English](README.md) | [日本語](README.ja.md) | 简体中文

这是未经改动的 gek-stack template，用于验证 arcade 本身，不计入效果测量的统计。

请在仓库根目录运行以下命令。在 Windows 上，请将 `./arcade` 换成 `.\arcade.cmd`。

```sh
./arcade run 000-template-check                     # 玩游戏
./arcade exec 000-template-check go test ./...      # 测试
./arcade build 000-template-check                   # 在 dist/ 中生成安装包
```

本游戏代码的使用条件请参阅[仓库的 README](../../README.zh-CN.md)。构建时会把安装包所含第三方软件的许可证文本收集到 `THIRD_PARTY_LICENSES.txt`。
