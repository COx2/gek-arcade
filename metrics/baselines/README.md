# Baselines

English | [日本語](README.ja.md) | [简体中文](README.zh-CN.md)

This folder holds the records of games with **the same spec** as a game in `cabinets/`, made with another stack. There can be any number of stacks. The file name is `<ID of the game>--<name of the stack>.json`, such as `001-star-ring--godot.json`. In the name of the stack, use lowercase letters, digits, `-` and `.`.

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
    "build_seconds": { "value": null, "source": "estimated", "note": "write the grounds here" }
  }
}
```

- `source` is `measured` for a value you measured by making the game, and `estimated` for one you looked up or estimated. The report marks estimates as such and never uses them for a verdict.
- `built_first` tells which one was made first: `gek-stack` or `baseline`. Use `""` if it's unknown.
- There is no verdict if `same_spec` is `false`, or if the gek-stack game isn't completed.
- For an unknown value, use `null` or leave the metric out.
- Amounts of money (`ai_cost`, `other_cost`, `total_cost`, `cost_per_player`, `price`) cause an error here. Put them into a file of the same name in `metrics/private/baselines/`, with only the content of `metrics`: `{"ai_cost": {"value": 0, "source": "measured"}}`.

## Metrics

| Key | Content | Unit |
| --- | --- | --- |
| `playable_hours` / `dist_hours` | From the start until first playable / until the installers were complete | hours |
| `work_hours` | Hours of work | hours |
| `build_failures` | Failed builds | times |
| `stuck_minutes` | Total time stuck | minutes |
| `fun` | Fun of making it | 1-5 |
| `windows_bytes` / `macos_bytes` | Size of the file one person gets | bytes |
| `build_seconds` | Time to build the files to share | seconds |
| `startup_ms` | From the start of the process until its window shows | milliseconds |
| `known_bugs` | Known bugs | count |
| `install_rate` / `blocked_rate` | Of the people who got it, those who could install it / were stopped by an OS warning | % |
| `players` | People who played | people |
| `built_os` / `verified_os` | OSes it was built for / tested on | count |
| `replay_rate` | People who want to play again | % |
| `ai_cost`, `other_cost`, `total_cost`, `cost_per_player`, `price` | AI usage, other costs, total cost, cost per player, price they would pay | the currency in `metrics/config.json` |
