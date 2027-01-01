package metrics

import (
    "fmt"
    "math"
    "slices"
    "strconv"
    "strings"

    "gek-arcade/tool/internal/lang"
)

const (
    unknown    = "—"
    sameWithin = 0.05 // differences up to this ratio count as the same, whichever side they favor
)

// Report is what a report is made from.
type Report struct {
    Records   []*Record
    Baselines []*Baseline
    Config    *Config // if nil, calculated amounts of money stay unknown
    Money     bool    // show amounts of money (only for the report that isn't in git)
}

// writer makes the Markdown of one report in one language.
type writer struct {
    Report
    strings.Builder
    l lang.Lang
}

// Render makes the report in Markdown. The same records always give the same text.
func (p Report) Render(l lang.Lang) string {
    w := &writer{Report: p, l: l}
    var games, excluded []*Record
    for _, r := range p.Records {
        if r.Excluded != "" {
            excluded = append(excluded, r)
        } else {
            games = append(games, r)
        }
    }

    w.WriteString("# SCORES\n\n")
    w.WriteString("<!-- Made by arcade score. Please don't edit this file by hand. -->\n\n")
    w.line(l.Links("SCORES"))
    w.line(textIntro.In(l))
    if !p.Money {
        w.line(textPrivate.In(l))
    } else if p.Config == nil {
        w.line(textNoMoney.In(l))
    }
    if len(excluded) > 0 {
        w.line(textExcluded.In(l))
        for _, r := range excluded {
            reason := cell(r.Excluded)
            if r.Excluded == ForChecking {
                reason = textCheck.In(l)
            }
            fmt.Fprintf(w, "- %s: %s\n", r.ID, reason)
        }
        w.WriteString("\n")
    }
    w.weekly(games)
    w.trend(games)
    w.compare(games)
    w.notes(games)
    w.WriteString(textDefinitions.In(l))
    return strings.TrimRight(w.String(), "\n") + "\n"
}

// Status returns the state of the game.
func (r *Record) Status() Status {
    switch {
    case r.FinishedAt == nil:
        return InProgress
    case r.Value("outcome") == "completed":
        return Completed
    case r.Value("outcome") == "unfinished":
        return Unfinished
    }
    return Closed
}

func (w *writer) weekly(games []*Record) {
    w.title(titleWeekly)
    if len(games) == 0 {
        w.line(textNoGames.In(w.l))
        return
    }
    var rows [][]string
    for _, r := range games {
        year, week := r.StartedAt.ISOWeek()
        rows = append(rows, []string{fmt.Sprintf("%d-W%02d", year, week), r.ID, StatusName(r.Status(), w.l), w.text(r.Value("size")),
            fmt.Sprintf("%.7s", r.Versions.GekStack), r.Versions.Go, r.Versions.Kompou, w.text(r.Value("ai_models"))})
    }
    w.table(w.all(headGames[:]...), rows)
    for _, area := range Areas {
        head := []string{wordGame.In(w.l)}
        for _, m := range Metrics {
            if m.Area == area {
                head = append(head, m.Label.In(w.l))
            }
        }
        if area == Sharing {
            head = append(head, w.all(headSharing[:]...)...)
        }
        rows = nil
        for _, r := range games {
            v := r.Values(w.Config)
            row := []string{r.ID}
            for _, m := range Metrics {
                if m.Area == area {
                    row = append(row, w.show(m, v))
                }
            }
            if area == Sharing {
                row = append(row, w.text(r.Value("recipients")), w.text(r.Value("installed")), w.text(r.Value("os_blocked")))
            }
            rows = append(rows, row)
        }
        fmt.Fprintf(w, "### %s\n\n", areaNames[area].In(w.l))
        w.table(head, rows)
    }
}

func (w *writer) trend(games []*Record) {
    w.title(titleTrend)
    var done []*Record
    for _, r := range games {
        if r.FinishedAt != nil {
            done = append(done, r)
        }
    }
    if len(done) < 2 {
        w.line(textNoTrend.In(w.l))
        return
    }
    first, previous, last := done[0], done[len(done)-2], done[len(done)-1]
    v1, v2, v3 := first.Values(w.Config), previous.Values(w.Config), last.Values(w.Config)
    var rows [][]string
    for _, m := range Metrics {
        change := unknown
        x, okX := v2[m.Key]
        y, okY := v3[m.Key]
        if m.Money && !w.Money {
            change = verdictNames[hidden].In(w.l)
        } else if okX && okY {
            change = w.format(m, math.Abs(y-x))
            if y > x {
                change = "+" + change
            } else if y < x {
                change = "-" + change
            }
        }
        rows = append(rows, []string{areaNames[m.Area].In(w.l), m.Label.In(w.l), w.show(m, v1), w.show(m, v2), w.show(m, v3), change})
    }
    h := w.all(headTrend[:]...)
    w.table(append(w.all(wordArea, wordMetric), h[0]+first.ID, h[1]+previous.ID, h[2]+last.ID, h[3]), rows)
}

func (w *writer) compare(games []*Record) {
    w.title(titleCompare)
    w.line(textCompare.In(w.l))
    if len(w.Baselines) == 0 {
        var rows [][]string
        for _, area := range Areas {
            rows = append(rows, []string{areaNames[area].In(w.l), verdictNames[undecided].In(w.l)})
        }
        w.line(textNoBaselines.In(w.l))
        w.table(w.all(wordArea, textAdvantage), rows)
        return
    }

    // For each stack and area, only the numbers of verdicts are counted
    type group struct {
        stack string
        area  Area
    }
    count := map[group]map[verdict]int{}
    var stacks []string
    details := &writer{Report: w.Report, l: w.l}
    for _, base := range w.Baselines {
        if !slices.Contains(stacks, base.Stack) {
            stacks = append(stacks, base.Stack)
            for _, area := range Areas {
                count[group{base.Stack, area}] = map[verdict]int{}
            }
        }
        for area, v := range details.pair(base, games) {
            for _, x := range v {
                count[group{base.Stack, area}][x]++
            }
        }
    }

    var rows [][]string
    for _, area := range Areas {
        row := []string{areaNames[area].In(w.l)}
        for _, stack := range stacks {
            n := count[group{stack, area}]
            switch {
            case n[gekWins]+n[gekLoses]+n[same] > 0:
                row = append(row, fmt.Sprintf(textCount.In(w.l), n[gekWins], n[gekLoses], n[same], n[undecided]))
            case n[hidden] > 0 && n[undecided] == 0:
                row = append(row, verdictNames[hidden].In(w.l))
            default:
                row = append(row, verdictNames[undecided].In(w.l))
            }
        }
        rows = append(rows, row)
    }
    head := []string{wordArea.In(w.l)}
    for _, stack := range stacks {
        head = append(head, wordVersus.In(w.l)+cell(stack))
    }
    w.line(textCounts.In(w.l))
    w.table(head, rows)
    w.WriteString(details.String())
}

// pair writes the comparison with one baseline, and returns the verdicts of each area.
func (w *writer) pair(base *Baseline, games []*Record) map[Area][]verdict {
    i := slices.IndexFunc(games, func(r *Record) bool { return r.ID == base.Game })
    var values map[string]float64
    if i >= 0 {
        values = games[i].Values(w.Config)
    }
    reason := ""
    switch {
    case i < 0:
        reason = fmt.Sprintf(reasonNoGame.In(w.l), base.Game)
    case games[i].Status() != Completed:
        reason = fmt.Sprintf(reasonUndone.In(w.l), base.Game)
    case !base.SameSpec:
        reason = reasonSpec.In(w.l)
    }

    fmt.Fprintf(w, "### "+textPair.In(w.l)+"\n\n", base.Game, cell(base.Stack))
    order := map[string]string{"gek-stack": "gek-stack", "baseline": cell(base.Stack), "": wordUnknown.In(w.l)}[base.BuiltFirst]
    fmt.Fprintf(w, "- "+textFirst.In(w.l)+"\n", order)
    if len(base.AIModels) > 0 {
        fmt.Fprintf(w, "- "+textModels.In(w.l)+"\n", cell(strings.Join(base.AIModels, ", ")))
    }
    if reason != "" {
        fmt.Fprintf(w, "- "+textReason.In(w.l)+"\n", reason)
    }
    if base.Notes != "" {
        fmt.Fprintf(w, "- "+textNote.In(w.l)+"\n", cell(base.Notes))
    }
    w.WriteString("\n")

    verdicts := map[Area][]verdict{}
    var rows [][]string
    for _, m := range Metrics {
        v := undecided
        if reason == "" {
            v = judge(m, values, base.Metrics[m.Key])
        }
        theirs := unknown
        if x := base.Metrics[m.Key]; x.Value != nil {
            theirs = w.format(m, *x.Value)
            if x.Source == "estimated" {
                theirs += wordEstimate.In(w.l)
            }
        }
        if m.Money && !w.Money {
            v, theirs = hidden, verdictNames[hidden].In(w.l)
        }
        verdicts[m.Area] = append(verdicts[m.Area], v)
        rows = append(rows, []string{areaNames[m.Area].In(w.l), m.Label.In(w.l), w.show(m, values), theirs, verdictNames[v].In(w.l)})
    }
    w.table([]string{wordArea.In(w.l), wordMetric.In(w.l), "gek-stack", cell(base.Stack), wordVerdict.In(w.l)}, rows)
    return verdicts
}

// judge decides on one metric. Estimates are never used.
func judge(m Metric, ours map[string]float64, theirs Measure) verdict {
    x, ok := ours[m.Key]
    if !ok || theirs.Value == nil || theirs.Source != "measured" {
        return undecided
    }
    y := *theirs.Value
    switch {
    case math.Abs(x-y) <= sameWithin*max(math.Abs(x), math.Abs(y)):
        return same
    case x > y == m.HigherIsBetter:
        return gekWins
    }
    return gekLoses
}

func (w *writer) notes(games []*Record) {
    if len(games) == 0 {
        return
    }
    w.title(titleNotes)
    for _, r := range games {
        fmt.Fprintf(w, "### %s\n\n", r.ID)
        for _, n := range noteNames {
            fmt.Fprintf(w, "- %s: %s\n", n.name.In(w.l), w.text(r.Value(n.key)))
        }
        items, err := stuckItems(r.Value("stuck"))
        if err != nil || len(items) == 0 {
            fmt.Fprintf(w, "- %s: %s\n", wordStuck.In(w.l), w.text(r.Value("stuck")))
        }
        for _, it := range items {
            fmt.Fprintf(w, "- %s: %s (%s%s)\n", wordStuck.In(w.l), cell(it.What), number(it.Minutes), wordMinutes.In(w.l))
        }
        var missing []string
        for _, f := range r.Unfinished() {
            if !f.Money {
                missing = append(missing, f.Key)
            }
        }
        if len(missing) > 0 {
            fmt.Fprintf(w, "- %s: %s\n", wordMissing.In(w.l), strings.Join(missing, ", "))
        }
        w.WriteString("\n")
    }
}

// show returns the value of a metric as it appears in a table.
func (w *writer) show(m Metric, values map[string]float64) string {
    if m.Money && !w.Money {
        return verdictNames[hidden].In(w.l)
    }
    v, ok := values[m.Key]
    if !ok {
        return unknown
    }
    return w.format(m, v)
}

func (w *writer) format(m Metric, v float64) string {
    switch {
    case m.Money:
        return number(math.Round(v*100) / 100)
    case m.Unit == "MB":
        return fmt.Sprintf("%.1f MB", v/1e6)
    case m.Unit == "h":
        return fmt.Sprintf("%.1f h", v)
    case m.Unit == "%":
        return fmt.Sprintf("%.0f%%", v)
    case m.Unit == "min":
        return number(math.Round(v*10)/10) + wordMinutes.In(w.l)
    case m.Unit != "":
        return number(math.Round(v*10)/10) + " " + m.Unit
    }
    return number(v)
}

func number(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// text returns a manual value as it appears in a table.
func (w *writer) text(v any) string {
    switch v := v.(type) {
    case nil:
        return unknown
    case float64:
        return number(v)
    case string:
        if v == "" {
            return wordNone.In(w.l)
        }
        return cell(v)
    case []any:
        if len(v) == 0 {
            return wordNone.In(w.l)
        }
        var s []string
        for _, x := range v {
            s = append(s, fmt.Sprint(x))
        }
        return cell(strings.Join(s, ", "))
    }
    return cell(fmt.Sprint(v))
}

func (w *writer) title(t lang.Text) { fmt.Fprintf(w, "## %s\n\n", t.In(w.l)) }
func (w *writer) line(s string)     { fmt.Fprintf(w, "%s\n\n", s) }

// all returns the texts in the language of the report.
func (w *writer) all(texts ...lang.Text) (s []string) {
    for _, t := range texts {
        s = append(s, t.In(w.l))
    }
    return s
}

func (w *writer) table(head []string, rows [][]string) {
    fmt.Fprintf(w, "| %s |\n|%s\n", strings.Join(head, " | "), strings.Repeat(" --- |", len(head)))
    for _, r := range rows {
        fmt.Fprintf(w, "| %s |\n", strings.Join(r, " | "))
    }
    w.WriteString("\n")
}

// cell keeps entered text from breaking a Markdown table.
func cell(s string) string {
    return strings.NewReplacer("|", "\\|", "\r\n", " ", "\n", " ", "<", "&lt;").Replace(s)
}
