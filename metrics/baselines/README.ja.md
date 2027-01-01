# 比較対象の記録

[English](README.md) | 日本語 | [简体中文](README.zh-CN.md)

`cabinets/` のゲームと**同じ仕様**のゲームを、別のスタックで作ったときの記録を置きます。スタックは何種類でも足せます。ファイル名は `<ゲームの ID>--<スタック名>.json` です（例: `001-star-ring--godot.json`。スタック名は半角の英小文字、数字、`-`、`.`）。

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
    "build_seconds": { "value": null, "source": "estimated", "note": "根拠を書く" }
  }
}
```

- `source` は、自分で作って測った値なら `measured`、調べた値や見積もりなら `estimated` です。推定値はレポートに「推定」と表示し、優劣の判定には使いません。
- `built_first` は先に作ったほうで、`gek-stack` か `baseline` です。不明なら `""` にします。
- `same_spec` が `false` の記録と、gek-stack 側が完成していない記録は、判定しません。
- 不明な値は `null` にするか、項目ごと省きます。
- 金額（`ai_cost`、`other_cost`、`total_cost`、`cost_per_player`、`price`）は、ここに書くとエラーになります。`metrics/private/baselines/` に同じ名前のファイルを作り、`{"ai_cost": {"value": 0, "source": "measured"}}` のように `metrics` の中身だけを書いてください。

## 使える指標

| キー | 内容 | 単位 |
| --- | --- | --- |
| `playable_hours` / `dist_hours` | 着手から、初プレイ可能 / 配布物の完成まで | 時間 |
| `work_hours` | 実作業時間 | 時間 |
| `build_failures` | ビルド失敗回数 | 回 |
| `stuck_minutes` | 詰まった時間の合計 | 分 |
| `fun` | 作る楽しさ | 1〜5 |
| `windows_bytes` / `macos_bytes` | 1 人に渡すファイルの大きさ | バイト |
| `build_seconds` | 配布物のビルド時間 | 秒 |
| `startup_ms` | プロセスの開始からウィンドウが見えるまで | ミリ秒 |
| `known_bugs` | 既知の不具合数 | 件 |
| `install_rate` / `blocked_rate` | 渡した人のうち、インストールできた / OS の警告で止まった割合 | % |
| `players` | 遊んだ人数 | 人 |
| `built_os` / `verified_os` | ビルドした / 動作を確かめた OS の数 | 個 |
| `replay_rate` | もう一度遊びたい人の割合 | % |
| `ai_cost`、`other_cost`、`total_cost`、`cost_per_player`、`price` | AI 利用料、そのほかの費用、総コスト、1 人に遊んでもらうまでのコスト、払ってもよい金額 | `metrics/config.json` の通貨 |
