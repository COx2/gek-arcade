package main

import "testing"

func TestLoadWebGame(t *testing.T) {
    g, err := loadWebGame("../../../cabinets/000-template-check")
    if err != nil {
        t.Fatal(err)
    }
    if g.ID != "000-template-check" || g.Name == "" || g.Version == "" || g.Exe == "" {
        t.Errorf("%+v", g)
    }
}
