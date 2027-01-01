package metrics

import (
    "errors"
    "io/fs"
    "os"
    "path/filepath"
    "strings"
    "testing"
    "time"

    "gek-arcade/tool/internal/lang"
)

var start = time.Date(2027, 1, 3, 10, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

func set(t *testing.T, r *Record, pairs ...string) {
    t.Helper()
    for i := 0; i < len(pairs); i += 2 {
        f, ok := FieldOf(pairs[i])
        if !ok {
            t.Fatalf("there is no %s", pairs[i])
        }
        v, err := f.Parse(pairs[i+1])
        if err != nil {
            t.Fatal(err)
        }
        r.Set(f, v)
    }
}

func game(t *testing.T, id string, pairs ...string) *Record {
    t.Helper()
    r := NewRecord(id, Versions{"abcdefabcdef", "1.27.5", "1.4.3"}, "h", "", start)
    set(t, r, pairs...)
    return r
}

func finished(t *testing.T, id string, pairs ...string) *Record {
    t.Helper()
    r := game(t, id, append([]string{"outcome", "completed"}, pairs...)...)
    r.FinishedAt = ptr(start.Add(8 * time.Hour))
    return r
}

func TestPlayableNeedsChangedCodeAndTenSeconds(t *testing.T) {
    r := game(t, "001-a")
    r.Ran(start.Add(1*time.Minute), 60, nil, true, false) // still the template
    r.Ran(start.Add(2*time.Minute), 9, nil, true, true)   // too short
    r.Ran(start.Add(3*time.Minute), 60, nil, false, true) // crashed
    if r.PlayableAt != nil {
        t.Fatalf("PlayableAt = %v", r.PlayableAt)
    }
    r.Ran(start.Add(4*time.Minute), 10, nil, true, true)
    r.Ran(start.Add(5*time.Minute), 10, nil, true, true)
    if r.PlayableAt == nil || !r.PlayableAt.Equal(start.Add(4*time.Minute)) {
        t.Errorf("PlayableAt = %v", r.PlayableAt)
    }
}

func TestDistIsLastFullBuildBeforeFinish(t *testing.T) {
    r := game(t, "001-a")
    r.Built(Build{At: start.Add(1 * time.Hour), Target: "all", OK: true}, Versions{})
    r.Built(Build{At: start.Add(2 * time.Hour), Target: "all", OK: true}, Versions{})
    r.Built(Build{At: start.Add(3 * time.Hour), Target: "windows", OK: true}, Versions{})
    r.Built(Build{At: start.Add(4 * time.Hour), Target: "all", OK: false}, Versions{})
    r.FinishedAt = ptr(start.Add(5 * time.Hour))
    r.Built(Build{At: start.Add(6 * time.Hour), Target: "all", OK: true}, Versions{})
    if !r.DistAt.Equal(start.Add(2*time.Hour)) || len(r.Builds) != 4 {
        t.Errorf("DistAt = %v, builds = %d", r.DistAt, len(r.Builds))
    }
    if v := r.Values(nil); v["build_failures"] != 1 {
        t.Errorf("build_failures = %v", v["build_failures"])
    }
}

func TestStartupIsMedianOfLatestFive(t *testing.T) {
    r := game(t, "001-a")
    for _, ms := range []int{1, 900, 100, 300, 200, 500} {
        r.Ran(start, 1, ptr(ms), true, false)
    }
    if v := r.Values(nil)["startup_ms"]; v != 300 {
        t.Errorf("startup_ms = %v", v)
    }
}

func TestParse(t *testing.T) {
    for _, bad := range [][2]string{{"fun", "6"}, {"fun", "0"}, {"fun", "3.5"}, {"work_hours", "-1"}, {"work_hours", "three"},
        {"size", "XL"}, {"verified_os", "linux"}, {"stuck", "no sound"}, {"known_bugs", "NaN"}} {
        f, _ := FieldOf(bad[0])
        if v, err := f.Parse(bad[1]); err == nil {
            t.Errorf("accepted %s=%s: %v", bad[0], bad[1], v)
        }
    }
    f, _ := FieldOf("known_bugs")
    if v, err := f.Parse("null"); v != nil || err != nil {
        t.Errorf("null = %v, %v", v, err)
    }
}

func TestUnknownStaysUnknown(t *testing.T) {
    v := game(t, "001-a").Values(&Config{"JPY", ptr(1.0), ptr(1.0), ptr(1.0)})
    if len(v) != 0 {
        t.Errorf("there are values although nothing was recorded: %v", v)
    }
}

func TestCost(t *testing.T) {
    r := finished(t, "001-a", "work_hours", "2", "ai_cost", "300", "other_cost", "0", "players", "4")
    c := &Config{"JPY", ptr(1000.0), ptr(5200.0), ptr(52.0)}
    if v := r.Values(c); v["total_cost"] != 2400 || v["cost_per_player"] != 600 {
        t.Errorf("total = %v, per player = %v", v["total_cost"], v["cost_per_player"])
    }
    if _, ok := r.Values(nil)["total_cost"]; ok {
        t.Error("calculated a cost without the config")
    }
    set(t, r, "ai_cost", "null")
    if _, ok := r.Values(c)["total_cost"]; ok {
        t.Error("calculated a cost without knowing the AI usage")
    }
    set(t, r, "ai_cost", "0", "players", "0")
    if _, ok := r.Values(c)["cost_per_player"]; ok {
        t.Error("calculated a cost per player with 0 players")
    }
}

func TestStoreKeepsMoneyOutOfPublicFile(t *testing.T) {
    s := Store{t.TempDir()}
    r := finished(t, "001-a", "ai_cost", "12345")
    if err := s.Save(r); err != nil {
        t.Fatal(err)
    }
    b, _ := os.ReadFile(s.game("001-a"))
    if strings.Contains(string(b), "12345") || strings.Contains(string(b), "ai_cost") {
        t.Errorf("there is money in the public record: %s", b)
    }
    got, err := s.Load("001-a")
    if err != nil {
        t.Fatal(err)
    }
    if got.Value("ai_cost") != 12345.0 {
        t.Errorf("ai_cost = %v", got.Value("ai_cost"))
    }
    if _, err := s.Load("002-b"); !errors.Is(err, fs.ErrNotExist) {
        t.Errorf("err = %v", err)
    }
}

func TestConfigWithNullIsUnset(t *testing.T) {
    s := Store{t.TempDir()}
    if c, err := s.LoadConfig(); c != nil || err != nil {
        t.Errorf("missing: %v, %v", c, err)
    }
    _ = os.WriteFile(filepath.Join(s.Dir, "config.json"), []byte(`{"currency":"JPY","hourly_rate":1,"annual_fixed_cost":null,"fixed_cost_divisor":52}`), 0o644)
    if c, err := s.LoadConfig(); c != nil || err != nil {
        t.Errorf("with a null: %v, %v", c, err)
    }
}

func TestScoreWithoutBaselines(t *testing.T) {
    for _, records := range [][]*Record{nil, {finished(t, "001-a")}} {
        text := Report{Records: records}.Render(lang.Ja)
        if strings.Count(text, "判定不可") != len(Areas) {
            t.Errorf("%d areas cannot be judged:\n%s", strings.Count(text, "判定不可"), text)
        }
    }
}

func TestExcludedGameIsNotCounted(t *testing.T) {
    r := finished(t, "000-probe", "work_hours", "7777")
    r.Excluded = ForChecking
    text := Report{Records: []*Record{r}}.Render(lang.Ja)
    if strings.Contains(text, "7777") || !strings.Contains(text, "000-probe: 動作確認用") {
        t.Error(text)
    }
}

func TestPublicReportHidesMoney(t *testing.T) {
    r := finished(t, "001-a", "ai_cost", "12345", "other_cost", "0", "work_hours", "1")
    base := &Baseline{Game: "001-a", Stack: "other", SameSpec: true, Metrics: map[string]Measure{"ai_cost": {ptr(54321.0), "measured", ""}}}
    p := Report{Records: []*Record{r, finished(t, "002-b", "ai_cost", "11111")}, Baselines: []*Baseline{base}}
    for _, leak := range []string{"12345", "54321", "11111", "-1234"} {
        if strings.Contains(p.Render(lang.Ja), leak) {
            t.Errorf("%s is in the public report", leak)
        }
    }
    p.Money = true
    if text := p.Render(lang.Ja); !strings.Contains(text, "| コスト | AI 利用料 | 12345 | 54321 | gek-stack が優位 |") {
        t.Error(text)
    }
}

func TestJudge(t *testing.T) {
    hours := Metrics[2]
    fun := Metrics[5]
    for _, c := range []struct {
        m      Metric
        ours   map[string]float64
        theirs Measure
        want   verdict
    }{
        {hours, map[string]float64{"work_hours": 2}, Measure{ptr(4.0), "measured", ""}, gekWins},
        {hours, map[string]float64{"work_hours": 4}, Measure{ptr(2.0), "measured", ""}, gekLoses},
        {hours, map[string]float64{"work_hours": 2}, Measure{ptr(4.0), "estimated", ""}, undecided},
        {hours, map[string]float64{}, Measure{ptr(4.0), "measured", ""}, undecided},
        {hours, map[string]float64{"work_hours": 2}, Measure{}, undecided},
        {hours, map[string]float64{"work_hours": 100}, Measure{ptr(96.0), "measured", ""}, same},
        {fun, map[string]float64{"fun": 5}, Measure{ptr(3.0), "measured", ""}, gekWins},
        {fun, map[string]float64{"fun": 0}, Measure{ptr(0.0), "measured", ""}, same},
    } {
        if got := judge(c.m, c.ours, c.theirs); got != c.want {
            t.Errorf("%s %v and %v: %d, want %d", c.m.Key, c.ours, c.theirs, got, c.want)
        }
    }
}

func TestBaselines(t *testing.T) {
    s := Store{t.TempDir()}
    file := filepath.Join(s.Dir, "baselines", "001-a--godot.json")
    save := func(text string) error {
        t.Helper()
        if err := WriteFile(file, []byte(text)); err != nil {
            t.Fatal(err)
        }
        _, err := s.LoadBaselines()
        return err
    }
    head := `{"schema":1,"game":"001-a","stack":"Godot","same_spec":true,"built_first":"gek-stack","metrics":`
    if err := save(head + `{"fun":{"value":3,"source":"measured"},"build_seconds":{"value":null,"source":"estimated"}}}`); err != nil {
        t.Error(err)
    }
    for _, bad := range []string{
        `{"fun":{"value":3}}}`,                           // doesn't say measured or estimated
        `{"fum":{"value":3,"source":"measured"}}}`,       // typo
        `{"ai_cost":{"value":300,"source":"measured"}}}`, // money in a public file
    } {
        if save(head+bad) == nil {
            t.Errorf("accepted %s", bad)
        }
    }
}

func TestTrendNeedsTwoGames(t *testing.T) {
    text := Report{Records: []*Record{finished(t, "001-a", "work_hours", "5"), finished(t, "002-b", "work_hours", "3.5")}}.Render(lang.Ja)
    if !strings.Contains(text, "| 速度 | 実作業時間 | 5.0 h | 5.0 h | 3.5 h | -1.5 h |") {
        t.Error(text)
    }
}

func TestReportInEveryLanguage(t *testing.T) {
    r := finished(t, "001-a", "work_hours", "2", "stuck", "20:sound", "cut_scope", "none")
    done := finished(t, "002-b", "work_hours", "3")
    check := game(t, "000-c")
    check.Excluded = ForChecking
    working := game(t, "003-d")
    base := func(id string, spec bool) *Baseline {
        return &Baseline{Game: id, Stack: "other", SameSpec: spec, AIModels: []string{"m"}, Notes: "n",
            Metrics: map[string]Measure{"work_hours": {ptr(4.0), "measured", ""}, "build_seconds": {ptr(9.0), "estimated", ""}}}
    }
    all := []*Record{check, r, done, working}
    for _, p := range []Report{
        {Records: all, Baselines: []*Baseline{base("001-a", true), base("002-b", false), base("003-d", true), base("009-z", true)}},
        {Records: all, Money: true}, {},
    } {
        lines := 0
        for _, l := range lang.All {
            text := p.Render(l)
            if strings.Contains(text, "%!") || strings.Contains(text, "|  |") || strings.Contains(text, "- :") {
                t.Errorf("%s: some words are missing:\n%s", l.Tag(), text)
            }
            if n := strings.Count(text, "\n"); lines != 0 && n != lines {
                t.Errorf("%s: %d lines, but %d in another language", l.Tag(), n, lines)
            } else {
                lines = n
            }
            if l == lang.En {
                text = strings.Replace(text, l.Links("SCORES"), "", 1)
                if i := strings.IndexFunc(text, func(r rune) bool { return r > 0x2fff }); i >= 0 {
                    t.Errorf("there is another language in the English report: %.60s", text[i:])
                }
            }
        }
    }
}
