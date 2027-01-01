package main

import (
    "bufio"
    "errors"
    "fmt"
    "io"
    "os"
    "strings"
    "time"

    "gek-arcade/tool/internal/cabinet"
    "gek-arcade/tool/internal/lang"
    "gek-arcade/tool/internal/metrics"
)

// finish records the completion and collects the values that only a person knows.
// From the second time on, it keeps the time of completion and asks only for what is still unknown. --set also replaces known values.
func (a *app) finish(query string, args []string) error {
    id, err := cabinet.Find(a.root, query)
    if err != nil {
        return err
    }
    r, err := a.store.Load(id)
    if err != nil {
        return err
    }
    now := time.Now().Truncate(time.Second)
    given, err := applySets(r, args)
    if err != nil {
        return err
    }
    first := r.FinishedAt == nil
    if !given && interactive() {
        if first {
            fmt.Printf("Finishing %s. If you don't know an answer, just press Enter (it stays unknown).\n", id)
            fmt.Println("Type none for what you know to be nothing. Please don't write anyone's name.")
        } else {
            fmt.Printf("Here is what is still unknown about %s. If you don't know an answer yet, just press Enter.\n", id)
        }
        if err := ask(os.Stdin, os.Stdout, r, first); err != nil {
            return err
        }
    }
    if first {
        if err := ready(r); err != nil {
            return err
        }
        r.FinishedAt = &now
    }
    if err := a.store.Save(r); err != nil {
        return err
    }
    if first {
        fmt.Printf("Recorded the finish of %s (%s).\n", id, metrics.StatusName(r.Status(), lang.En))
    } else {
        fmt.Printf("Updated the record of %s.\n", id)
    }
    if left := r.Unfinished(); len(left) > 0 {
        fmt.Printf("\nNot entered yet (you can also use arcade finish %s --set key=value):\n", id)
        for _, f := range left {
            later := ""
            if f.Later {
                later = "[after sharing] "
            }
            fmt.Printf("  %-15s %s%s\n", f.Key, later, f.Ask)
        }
    }
    return nil
}

// ready checks whether the game may be recorded as finished. Unfinished games can be kept, too, but they are told apart.
func ready(r *metrics.Record) error {
    switch r.Value("outcome") {
    case "unfinished":
        return nil
    case nil: // the time of completion can't be changed later, so this one value must be known
        return errors.New("the outcome is not known, so nothing was saved. Please add --set outcome=completed or --set outcome=unfinished")
    }
    if r.DistAt == nil {
        return errors.New("arcade build has not succeeded for every OS yet. To close the game as unfinished, use the outcome unfinished (--set outcome=unfinished)")
    }
    return nil
}

// applySets puts --set key=value into the record. Repeating stuck adds more items.
func applySets(r *metrics.Record, args []string) (bool, error) {
    var stuck []any
    for i := 0; i < len(args); i++ {
        pair, ok := strings.CutPrefix(args[i], "--set=")
        if !ok {
            if args[i] != "--set" || i+1 == len(args) {
                return false, fmt.Errorf("finish takes arguments of the form --set key=value, not %q", args[i])
            }
            i++
            pair = args[i]
        }
        key, text, ok := strings.Cut(pair, "=")
        f, known := metrics.FieldOf(key)
        if !ok || !known {
            return false, fmt.Errorf("can't read %q. The keys are: %s", pair, keys())
        }
        v, err := f.Parse(text)
        if err != nil {
            return false, err
        }
        if list, isList := v.([]any); isList && f.Kind == metrics.Stuck {
            stuck = append(stuck, list...)
            v = append([]any{}, stuck...)
        }
        r.Set(f, v)
    }
    return len(args) > 0, nil
}

func keys() string {
    var s []string
    for _, f := range metrics.Fields {
        s = append(s, f.Key)
    }
    return strings.Join(s, ", ")
}

// ask asks for the unknown values in order. The first finish leaves out what is known only after sharing, and insists on the outcome.
func ask(in io.Reader, out io.Writer, r *metrics.Record, first bool) error {
    lines := bufio.NewScanner(in)
    for _, f := range r.Unfinished() {
        if first && f.Later {
            continue
        }
        var stuck []any
        for {
            fmt.Fprintf(out, "%s: ", f.Ask)
            if !lines.Scan() { // at the end of the input, the rest stays unknown
                fmt.Fprintln(out)
                return lines.Err()
            }
            text := strings.TrimSpace(lines.Text())
            must := first && f.Key == "outcome"
            if text == "" && !must {
                break
            }
            v, err := f.Parse(text)
            if err != nil {
                fmt.Fprintln(out, " ", err)
                continue
            }
            if must { // check whether the game can be finished before asking for everything else
                r.Set(f, v)
                if err := ready(r); err != nil {
                    fmt.Fprintln(out, " ", err)
                    continue
                }
            }
            if list, ok := v.([]any); ok && f.Kind == metrics.Stuck && len(list) > 0 {
                stuck = append(stuck, list...)
                r.Set(f, stuck)
                fmt.Fprint(out, "  Add another one, or press Enter to go on\n")
                continue
            }
            r.Set(f, v)
            break
        }
    }
    return nil
}

// interactive reports whether a person can type into the terminal.
func interactive() bool {
    info, err := os.Stdin.Stat()
    return err == nil && info.Mode()&os.ModeCharDevice != 0
}
