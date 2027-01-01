package main

import (
    "strings"
    "testing"
)

func TestLicenseText(t *testing.T) {
    t.Chdir("../..")
    text, err := licenseText("GEK Arcade", []program{{".", desktop}, {"../cabinets/000-template-check", desktop}})
    if err != nil {
        t.Fatal(err)
    }
    for _, want := range []string{
        "The Go Authors",                  // Go
        "Apache License",                  // Ebitengine
        "Marcus Geelnard",                 // GLFW, from Ebitengine's NOTICE.md
        "Bigelow & Holmes Inc..",          // the Go fonts, used by the game
        "The DotGothic16 Project Authors", // the font of the launcher
        "SIL OPEN FONT LICENSE Version 1.1",
    } {
        if !strings.Contains(string(text), want) {
            t.Errorf("%q is missing from the licenses", want)
        }
    }
}
