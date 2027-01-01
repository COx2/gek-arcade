package metrics

import (
    "encoding/json"
    "errors"
    "fmt"
    "math"
    "slices"
    "strconv"
    "strings"
)

// Kind is the kind of a value entered by hand.
type Kind int

const (
    Number Kind = iota // a number, 0 or more
    Count              // a whole number, 0 or more
    Text
    Choice // one of Options
    List   // separated by commas, and only from Options if there are any
    Stuck  // where work got stuck, one "minutes:what" at a time
)

// Field defines a value that is asked from a person. The questions, --set, the checks and the report all use this table.
type Field struct {
    Key     string
    Ask     string // the question
    Kind    Kind
    Options []string
    Max     float64 // no limit if 0
    Later   bool    // known only after sharing, so the first finish doesn't ask for it
    Money   bool    // money. Saved in metrics/private/, which is not in git
}

// Fields are in the order of the questions. Keep them answerable within 5 minutes per game.
var Fields = []Field{
    {Key: "outcome", Ask: "Outcome (completed or unfinished)", Kind: Choice, Options: []string{"completed", "unfinished"}},
    {Key: "size", Ask: "Size (S, M or L)", Kind: Choice, Options: []string{"S", "M", "L"}},
    {Key: "work_hours", Ask: "Hours of work (such as 3.5)", Kind: Number},
    {Key: "ai_models", Ask: "AI models you used (separated by commas)", Kind: List},
    {Key: "fun", Ask: "Fun of making it (1-5)", Kind: Count, Max: 5},
    {Key: "stuck", Ask: "Where you got stuck (minutes until solved:what happened, such as 20:no sound)", Kind: Stuck},
    {Key: "known_bugs", Ask: "Number of known bugs", Kind: Count},
    {Key: "cut_scope", Ask: "What you cut to finish in one day", Kind: Text},
    {Key: "verified_os", Ask: "OSes you ran the game on yourself (windows,macos)", Kind: List, Options: []string{"windows", "macos"}},
    {Key: "ai_cost", Ask: "Cost of AI usage", Kind: Number, Money: true},
    {Key: "other_cost", Ask: "Total cost of tools, signing and sharing", Kind: Number, Money: true},
    {Key: "license_limits", Ask: "License limits on selling it", Kind: Text},
    {Key: "strengths", Ask: "Strengths that other stacks lack", Kind: Text},

    {Key: "recipients", Ask: "How many people you gave its own installer to (without the all-in-one)", Kind: Count, Later: true},
    {Key: "installed", Ask: "How many of them installed it", Kind: Count, Later: true},
    {Key: "players", Ask: "How many played it, in any way", Kind: Count, Later: true},
    {Key: "os_blocked", Ask: "How many were stopped by a warning of the OS", Kind: Count, Later: true},
    {Key: "replay_asked", Ask: "How many answered whether they want to play again", Kind: Count, Later: true},
    {Key: "replay_yes", Ask: "How many of them want to play again", Kind: Count, Later: true},
    {Key: "price", Ask: "Price they would pay (median of the answers)", Kind: Number, Later: true, Money: true},
}

// FieldOf returns the definition of key.
func FieldOf(key string) (Field, bool) {
    i := slices.IndexFunc(Fields, func(f Field) bool { return f.Key == key })
    if i < 0 {
        return Field{}, false
    }
    return Fields[i], true
}

// StuckItem is one place where work got stuck.
type StuckItem struct {
    What    string  `json:"what"`
    Minutes float64 `json:"minutes"`
}

// Parse turns the input into a value. "null" means unknown, and "none" (or its Japanese form) means known to be nothing.
func (f Field) Parse(s string) (any, error) {
    s = strings.TrimSpace(s)
    if s == "null" {
        return nil, nil
    }
    none := s == "なし" || s == "none"
    var v any
    switch f.Kind {
    case Number, Count:
        n, err := strconv.ParseFloat(s, 64)
        if err != nil {
            return nil, fmt.Errorf("%s: %q is not a number (use null if you don't know)", f.Key, s)
        }
        v = n
    case Text:
        if none {
            s = ""
        }
        v = s
    case Choice:
        v = s
    case List:
        list := []any{}
        if !none {
            for _, item := range strings.Split(s, ",") {
                if item = strings.TrimSpace(item); item != "" {
                    list = append(list, item)
                }
            }
        }
        v = list
    case Stuck:
        list := []any{}
        if !none {
            minutes, what, ok := strings.Cut(s, ":")
            n, err := strconv.ParseFloat(strings.TrimSpace(minutes), 64)
            if !ok || err != nil {
                return nil, fmt.Errorf("%s: please write it as minutes:what (such as 20:no sound)", f.Key)
            }
            list = append(list, map[string]any{"what": strings.TrimSpace(what), "minutes": n})
        }
        v = list
    }
    return v, f.Check(v)
}

// Check checks a value read from JSON or returned by Parse.
func (f Field) Check(v any) error {
    if v == nil {
        return nil
    }
    bad := func(why string) error { return fmt.Errorf("%s: %s", f.Key, why) }
    switch f.Kind {
    case Number, Count:
        n, ok := v.(float64)
        switch {
        case !ok || n < 0 || math.IsNaN(n) || math.IsInf(n, 0):
            return bad("must be a number, 0 or more")
        case f.Kind == Count && n != math.Trunc(n):
            return bad("must be a whole number")
        case f.Max > 0 && (n < 1 || n > f.Max):
            return bad(fmt.Sprintf("must be from 1 to %g", f.Max))
        }
    case Text:
        if _, ok := v.(string); !ok {
            return bad("must be text")
        }
    case Choice:
        if s, _ := v.(string); !slices.Contains(f.Options, s) {
            return bad("must be one of " + strings.Join(f.Options, ", "))
        }
    case List:
        list, ok := v.([]any)
        if !ok {
            return bad("must be a list")
        }
        for _, item := range list {
            if s, _ := item.(string); s == "" || f.Options != nil && !slices.Contains(f.Options, s) {
                return bad(fmt.Sprintf("can't use %v", item))
            }
        }
    case Stuck:
        if _, err := stuckItems(v); err != nil {
            return bad(err.Error())
        }
    }
    return nil
}

func stuckItems(v any) ([]StuckItem, error) {
    b, err := json.Marshal(v)
    if err != nil {
        return nil, err
    }
    var items []StuckItem
    if err := json.Unmarshal(b, &items); err != nil {
        return nil, errors.New("must be a list of pairs of what and minutes")
    }
    for _, it := range items {
        if it.What == "" || it.Minutes < 0 {
            return nil, errors.New("the description is empty, or the minutes are negative")
        }
    }
    return items, nil
}
