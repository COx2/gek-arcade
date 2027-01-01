# 对比对象的记录

[English](README.md) | [日本語](README.ja.md) | 简体中文

这里存放用其他技术栈制作的、与 `cabinets/` 中某个游戏**规格相同**的游戏的记录。技术栈的种类不限。文件名为 `<游戏 ID>--<技术栈名>.json`，例如 `001-star-ring--godot.json`。技术栈名使用小写英文字母、数字、`-` 和 `.`。

```json
{
  "schema": 1,
  "game": "001-star-ring",
  "stack": "Godot",
  "same_spec": true,
  "built_first": "gek-stack",
  "made_at": "2027-02-07",
  "versions": { "godot": "4.x" },
  "ai_models": [],
  "notes": "",
  "metrics": {
    "work_hours": { "value": null, "source": "measured" },
    "build_seconds": { "value": null, "source": "estimated", "note": "写明依据" }
  }
}
```

- 自己制作并测量的值，`source` 写 `measured`；查到的值或估算的值写 `estimated`。报告中会标明“估计”，且不用于判定优劣。
- `built_first` 表示先制作的一方，取值为 `gek-stack` 或 `baseline`。不明时写 `""`。
- `same_spec` 为 `false` 的记录，或 gek-stack 一方尚未完成的记录，不进行判定。
- 不明的值写 `null`，或省略该项。
- 金额（`ai_cost`、`other_cost`、`total_cost`、`cost_per_player`、`price`）写在这里会报错。请在 `metrics/private/baselines/` 中创建同名文件，只写 `metrics` 的内容，例如 `{"ai_cost": {"value": 0, "source": "measured"}}`。

## 可用的指标

| 键 | 内容 | 单位 |
| --- | --- | --- |
| `playable_hours` / `dist_hours` | 从开始到首次可玩 / 安装包完成 | 小时 |
| `work_hours` | 实际工作时间 | 小时 |
| `build_failures` | 构建失败次数 | 次 |
| `stuck_minutes` | 卡住的总时间 | 分钟 |
| `fun` | 制作的乐趣 | 1〜5 |
| `windows_bytes` / `macos_bytes` | 交给一个人的文件大小 | 字节 |
| `build_seconds` | 构建分发文件所需时间 | 秒 |
| `startup_ms` | 从进程启动到窗口出现 | 毫秒 |
| `known_bugs` | 已知缺陷数 | 个 |
| `install_rate` / `blocked_rate` | 收到的人中安装成功 / 因系统警告而中止的比例 | % |
| `players` | 玩过的人数 | 人 |
| `built_os` / `verified_os` | 已构建 / 已验证的系统数 | 个 |
| `replay_rate` | 想再玩一次的人的比例 | % |
| `ai_cost`、`other_cost`、`total_cost`、`cost_per_player`、`price` | AI 使用费、其他费用、总成本、每位玩家的成本、愿意支付的金额 | `metrics/config.json` 中的货币 |
