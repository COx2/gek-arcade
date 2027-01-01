# SCORES

<!-- Made by arcade score. Please don't edit this file by hand. -->

English | [日本語](SCORES.ja.md) | [简体中文](SCORES.zh-CN.md)

Measurements of how well gek-stack works. "—" means unknown (not recorded). Unknown values are never filled with 0 or a guess. Text entered by the author appears as it was written.

Amounts of money are private.

Not counted:

- 000-template-check: only for checking arcade itself

## Games by week

| Week | Game | Status | Size | gek-stack | Go | Kompou | AI models |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-W53 | 001-rv-8 | Completed | — | fc2ee6f | 1.27.5 | 1.4.3 | claude-opus-5-6 |
| 2026-W53 | 002-reversi-overdrive | Completed | — | fc2ee6f | 1.27.5 | 1.4.3 | claude-opus-5-6 |

### Speed

| Game | Start to first playable | Start to installers | Hours of work |
| --- | --- | --- | --- |
| 001-rv-8 | 5.9 h | 5.9 h | 0.7 h |
| 002-reversi-overdrive | 0.2 h | 5.8 h | 0.4 h |

### Developer experience

| Game | Failed builds | Time stuck | Fun (1-5) |
| --- | --- | --- | --- |
| 001-rv-8 | 0 | 26 min | — |
| 002-reversi-overdrive | 0 | 1 min | — |

### Quality

| Game | Windows installer | macOS installer | Build time | Startup time | Known bugs |
| --- | --- | --- | --- | --- | --- |
| 001-rv-8 | 4.5 MB | 7.4 MB | 17.7 s | 1455 ms | 0 |
| 002-reversi-overdrive | 6.9 MB | 12.0 MB | 26.7 s | 618 ms | 0 |

### Sharing

| Game | Installed successfully | Stopped by an OS warning | Players | Given to | Installed | Stopped by a warning |
| --- | --- | --- | --- | --- | --- | --- |
| 001-rv-8 | — | — | — | — | — | — |
| 002-reversi-overdrive | — | — | — | — | — | — |

### Cost

| Game | AI usage | Tools, signing and sharing | Total cost per game |
| --- | --- | --- | --- |
| 001-rv-8 | Private | Private | Private |
| 002-reversi-overdrive | Private | Private | Private |

### Business

| Game | Cost per player | OSes built for | OSes tested on | Want to play again | Price they would pay |
| --- | --- | --- | --- | --- | --- |
| 001-rv-8 | Private | 2 | 1 | — | Private |
| 002-reversi-overdrive | Private | 2 | 1 | — | Private |

## Trend

| Area | Metric | First: 001-rv-8 | Previous: 001-rv-8 | Latest: 002-reversi-overdrive | Change from previous |
| --- | --- | --- | --- | --- | --- |
| Speed | Start to first playable | 5.9 h | 5.9 h | 0.2 h | -5.7 h |
| Speed | Start to installers | 5.9 h | 5.9 h | 5.8 h | -0.2 h |
| Speed | Hours of work | 0.7 h | 0.7 h | 0.4 h | -0.3 h |
| Developer experience | Failed builds | 0 | 0 | 0 | 0 |
| Developer experience | Time stuck | 26 min | 26 min | 1 min | -25 min |
| Developer experience | Fun (1-5) | — | — | — | — |
| Quality | Windows installer | 4.5 MB | 4.5 MB | 6.9 MB | +2.4 MB |
| Quality | macOS installer | 7.4 MB | 7.4 MB | 12.0 MB | +4.6 MB |
| Quality | Build time | 17.7 s | 17.7 s | 26.7 s | +9 s |
| Quality | Startup time | 1455 ms | 1455 ms | 618 ms | -837 ms |
| Quality | Known bugs | 0 | 0 | 0 | 0 |
| Sharing | Installed successfully | — | — | — | — |
| Sharing | Stopped by an OS warning | — | — | — | — |
| Sharing | Players | — | — | — | — |
| Cost | AI usage | Private | Private | Private | Private |
| Cost | Tools, signing and sharing | Private | Private | Private | Private |
| Cost | Total cost per game | Private | Private | Private | Private |
| Business | Cost per player | Private | Private | Private | Private |
| Business | OSes built for | 2 | 2 | 2 | 0 |
| Business | OSes tested on | 1 | 1 | 1 | 0 |
| Business | Want to play again | — | — | — | — |
| Business | Price they would pay | Private | Private | Private | Private |

## Comparison with other stacks

A metric is judged only if there is a measured value from a game with the same spec made with another stack.

There are 0 baselines to compare with.

| Area | Advantage of gek-stack |
| --- | --- |
| Speed | Cannot be judged |
| Developer experience | Cannot be judged |
| Quality | Cannot be judged |
| Sharing | Cannot be judged |
| Cost | Cannot be judged |
| Business | Cannot be judged |

## Notes on each game

### 001-rv-8

- What was cut: none
- License limits on selling it: —
- Strengths that other stacks lack: —
- Where work got stuck: only 27 fps, because every vector path was a separate GPU job (2 min)
- Where work got stuck: dragging the three-way knobs felt wrong (3 min)
- Where work got stuck: broken sound in the WebView (21 min)
- Not entered yet: size, fun, license_limits, strengths, recipients, installed, players, os_blocked, replay_asked, replay_yes

### 002-reversi-overdrive

- What was cut: none
- License limits on selling it: —
- Strengths that other stacks lack: —
- Where work got stuck: the 3D projection was off by a factor of two (1 min)
- Not entered yet: size, fun, license_limits, strengths, recipients, installed, players, os_blocked, replay_asked, replay_yes

## How it is measured

- Start to first playable: until the first `arcade run` that lasted 10 seconds or more and ended normally after the code of the game differed from the template.
- Start to installers: until the last successful `arcade build` for every OS before `finish`. Both are elapsed times and include breaks.
- Failed builds: failures of `arcade build` plus compile errors in `arcade run`.
- Installers: the size of the file one person gets (.msi or .dmg). 1 MB is 1,000,000 bytes.
- Startup time: from the start of the process until its window shows. It is the median of the latest 5 runs, and is not supported on macOS yet.
- Total cost: hours of work × hourly rate + AI usage + tools, signing and sharing + yearly fixed cost ÷ number of games.
- Verdict: a difference within 5% counts as the same. Each comparison is a single pair, so a difference may be chance.
- Conflict of interest: the author of gek-stack and this repository develops Kompou as a business.
