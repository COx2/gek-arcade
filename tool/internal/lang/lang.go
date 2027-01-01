// Package lang holds the languages of the documents. English comes first, and the others are translations.
package lang

import "strings"

// Lang is one language.
type Lang int

const (
    En Lang = iota
    Ja
    Zh
)

// All is every language, in the order in which the documents list them.
var All = []Lang{En, Ja, Zh}

// Tag returns the language tag, as used in file names and in cabinet.json.
func (l Lang) Tag() string { return [...]string{"en", "ja", "zh-CN"}[l] }

// File returns the file name of a document: README.md, README.ja.md or README.zh-CN.md.
func (l Lang) File(name string) string {
    if l == En {
        return name + ".md"
    }
    return name + "." + l.Tag() + ".md"
}

// Links returns the line that leads to the same document in the other languages.
func (l Lang) Links(name string) string {
    var links []string
    for _, other := range All {
        title := [...]string{"English", "日本語", "简体中文"}[other]
        if other != l {
            title = "[" + title + "](" + other.File(name) + ")"
        }
        links = append(links, title)
    }
    return strings.Join(links, " | ")
}

// Text is the same text in each language, in the order of All.
type Text [3]string

// In returns the text in the language l.
func (t Text) In(l Lang) string { return t[l] }

// Pick returns the text for l from a map with language tags as keys. If it's empty, English takes its place.
func Pick(m map[string]string, l Lang) string {
    if s := m[l.Tag()]; s != "" {
        return s
    }
    return m[En.Tag()]
}
