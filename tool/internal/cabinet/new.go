package cabinet

import (
    "bytes"
    "embed"
    "encoding/json"
    "errors"
    "fmt"
    "io/fs"
    "os"
    "path/filepath"
    "regexp"
    "strconv"
    "strings"

    "gek-arcade/tool/internal/lang"
    "gek-arcade/tool/internal/source"
)

const (
    maker    = "COx2"
    idPrefix = "io.github.cox2."
)

// The READMEs of a game. Those of the template call go and kompou directly, so these take their place.
//
//go:embed readme/*.md
var readmes embed.FS

// NextID returns the next ID. A number isn't used again while its record is there, even if the folder is gone.
// check uses 000, for checking arcade itself.
func NextID(root, name string, check bool) (string, error) {
    if !idForm.MatchString("000-" + name) {
        return "", fmt.Errorf("can't use the name %q. Please use lowercase letters, digits and - (such as star-ring)", name)
    }
    used, err := List(root)
    if err != nil {
        return "", err
    }
    records, err := filepath.Glob(filepath.Join(root, "metrics", "games", "*.json"))
    if err != nil {
        return "", err
    }
    for _, r := range records {
        used = append(used, strings.TrimSuffix(filepath.Base(r), ".json"))
    }
    last := 0
    for _, id := range used {
        m := idForm.FindStringSubmatch(id)
        if m == nil {
            continue
        }
        n, _ := strconv.Atoi(m[1])
        last = max(last, n)
        if m[2] == name { // with the same identifier, one game would be taken for a new version of the other
            return "", fmt.Errorf("there is already a game with this name: %s", id)
        }
        if check && n == 0 {
            return "", fmt.Errorf("there is already a game for checking: %s", id)
        }
    }
    if check {
        return "000-" + name, nil
    }
    if last >= 999 {
        return "", errors.New("all numbers up to 999 are taken")
    }
    return fmt.Sprintf("%03d-%s", last+1, name), nil
}

// Create copies the template to make a game. It gets ready in tmp and then moves into cabinets/.
func Create(root, template, tmp, id string) error {
    m := idForm.FindStringSubmatch(id)
    if m == nil {
        return fmt.Errorf("the ID %q is not of the form NNN-name", id)
    }
    stage, err := os.MkdirTemp(tmp, "new-")
    if err != nil {
        return err
    }
    defer os.RemoveAll(stage)
    dir := filepath.Join(stage, id)
    if err := os.CopyFS(dir, os.DirFS(template)); err != nil {
        return err
    }
    // the 0BSD of the template could be mistaken for the license of the game
    if err := os.Remove(filepath.Join(dir, "LICENSE")); err != nil && !errors.Is(err, fs.ErrNotExist) {
        return err
    }
    title, exe := names(m[2])
    app, err := os.ReadFile(filepath.Join(dir, "app.json"))
    if err != nil {
        return err
    }
    for _, kv := range [][2]string{{"name", title}, {"exe", exe}, {"maker", maker}, {"identifier", idPrefix + m[2]}} {
        if app, err = setString(app, kv[0], kv[1]); err != nil {
            return fmt.Errorf("app.json of the template: %w", err)
        }
    }
    // The template is indented with tabs, and this repository with spaces
    if _, err := source.FormatDir(dir); err != nil {
        return err
    }
    blank := map[string]string{}
    for _, l := range lang.All {
        blank[l.Tag()] = ""
        text, err := readmes.ReadFile("readme/" + l.File("README"))
        if err != nil {
            return err
        }
        filled := strings.NewReplacer("@NAME@", title, "@ID@", id, "@LINKS@", l.Links("README")).Replace(string(text))
        if err := os.WriteFile(filepath.Join(dir, l.File("README")), []byte(filled), 0o644); err != nil {
            return err
        }
    }
    info, err := json.MarshalIndent(Info{Description: blank, Controls: blank}, "", "  ")
    if err != nil {
        return err
    }
    err = errors.Join(
        os.WriteFile(filepath.Join(dir, "app.json"), app, 0o644),
        os.WriteFile(filepath.Join(dir, "cabinet.json"), append(info, '\n'), 0o644),
        os.MkdirAll(filepath.Join(root, "cabinets"), 0o755),
    )
    if err != nil {
        return err
    }
    return os.Rename(dir, Dir(root, id))
}

// names makes "Star Ring" and "StarRing" from star-ring.
func names(name string) (title, exe string) {
    words := strings.Split(name, "-")
    for i, w := range words {
        words[i] = strings.ToUpper(w[:1]) + w[1:]
    }
    return strings.Join(words, " "), strings.Join(words, "")
}

// setString changes one string value, and keeps the order of the JSON and the keys it doesn't know.
func setString(b []byte, key, value string) ([]byte, error) {
    form := regexp.MustCompile(`("` + regexp.QuoteMeta(key) + `"\s*:\s*)"[^"\\]*"`)
    at := form.FindAllSubmatchIndex(b, -1)
    if len(at) != 1 {
        return nil, fmt.Errorf("expected exactly one %s", key)
    }
    quoted, err := json.Marshal(value)
    if err != nil {
        return nil, err
    }
    return bytes.Join([][]byte{b[:at[0][3]], quoted, b[at[0][1]:]}, nil), nil
}
