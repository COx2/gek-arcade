package game

import (
    "strings"
    "testing"

    "yourgame/internal/rules"
    "yourgame/internal/sound"
)

func start(t *testing.T, side int) *Game {
    g := New(t.TempDir(), sound.Silent())
    g.set.Side, g.set.Level = side, 0
    g.restart()
    return g
}

// finish plays the person's moves, too, until the game is over.
func finish(t *testing.T, g *Game) {
    for range 60 * 60 * 10 {
        if g.over {
            return
        }
        if err := g.Update(); err != nil {
            t.Fatal(err)
        }
        if moves := g.state.Moves(); g.human() {
            for i := range 64 {
                if has(moves, i) {
                    g.choose(i)
                    break
                }
            }
        }
        if s := g.status(); strings.ContainsFunc(s, unknown) {
            t.Fatalf("no glyph for %q", s)
        }
    }
    t.Fatal("the game doesn't end")
}

func unknown(r rune) bool {
    _, ok := glyphs[r]
    return !ok && r != ' '
}

func TestPlayToTheEnd(t *testing.T) {
    for side := range sides {
        g := start(t, side)
        finish(t, g)
        black, white := g.state.Board.Count(rules.Black), g.state.Board.Count(rules.White)
        played := g.set.Wins + g.set.Losses
        if want := int(b2f(side != twoPlayers && black != white)); played != want {
            t.Errorf("side %d: %d games are counted, not %d", side, played, want)
        }
        // Undo after the end must not count the game again
        g.undo()
        if g.over {
            t.Error("undo didn't bring the game back")
        }
        finish(t, g)
        if again := g.set.Wins + g.set.Losses; played == 1 && again != 1 {
            t.Errorf("side %d: counted %d times", side, again)
        }
    }
}

func TestUndo(t *testing.T) {
    g := start(t, playBlack)
    before := g.state
    g.choose(19)
    for len(g.history) < 2 {
        _ = g.Update()
    }
    g.undo()
    if g.state != before || g.last != -1 {
        t.Errorf("undo went back to %+v", g.state)
    }
}

func TestSettingsAreKept(t *testing.T) {
    dir := t.TempDir()
    g := New(dir, sound.Silent())
    g.turn(0, 2) // from lagom over storm to fika
    g.turn(1, -100)
    g.press(keyLoop)
    g = New(dir, sound.Silent())
    if g.set.Level != 0 || g.set.Tempo != 60 || g.set.Loop {
        t.Errorf("%+v", g.set)
    }
}

func TestMouse(t *testing.T) {
    if got := padAt(boardX+padSize/2+pitch*2, boardY+padSize/2+pitch*3); got != 26 {
        t.Errorf("pad %d", got)
    }
    if padAt(boardX-5, boardY) != -1 || padAt(boardX+8*pitch+1, boardY) != -1 {
        t.Error("found a pad outside the board")
    }
    if knobAt(knobX+knobPitch, knobY) != 1 || keyAt(keyX+keyPitch*3+5, keyY+5) != 3 {
        t.Error("the knobs or keys are somewhere else")
    }
}

func TestGlyphs(t *testing.T) {
    for _, k := range knobs {
        for _, s := range append(k.names, k.label) {
            if strings.ContainsFunc(s, unknown) {
                t.Errorf("no glyph for %q", s)
            }
        }
    }
    for _, s := range []string{"1.5", "0", "0.05"} {
        if got := number(s); got != map[string]float32{"1.5": 1.5, "0": 0, "0.05": 0.05}[s] {
            t.Errorf("number(%s) = %v", s, got)
        }
    }
}
