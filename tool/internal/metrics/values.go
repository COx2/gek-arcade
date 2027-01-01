package metrics

import (
    "errors"
    "fmt"
    "io/fs"
    "path/filepath"
    "regexp"
    "slices"
    "strings"

    "gek-arcade/tool/internal/lang"
)

// Metric is a number used for the comparison and the trend.
type Metric struct {
    Key            string
    Label          lang.Text
    Area           Area
    Unit           string // unit to show: h, s, ms, min, MB, %
    HigherIsBetter bool
    Money          bool
}

// Area is a group of metrics.
type Area string

const (
    Speed      Area = "speed"
    Experience Area = "experience"
    Quality    Area = "quality"
    Sharing    Area = "sharing"
    Cost       Area = "cost"
    Business   Area = "business"
)

var Areas = []Area{Speed, Experience, Quality, Sharing, Cost, Business}

var Metrics = []Metric{
    {Key: "playable_hours", Label: lang.Text{"Start to first playable", "着手→初プレイ可能", "开始→首次可玩"}, Area: Speed, Unit: "h"},
    {Key: "dist_hours", Label: lang.Text{"Start to installers", "着手→dist 完成", "开始→安装包完成"}, Area: Speed, Unit: "h"},
    {Key: "work_hours", Label: lang.Text{"Hours of work", "実作業時間", "实际工作时间"}, Area: Speed, Unit: "h"},
    {Key: "build_failures", Label: lang.Text{"Failed builds", "ビルド失敗回数", "构建失败次数"}, Area: Experience},
    {Key: "stuck_minutes", Label: lang.Text{"Time stuck", "詰まった時間", "卡住的时间"}, Area: Experience, Unit: "min"},
    {Key: "fun", Label: lang.Text{"Fun (1-5)", "楽しさ（1〜5）", "乐趣（1〜5）"}, Area: Experience, HigherIsBetter: true},
    {Key: "windows_bytes", Label: lang.Text{"Windows installer", "Windows 用の配布物", "Windows 安装包"}, Area: Quality, Unit: "MB"},
    {Key: "macos_bytes", Label: lang.Text{"macOS installer", "macOS 用の配布物", "macOS 安装包"}, Area: Quality, Unit: "MB"},
    {Key: "build_seconds", Label: lang.Text{"Build time", "ビルド時間", "构建时间"}, Area: Quality, Unit: "s"},
    {Key: "startup_ms", Label: lang.Text{"Startup time", "起動時間", "启动时间"}, Area: Quality, Unit: "ms"},
    {Key: "known_bugs", Label: lang.Text{"Known bugs", "既知の不具合数", "已知缺陷数"}, Area: Quality},
    {Key: "install_rate", Label: lang.Text{"Installed successfully", "インストール成功率", "安装成功率"}, Area: Sharing, Unit: "%", HigherIsBetter: true},
    {Key: "blocked_rate", Label: lang.Text{"Stopped by an OS warning", "OS の警告で止まった割合", "因系统警告而中止的比例"}, Area: Sharing, Unit: "%"},
    {Key: "players", Label: lang.Text{"Players", "遊んだ人数", "玩过的人数"}, Area: Sharing, HigherIsBetter: true},
    {Key: "ai_cost", Label: lang.Text{"AI usage", "AI 利用料", "AI 使用费"}, Area: Cost, Money: true},
    {Key: "other_cost", Label: lang.Text{"Tools, signing and sharing", "ツール・署名・配布の費用", "工具、签名和分发费用"}, Area: Cost, Money: true},
    {Key: "total_cost", Label: lang.Text{"Total cost per game", "1 本あたりの総コスト", "每个游戏的总成本"}, Area: Cost, Money: true},
    {Key: "cost_per_player", Label: lang.Text{"Cost per player", "1 人に遊んでもらうまでのコスト", "每位玩家的成本"}, Area: Business, Money: true},
    {Key: "built_os", Label: lang.Text{"OSes built for", "対応 OS 数（ビルド）", "支持的系统数（构建）"}, Area: Business, HigherIsBetter: true},
    {Key: "verified_os", Label: lang.Text{"OSes tested on", "対応 OS 数（動作確認）", "支持的系统数（已验证）"}, Area: Business, HigherIsBetter: true},
    {Key: "replay_rate", Label: lang.Text{"Want to play again", "もう一度遊びたい人の割合", "想再玩一次的比例"}, Area: Business, Unit: "%", HigherIsBetter: true},
    {Key: "price", Label: lang.Text{"Price they would pay", "払ってもよい金額", "愿意支付的金额"}, Area: Business, HigherIsBetter: true, Money: true},
}

// Values calculates the metrics of a record. A metric is left out if anything it needs is unknown.
func (r *Record) Values(c *Config) map[string]float64 {
    v := map[string]float64{}
    num := func(key string) (float64, bool) { n, ok := r.Value(key).(float64); return n, ok }
    for _, key := range []string{"work_hours", "fun", "known_bugs", "players", "ai_cost", "other_cost", "price"} {
        if n, ok := num(key); ok {
            v[key] = n
        }
    }
    if r.PlayableAt != nil {
        v["playable_hours"] = r.PlayableAt.Sub(r.StartedAt).Hours()
    }
    if r.DistAt != nil {
        v["dist_hours"] = r.DistAt.Sub(r.StartedAt).Hours()
    }

    // before finish, the number of failures is not final
    if r.FinishedAt != nil {
        failures := r.CompileFailures
        for _, b := range r.Builds {
            if !b.OK {
                failures++
            }
        }
        v["build_failures"] = float64(failures)
    }
    if items, err := stuckItems(r.Value("stuck")); err == nil && r.Value("stuck") != nil {
        v["stuck_minutes"] = 0
        for _, it := range items {
            v["stuck_minutes"] += it.Minutes
        }
    }
    if b := r.dist(); b != nil {
        v["build_seconds"] = b.Seconds
        // size of the file one person gets. If there are several, such as one per language, the largest counts
        for key, ext := range map[string]string{"windows_bytes": ".msi", "macos_bytes": ".dmg"} {
            for _, o := range b.Outputs {
                if strings.HasSuffix(o.File, ext) {
                    v[key] = max(v[key], float64(o.Bytes))
                }
            }
            if v[key] > 0 {
                v["built_os"]++
            }
        }
    }
    if n := len(r.StartupMS); n > 0 {
        s := slices.Sorted(slices.Values(r.StartupMS))
        v["startup_ms"] = float64(s[(n-1)/2]+s[n/2]) / 2
    }
    if list, ok := r.Value("verified_os").([]any); ok {
        v["verified_os"] = float64(len(list))
    }
    rate := func(key, part, whole string) {
        p, okP := num(part)
        w, okW := num(whole)
        if okP && okW && w > 0 {
            v[key] = p / w * 100
        }
    }
    rate("install_rate", "installed", "recipients")
    rate("blocked_rate", "os_blocked", "recipients")
    rate("replay_rate", "replay_yes", "replay_asked")

    hours, okH := v["work_hours"]
    ai, okA := v["ai_cost"]
    other, okO := v["other_cost"]
    if c != nil && okH && okA && okO {
        v["total_cost"] = hours**c.HourlyRate + ai + other + *c.AnnualFixedCost / *c.FixedCostDivisor
        if p := v["players"]; p > 0 {
            v["cost_per_player"] = v["total_cost"] / p
        }
    }
    return v
}

// dist returns the build that counts as the complete installers.
func (r *Record) dist() *Build {
    for i := len(r.Builds) - 1; i >= 0; i-- {
        if b := &r.Builds[i]; b.OK && b.Target == "all" {
            return b
        }
    }
    return nil
}

// Measure is one value of a baseline. It always says whether it was measured or estimated.
type Measure struct {
    Value  *float64 `json:"value"`
    Source string   `json:"source"` // measured or estimated
    Note   string   `json:"note,omitempty"`
}

// Baseline is the record of a game with the same spec made with another stack. metrics/baselines/README.md describes the format.
type Baseline struct {
    Schema     int                `json:"schema"`
    Game       string             `json:"game"`        // the game to compare with (NNN-name)
    Stack      string             `json:"stack"`       // there can be any number of stacks
    SameSpec   bool               `json:"same_spec"`   // whether the spec was the same
    BuiltFirst string             `json:"built_first"` // which one was made first: gek-stack or baseline. Empty if unknown
    MadeAt     string             `json:"made_at"`
    Versions   map[string]string  `json:"versions"`
    AIModels   []string           `json:"ai_models"`
    Notes      string             `json:"notes"`
    Metrics    map[string]Measure `json:"metrics"`

    file string
}

var baselineName = regexp.MustCompile(`^\d{3}-[a-z0-9-]+--[a-z0-9.-]+$`)

// LoadBaselines reads all baselines. Money is added from the file of the same name in metrics/private/baselines/.
func (s Store) LoadBaselines() ([]*Baseline, error) {
    dir := filepath.Join(s.Dir, "baselines")
    names, err := jsonNames(dir)
    if err != nil {
        return nil, err
    }
    var all []*Baseline
    var errs []error
    for _, name := range names {
        b := &Baseline{file: name}
        file := filepath.Join(dir, name+".json")
        if err := readJSON(file, b); err != nil {
            errs = append(errs, err)
            continue
        }
        if err := b.check(); err != nil {
            errs = append(errs, fmt.Errorf("%s: %w", file, err))
            continue
        }
        money := map[string]Measure{}
        file = filepath.Join(s.Dir, "private", "baselines", name+".json")
        if err := readJSON(file, &money); err != nil && !errors.Is(err, fs.ErrNotExist) {
            errs = append(errs, err)
            continue
        }
        if err := checkMeasures(money, true); err != nil {
            errs = append(errs, fmt.Errorf("%s: %w", file, err))
            continue
        }
        if b.Metrics == nil {
            b.Metrics = map[string]Measure{}
        }
        for key, m := range money {
            b.Metrics[key] = m
        }
        all = append(all, b)
    }
    return all, errors.Join(errs...)
}

func (b *Baseline) check() error {
    var errs []error
    if b.Schema != schema {
        errs = append(errs, fmt.Errorf("schema %d is not supported", b.Schema))
    }
    if b.Game == "" || b.Stack == "" || !baselineName.MatchString(b.file) || !strings.HasPrefix(b.file, b.Game+"--") {
        errs = append(errs, errors.New("the file must be named <game>--<stack>.json, and have game and stack inside"))
    }
    if b.BuiltFirst != "" && b.BuiltFirst != "gek-stack" && b.BuiltFirst != "baseline" {
        errs = append(errs, errors.New("built_first must be gek-stack or baseline"))
    }
    return errors.Join(append(errs, checkMeasures(b.Metrics, false))...)
}

func checkMeasures(measures map[string]Measure, money bool) error {
    var errs []error
    for key, m := range measures {
        i := slices.IndexFunc(Metrics, func(x Metric) bool { return x.Key == key })
        switch {
        case i < 0:
            errs = append(errs, fmt.Errorf("unknown metric %s", key))
        case Metrics[i].Money != money:
            errs = append(errs, fmt.Errorf("%s is in the wrong place (money belongs only in metrics/private/)", key))
        case m.Source != "measured" && m.Source != "estimated":
            errs = append(errs, fmt.Errorf("%s: source must be measured or estimated", key))
        case m.Value != nil && *m.Value < 0:
            errs = append(errs, fmt.Errorf("%s: the value is negative", key))
        }
    }
    return errors.Join(errs...)
}
