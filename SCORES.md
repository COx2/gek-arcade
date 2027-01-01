# SCORES

<!-- Made by arcade score. Please don't edit this file by hand. -->

English | [日本語](SCORES.ja.md) | [简体中文](SCORES.zh-CN.md)

Measurements of how well gek-stack works. "—" means unknown (not recorded). Unknown values are never filled with 0 or a guess. Text entered by the author appears as it was written.

Amounts of money are private.

Not counted:

- 000-template-check: only for checking arcade itself

## Games by week

There are no games to count yet.

## Trend

The trend appears once 2 or more games are finished.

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

## How it is measured

- Start to first playable: until the first `arcade run` that lasted 10 seconds or more and ended normally after the code of the game differed from the template.
- Start to installers: until the last successful `arcade build` for every OS before `finish`. Both are elapsed times and include breaks.
- Failed builds: failures of `arcade build` plus compile errors in `arcade run`.
- Installers: the size of the file one person gets (.msi or .dmg). 1 MB is 1,000,000 bytes.
- Startup time: from the start of the process until its window shows. It is the median of the latest 5 runs, and is not supported on macOS yet.
- Total cost: hours of work × hourly rate + AI usage + tools, signing and sharing + yearly fixed cost ÷ number of games.
- Verdict: a difference within 5% counts as the same. Each comparison is a single pair, so a difference may be chance.
- Conflict of interest: the author of gek-stack and this repository develops Kompou as a business.
