package game

import (
    "strings"
    "testing"

    "github.com/hajimehoshi/ebiten/v2"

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

func TestMarks(t *testing.T) {
    for i, want := range []int{3, 11, 3, 11} {
        k := knobs[i]
        marks := k.marks()
        if len(marks) != want || marks[0] != k.low || marks[len(marks)-1] != k.high {
            t.Errorf("%s: %v", k.label, marks)
        }
    }
}

func TestDrag(t *testing.T) {
    g := start(t, twoPlayers)
    // Each drag starts at 0. The last position is where the button goes up
    drag := func(knob int, to ...float64) {
        g.turning, g.turnedFrom, g.turned = knob, 0, false
        for _, y := range to {
            g.drag(y, true)
        }
        g.drag(to[len(to)-1], false)
    }
    for _, test := range []struct {
        from int
        to   []float64
        want int
    }{
        {0, []float64{0}, 1}, // clicks go around
        {2, []float64{0}, 0},
        {0, []float64{-41}, 1},
        {0, []float64{-79}, 1},
        {0, []float64{-81}, 2},
        {0, []float64{-15}, 1},
        {2, []float64{15}, 1},
        {1, []float64{5}, 2}, // a shaky click
        {2, []float64{41}, 1},
        {2, []float64{-200}, 2}, // drags stop at the ends
        {0, []float64{200}, 0},
        {0, []float64{-41, 0}, 0},
    } {
        g.set.Level = test.from
        drag(0, test.to...)
        if g.set.Level != test.want || g.turning != -1 {
            t.Errorf("from %d by %v: %d, not %d", test.from, test.to, g.set.Level, test.want)
        }
    }
    g.set.Volume = 5
    drag(3, -18)
    if g.set.Volume != 7 {
        t.Errorf("volume %d", g.set.Volume)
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

// push gives the game one tick in which a button of a gamepad has been down for some ticks.
func push(g *Game, button ebiten.StandardGamepadButton, ticks int) {
    g.pads = gamepads{}
    g.pads.ticks[button] = ticks
    g.input()
    g.pads = gamepads{}
}

func TestGamepad(t *testing.T) {
    g := start(t, twoPlayers)
    g.input() // the mouse has come to its place
    push(g, padA, 1)
    if !g.keyboard || len(g.history) != 0 {
        t.Error("the first press has to show the cursor only")
    }
    g.cursor = 18
    g.pads.point(1, 0)
    g.input()
    if g.cursor != 19 {
        t.Errorf("the cursor is at %d", g.cursor)
    }
    push(g, padA, 2) // still held
    if len(g.history) != 0 {
        t.Error("a held button put down a disc")
    }
    push(g, padA, 1)
    if g.last != 19 {
        t.Errorf("the last move is %d", g.last)
    }
    push(g, padB, 1)
    if g.last != -1 || len(g.history) != 0 {
        t.Error("B didn't undo")
    }

    g.restart() // the discs of the undo are still turning
    g.choose(19)
    push(g, padStart, 1)
    push(g, padStart, holdTicks-1)
    if len(g.history) != 1 {
        t.Error("a short press of Start began a new game")
    }
    if s := g.status(); s != "hold for new game" || strings.ContainsFunc(s, unknown) {
        t.Errorf("the display says %q", s)
    }
    push(g, padStart, holdTicks)
    if len(g.history) != 0 {
        t.Error("holding Start didn't begin a new game")
    }
    g.choose(19)
    push(g, padStart, holdTicks+1) // still held
    if len(g.history) != 1 {
        t.Error("holding Start began two new games")
    }

    g.set.Volume = 5
    push(g, padRB, 1) // shows the level
    for range 3 {
        push(g, padRB, 1)
    }
    push(g, padRT, 1)
    push(g, padRT, 2)
    push(g, padRT, 20)
    push(g, padLT, 1)
    if g.shown != 3 || g.set.Volume != 6 {
        t.Errorf("knob %d, volume %d", g.shown, g.set.Volume)
    }
    push(g, padRB, 1)
    if g.shown != 0 {
        t.Errorf("knob %d after the last one", g.shown)
    }
}

func TestStick(t *testing.T) {
    var p gamepads
    for i, test := range []struct {
        x, y float64
        want int
    }{
        {0.3, 0, 0}, // not far enough
        {0.7, 0, 1},
        {0.5, 0, 0}, // trembling isn't a second step
        {0.7, 0.72, 0},
        {0.2, 0.9, 8},
        {0, 0, 0},
        {0, -1, -8},
        {-1, 0, -1},
    } {
        p.point(test.x, test.y)
        if got := p.step(); got != test.want {
            t.Errorf("%d: step %d, not %d", i, got, test.want)
        }
    }
    steps := 0
    for range 40 { // it has pointed left for one tick already
        p.point(-1, 0)
        steps += p.step()
    }
    if steps != -6 {
        t.Errorf("%d steps while the stick is held", steps)
    }
}
