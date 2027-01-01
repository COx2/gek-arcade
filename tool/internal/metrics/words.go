package metrics

import "gek-arcade/tool/internal/lang"

// ForChecking is the reason to leave out the game that only checks arcade itself.
const ForChecking = "check"

// Status is the state of a game.
type Status string

const (
    InProgress Status = "in progress"
    Completed  Status = "completed"
    Unfinished Status = "unfinished"
    Closed     Status = "closed" // finished without a known outcome
)

// StatusName returns the status as shown in the documents.
func StatusName(s Status, l lang.Lang) string {
    return map[Status]lang.Text{
        InProgress: {"In progress", "制作中", "制作中"},
        Completed:  {"Completed", "完成", "已完成"},
        Unfinished: {"Unfinished", "未完成", "未完成"},
        Closed:     {"Closed (outcome not recorded)", "終了（できあがり未記録）", "已结束（未记录结果）"},
    }[s].In(l)
}

type verdict int

const (
    undecided verdict = iota
    gekWins
    gekLoses
    same
    hidden
)

// The words of the report.
var (
    verdictNames = map[verdict]lang.Text{
        undecided: {"Cannot be judged", "判定不可", "无法判定"},
        gekWins:   {"gek-stack is better", "gek-stack が優位", "gek-stack 占优"},
        gekLoses:  {"The other is better", "比較対象が優位", "对比对象占优"},
        same:      {"Same", "同等", "相当"},
        hidden:    {"Private", "非公開", "不公开"},
    }
    areaNames = map[Area]lang.Text{
        Speed:      {"Speed", "速度", "速度"},
        Experience: {"Developer experience", "開発体験", "开发体验"},
        Quality:    {"Quality", "品質", "质量"},
        Sharing:    {"Sharing", "配布", "分发"},
        Cost:       {"Cost", "コスト", "成本"},
        Business:   {"Business", "ビジネス", "商业"},
    }

    wordNone     = lang.Text{"none", "なし", "无"}
    wordUnknown  = lang.Text{"unknown", "不明", "不明"}
    wordArea     = lang.Text{"Area", "分野", "领域"}
    wordMetric   = lang.Text{"Metric", "指標", "指标"}
    wordGame     = lang.Text{"Game", "ゲーム", "游戏"}
    wordMinutes  = lang.Text{" min", " 分", " 分钟"}
    wordEstimate = lang.Text{" (estimate)", "（推定）", "（估计）"}
    wordVersus   = lang.Text{"vs. ", "対 ", "对比 "}
    wordVerdict  = lang.Text{"Verdict", "判定", "判定"}
    wordStuck    = lang.Text{"Where work got stuck", "詰まった箇所", "卡住的地方"}
    wordMissing  = lang.Text{"Not entered yet", "未入力", "尚未填写"}

    headGames = [8]lang.Text{{"Week", "週", "周"}, wordGame, {"Status", "状態", "状态"}, {"Size", "規模", "规模"},
        {"gek-stack", "gek-stack", "gek-stack"}, {"Go", "Go", "Go"}, {"Kompou", "Kompou", "Kompou"}, {"AI models", "AI モデル", "AI 模型"}}
    headSharing = [3]lang.Text{{"Given to", "渡した人数", "分发人数"}, {"Installed", "インストール成功", "安装成功"},
        {"Stopped by a warning", "OS の警告で停止", "因系统警告中止"}}
    headTrend = [4]lang.Text{{"First: ", "最初 ", "最初 "}, {"Previous: ", "前回 ", "上次 "}, {"Latest: ", "最新 ", "最新 "},
        {"Change from previous", "前回との差", "与上次之差"}}
    noteNames = []struct {
        key  string
        name lang.Text
    }{
        {"cut_scope", lang.Text{"What was cut", "削った内容", "削减的内容"}},
        {"license_limits", lang.Text{"License limits on selling it", "商用配布時のライセンス上の制約", "商业分发时的许可证限制"}},
        {"strengths", lang.Text{"Strengths that other stacks lack", "ほかのスタックにない強み", "其他技术栈没有的优势"}},
    }

    textIntro = lang.Text{
        "Measurements of how well gek-stack works. \"—\" means unknown (not recorded). Unknown values are never filled with 0 or a guess. Text entered by the author appears as it was written.",
        "gek-stack の効果測定です。「—」は不明（未記録）を表し、0 や推測では埋めていません。作者が入力した文は、書かれたまま載せています。",
        "这是对 gek-stack 效果的测量。“—”表示不明（未记录），绝不会用 0 或猜测来填补。作者输入的文字按原文显示。",
    }
    textPrivate = lang.Text{"Amounts of money are private.", "金額は非公開です。", "金额不公开。"}
    textNoMoney = lang.Text{
        "`metrics/config.json` isn't set, so total costs are not calculated.",
        "`metrics/config.json` が未設定なので、総コストなどは計算していません。",
        "`metrics/config.json` 尚未设置，因此没有计算总成本等金额。",
    }
    textExcluded = lang.Text{"Not counted:", "集計から除外:", "不计入统计："}
    textCheck    = lang.Text{"only for checking arcade itself", "動作確認用", "仅用于验证 arcade 本身"}
    textNoGames  = lang.Text{"There are no games to count yet.", "集計するゲームは、まだありません。", "还没有可统计的游戏。"}
    textNoTrend  = lang.Text{
        "The trend appears once 2 or more games are finished.",
        "finish したゲームが 2 本以上になると表示します。",
        "有 2 个以上的游戏完成 finish 后才会显示。",
    }
    textCompare = lang.Text{
        "A metric is judged only if there is a measured value from a game with the same spec made with another stack.",
        "優位性は、同じ仕様のゲームを別のスタックで作った実測値がある指標だけで判定します。",
        "只有当存在用其他技术栈制作的同规格游戏的实测值时，才对该指标进行判定。",
    }
    textNoBaselines = lang.Text{"There are 0 baselines to compare with.", "比較対象は 0 件です。", "对比对象为 0 个。"}
    textAdvantage   = lang.Text{"Advantage of gek-stack", "gek-stack の優位性", "gek-stack 的优势"}
    textCounts      = lang.Text{"Numbers of metrics, as seen from gek-stack.", "gek-stack から見た、指標の数です。", "从 gek-stack 的角度统计的指标数量。"}
    textCount       = lang.Text{"%d better, %d worse, %d same, %d cannot be judged", "優位 %d、劣位 %d、同等 %d、判定不可 %d", "占优 %d、落后 %d、相当 %d、无法判定 %d"}
    textPair        = lang.Text{"%s and %s", "%s と %s", "%s 与 %s"}
    textFirst       = lang.Text{
        "Made first: %s (the later one has the advantage of a familiar spec)",
        "先に作ったほう: %s（後から作るほうが、仕様に慣れている分だけ有利です）",
        "先制作的一方：%s（后制作的一方因熟悉规格而占有优势）",
    }
    textModels   = lang.Text{"AI models used for the other: %s", "比較対象で使った AI モデル: %s", "对比对象使用的 AI 模型：%s"}
    textNote     = lang.Text{"Note: %s", "メモ: %s", "备注：%s"}
    textReason   = lang.Text{"Cannot be judged: %s", "判定不可: %s", "无法判定：%s"}
    reasonNoGame = lang.Text{"%s is not among the counted games", "集計対象のゲームに %s がありません", "统计对象中没有 %s"}
    reasonUndone = lang.Text{"%s is not completed", "%s が完成していません", "%s 尚未完成"}
    reasonSpec   = lang.Text{"the spec is not the same", "同じ仕様ではありません", "规格不同"}

    titleWeekly  = lang.Text{"Games by week", "週次の一覧", "每周一览"}
    titleTrend   = lang.Text{"Trend", "推移", "趋势"}
    titleCompare = lang.Text{"Comparison with other stacks", "比較対象との差", "与对比对象的差异"}
    titleNotes   = lang.Text{"Notes on each game", "ゲームごとのメモ", "各游戏的备注"}

    textDefinitions = lang.Text{`## How it is measured

- Start to first playable: until the first ` + "`arcade run`" + ` that lasted 10 seconds or more and ended normally after the code of the game differed from the template.
- Start to installers: until the last successful ` + "`arcade build`" + ` for every OS before ` + "`finish`" + `. Both are elapsed times and include breaks.
- Failed builds: failures of ` + "`arcade build`" + ` plus compile errors in ` + "`arcade run`" + `.
- Installers: the size of the file one person gets (.msi or .dmg). 1 MB is 1,000,000 bytes.
- Startup time: from the start of the process until its window shows. It is the median of the latest 5 runs, and is not supported on macOS yet.
- Total cost: hours of work × hourly rate + AI usage + tools, signing and sharing + yearly fixed cost ÷ number of games.
- Verdict: a difference within 5% counts as the same. Each comparison is a single pair, so a difference may be chance.
- Conflict of interest: the author of gek-stack and this repository develops Kompou as a business.
`, `## 測り方

- 着手→初プレイ可能: ゲームのコードが template から変わったあと、10 秒以上動いて正常終了した最初の ` + "`arcade run`" + ` まで。
- 着手→dist 完成: ` + "`finish`" + ` の前で最後に成功した、全 OS 向けの ` + "`arcade build`" + ` まで。どちらも、休憩を含む経過時間。
- ビルド失敗回数: ` + "`arcade build`" + ` の失敗と、` + "`arcade run`" + ` でのコンパイルの失敗の合計。
- 配布物: 1 人に渡すファイル（.msi と .dmg）の大きさ。1 MB は 1,000,000 バイト。
- 起動時間: プロセスの開始からウィンドウが見えるまで。直近 5 回の中央値で、macOS では未対応。
- 総コスト: 実作業時間×時間単価＋AI 利用料＋ツール・署名・配布の費用＋年間固定費÷本数。
- 判定: 差が 5% 以内なら「同等」。標本は 1 組ずつなので、偶然の差かもしれない。
- 利害関係: Kompou は、gek-stack とこのリポジトリの作者が事業として手がけている。
`, `## 测量方法

- 开始→首次可玩：到游戏代码与 template 不同之后，首次运行 10 秒以上并正常结束的 ` + "`arcade run`" + ` 为止。
- 开始→安装包完成：到 ` + "`finish`" + ` 之前最后一次成功的、面向所有系统的 ` + "`arcade build`" + ` 为止。两者都是包含休息在内的经过时间。
- 构建失败次数：` + "`arcade build`" + ` 的失败次数与 ` + "`arcade run`" + ` 中编译失败次数之和。
- 安装包：交给一个人的文件（.msi 或 .dmg）的大小。1 MB 为 1,000,000 字节。
- 启动时间：从进程启动到窗口出现为止。取最近 5 次的中位数，macOS 尚不支持。
- 总成本：实际工作时间 × 时薪 + AI 使用费 + 工具、签名和分发费用 + 年度固定成本 ÷ 游戏数量。
- 判定：差异在 5% 以内视为“相当”。每次对比只有一组样本，差异可能出于偶然。
- 利益关系：Kompou 是 gek-stack 及本仓库作者经营的业务。
`}
)
