package main

import (
    "strings"
    "testing"
)

func TestLicenseText(t *testing.T) {
    t.Chdir("../..")
    text, err := licenseText("GEK Arcade", []string{"../cabinets/000-template-check"})
    if err != nil {
        t.Fatal(err)
    }
    for _, want := range []string{
        "The Go Authors",         // Go
        "Apache License",         // Ebitengine
        "Marcus Geelnard",        // GLFW, from Ebitengine's NOTICE.md
        "Bigelow & Holmes Inc..", // the Go fonts, used by the game
        "Kim Jeong-Hwan",         // the fonts inside bitmapfont
        "M+ BITMAP FONTS",
        "TakWolf",
        "Cubic 11",
        "Lee Minseo",
        "SIL OPEN FONT LICENSE Version 1.1",
    } {
        if !strings.Contains(string(text), want) {
            t.Errorf("%q is missing from the licenses", want)
        }
    }
}
