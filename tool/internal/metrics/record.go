// Package metrics reads and writes the record of each game, and makes the SCORES reports.
//
// Unknown values stay null. They are never filled with 0 or a guess.
package metrics

import (
    "bytes"
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "io/fs"
    "os"
    "path/filepath"
    "slices"
    "strings"
    "time"
)

const schema = 1

// Versions are the versions of the tools used to make the game.
type Versions struct {
    GekStack string `json:"gek_stack"`
    Go       string `json:"go"`
    Kompou   string `json:"kompou"`
}

// Output is one file to share.
type Output struct {
    File  string `json:"file"`
    Bytes int64  `json:"bytes"`
}

// Build is one run of arcade build.
type Build struct {
    At      time.Time `json:"at"`
    On      string    `json:"on"` // OS and CPU of the build
    Target  string    `json:"target"`
    OK      bool      `json:"ok"`
    Seconds float64   `json:"seconds"`
    Outputs []Output  `json:"outputs"`
}

// Record is the content of metrics/games/NNN-name.json.
type Record struct {
    Schema          int        `json:"schema"`
    ID              string     `json:"id"`
    Stack           string     `json:"stack"`
    Excluded        string     `json:"excluded"` // why it's left out of the report. Empty if it counts
    Versions        Versions   `json:"versions"`
    TemplateHash    string     `json:"template_hash"` // tells whether the code still is the template
    StartedAt       time.Time  `json:"started_at"`
    PlayableAt      *time.Time `json:"playable_at"`
    DistAt          *time.Time `json:"dist_at"`
    FinishedAt      *time.Time `json:"finished_at"`
    CompileFailures int        `json:"compile_failures"` // compile errors in arcade run
    Builds          []Build    `json:"builds"`
    // The latest startup times in milliseconds, newest first. A fixed number is kept and the median is used,
    // so that good values can't be picked
    StartupMS []int          `json:"startup_ms"`
    Manual    map[string]any `json:"manual"`

    money map[string]any // saved in metrics/private/games/
}

const startupSamples = 5

// NewRecord makes the record of a game that has just been started.
func NewRecord(id string, v Versions, templateHash, excluded string, now time.Time) *Record {
    r := &Record{Schema: schema, ID: id, Stack: "gek-stack", Excluded: excluded, Versions: v, TemplateHash: templateHash,
        StartedAt: now.Truncate(time.Second), Builds: []Build{}, StartupMS: []int{}}
    r.fill()
    return r
}

// fill adds the missing manual keys as null, so that the file shows what hasn't been entered yet.
func (r *Record) fill() {
    if r.Manual == nil {
        r.Manual = map[string]any{}
    }
    if r.money == nil {
        r.money = map[string]any{}
    }
    for _, f := range Fields {
        m := r.Manual
        if f.Money {
            m = r.money
        }
        if _, ok := m[f.Key]; !ok {
            m[f.Key] = nil
        }
    }
}

// Value returns a manual value, or nil if it's unknown.
func (r *Record) Value(key string) any {
    if v, ok := r.money[key]; ok {
        return v
    }
    return r.Manual[key]
}

// Set changes one manual value.
func (r *Record) Set(f Field, v any) {
    if f.Money {
        r.money[f.Key] = v
    } else {
        r.Manual[f.Key] = v
    }
}

// Ran records the result of arcade run. Nothing changes once the game is finished.
// A game is first playable at the first run that lasts 10 seconds and ends normally after the code differs from the template.
func (r *Record) Ran(started time.Time, seconds float64, startup *int, ok, changed bool) {
    if r.FinishedAt != nil {
        return
    }
    if startup != nil {
        r.StartupMS = append([]int{*startup}, r.StartupMS...)
        r.StartupMS = r.StartupMS[:min(len(r.StartupMS), startupSamples)]
    }
    if r.PlayableAt == nil && ok && changed && seconds >= 10 {
        at := started.Truncate(time.Second)
        r.PlayableAt = &at
    }
}

// Built records the result of arcade build. Nothing changes once the game is finished.
// The installers are complete at the last successful build for every OS before finish.
func (r *Record) Built(b Build, v Versions) {
    if r.FinishedAt != nil {
        return
    }
    r.Builds = append(r.Builds, b)
    r.Versions.Go, r.Versions.Kompou = v.Go, v.Kompou
    if b.OK && b.Target == "all" {
        at := b.At.Add(time.Duration(b.Seconds * float64(time.Second))).Truncate(time.Second)
        r.DistAt = &at
    }
}

// Unfinished returns the manual fields that are still null.
func (r *Record) Unfinished() (fields []Field) {
    for _, f := range Fields {
        if r.Value(f.Key) == nil {
            fields = append(fields, f)
        }
    }
    return fields
}

// Check looks for contradictions in the record.
func (r *Record) Check() error {
    var errs []error
    if r.Schema != schema {
        errs = append(errs, fmt.Errorf("schema %d is not supported", r.Schema))
    }
    if r.StartedAt.IsZero() {
        errs = append(errs, errors.New("started_at is missing"))
    }
    for _, at := range []*time.Time{r.PlayableAt, r.DistAt, r.FinishedAt} {
        if at != nil && at.Before(r.StartedAt) {
            errs = append(errs, errors.New("there is a time before the start"))
        }
    }
    for m, money := range map[*map[string]any]bool{&r.Manual: false, &r.money: true} {
        for key, v := range *m {
            f, ok := FieldOf(key)
            switch {
            case !ok:
                errs = append(errs, fmt.Errorf("unknown key %s", key))
            case f.Money != money:
                errs = append(errs, fmt.Errorf("%s is in the wrong place (money belongs only in metrics/private/)", key))
            default:
                errs = append(errs, f.Check(v))
            }
        }
    }
    for _, pair := range [][2]string{{"replay_yes", "replay_asked"}, {"installed", "recipients"}} {
        a, okA := r.Value(pair[0]).(float64)
        b, okB := r.Value(pair[1]).(float64)
        if okA && okB && a > b {
            errs = append(errs, fmt.Errorf("%s is larger than %s", pair[0], pair[1]))
        }
    }
    return errors.Join(errs...)
}

// Store is the place of metrics/.
type Store struct{ Dir string }

func (s Store) game(id string) string { return filepath.Join(s.Dir, "games", id+".json") }
func (s Store) money(id string) string {
    return filepath.Join(s.Dir, "private", "games", id+".json")
}

// Load reads a record. If there is none, the error is fs.ErrNotExist.
func (s Store) Load(id string) (*Record, error) {
    r := &Record{}
    if err := readJSON(s.game(id), r); err != nil {
        return nil, err
    }
    if err := readJSON(s.money(id), &r.money); err != nil && !errors.Is(err, fs.ErrNotExist) {
        return nil, err
    }
    r.fill()
    err := r.Check()
    if r.ID != id {
        err = errors.Join(err, fmt.Errorf("the id %q differs from the file name", r.ID))
    }
    if err != nil {
        return nil, fmt.Errorf("%s: %w", s.game(id), err)
    }
    return r, nil
}

// Save checks the record before writing. Money goes into a file of its own, and only once some has been entered.
func (s Store) Save(r *Record) error {
    if err := r.Check(); err != nil {
        return err
    }
    _, err := os.Stat(s.money(r.ID))
    entered := err == nil
    for _, v := range r.money {
        entered = entered || v != nil
    }
    if entered {
        if err := writeJSON(s.money(r.ID), r.money); err != nil {
            return err
        }
    }
    return writeJSON(s.game(r.ID), r)
}

// LoadAll reads all records in the order of the numbers.
func (s Store) LoadAll() ([]*Record, error) {
    ids, err := jsonNames(filepath.Join(s.Dir, "games"))
    if err != nil {
        return nil, err
    }
    var records []*Record
    var errs []error
    for _, id := range ids {
        r, err := s.Load(id)
        if err != nil {
            errs = append(errs, err)
            continue
        }
        records = append(records, r)
    }
    return records, errors.Join(errs...)
}

// Config is the content of metrics/config.json. It's about money, so it's not in git.
type Config struct {
    Currency         string   `json:"currency"`
    HourlyRate       *float64 `json:"hourly_rate"`
    AnnualFixedCost  *float64 `json:"annual_fixed_cost"`
    FixedCostDivisor *float64 `json:"fixed_cost_divisor"`
}

// LoadConfig reads config.json. If it's missing or still has a null, the result is nil and no money is calculated.
func (s Store) LoadConfig() (*Config, error) {
    file := filepath.Join(s.Dir, "config.json")
    c := &Config{}
    if err := readJSON(file, c); errors.Is(err, fs.ErrNotExist) {
        return nil, nil
    } else if err != nil {
        return nil, err
    }
    if c.HourlyRate == nil || c.AnnualFixedCost == nil || c.FixedCostDivisor == nil || c.Currency == "" {
        return nil, nil
    }
    if *c.HourlyRate < 0 || *c.AnnualFixedCost < 0 || *c.FixedCostDivisor <= 0 {
        return nil, fmt.Errorf("%s: an amount is negative, or the number of games is not above 0", file)
    }
    return c, nil
}

func jsonNames(dir string) ([]string, error) {
    files, err := filepath.Glob(filepath.Join(dir, "*.json"))
    if err != nil {
        return nil, err
    }
    for i, f := range files {
        files[i] = strings.TrimSuffix(filepath.Base(f), ".json")
    }
    slices.Sort(files)
    return files, nil
}

// readJSON treats unknown keys as errors, so that typos are noticed.
func readJSON(file string, v any) error {
    b, err := os.ReadFile(file)
    if err != nil {
        return err
    }
    d := json.NewDecoder(bytes.NewReader(b))
    d.DisallowUnknownFields()
    if err := d.Decode(v); err != nil {
        return fmt.Errorf("%s: %w", file, err)
    }
    if _, err := d.Token(); err != io.EOF {
        return fmt.Errorf("%s: there is something after the JSON", file)
    }
    return nil
}

func writeJSON(file string, v any) error {
    var b bytes.Buffer
    e := json.NewEncoder(&b)
    e.SetEscapeHTML(false)
    e.SetIndent("", "  ")
    if err := e.Encode(v); err != nil {
        return err
    }
    return WriteFile(file, b.Bytes())
}

// WriteFile writes under another name and then replaces the file, so that an interruption can't break the original.
func WriteFile(file string, data []byte) error {
    if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
        return err
    }
    tmp := file + ".tmp"
    if err := os.WriteFile(tmp, data, 0o644); err != nil {
        return err
    }
    if err := os.Rename(tmp, file); err != nil {
        os.Remove(tmp)
        return err
    }
    return nil
}
