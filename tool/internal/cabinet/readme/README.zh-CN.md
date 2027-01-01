# @NAME@

@LINKS@

（在这里用一两行介绍这个游戏）

请在仓库根目录运行以下命令。在 Windows 上，请将 `./arcade` 换成 `.\arcade.cmd`。

```sh
./arcade run @ID@                     # 玩游戏
./arcade exec @ID@ go test ./...      # 测试
./arcade build @ID@                   # 在 dist/ 中生成安装包
```

本游戏代码的使用条件请参阅[仓库的 README](../../README.zh-CN.md)。构建时会把安装包所含第三方软件的许可证文本收集到 `THIRD_PARTY_LICENSES.txt`。
