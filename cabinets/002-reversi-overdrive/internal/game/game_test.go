package game

import (
    "math"
    "testing"

    "github.com/hajimehoshi/ebiten/v2"

    "yourgame/internal/rules"
    "yourgame/internal/sound"
)

// playOut plays the person's moves, too, until the result is on the screen.
func playOut(t *testing.T, g *Game) {
    for range 60 * 60 * 6 {
        if g.scene == over {
            return
        }
        if g.mayChoose() {
            // Between two moves, the show has to agree with the rules
            board := g.state.Board
            if want := [2]int{board.Count(rules.Black), board.Count(rules.White)}; g.score != want {
                t.Fatalf("the show counted %v, not %v", g.score, want)
            }
            if g.charges != g.state.Charges {
                t.Fatalf("the show has %v charges left, not %v", g.charges, g.state.Charges)
            }
            for i := range 64 {
                side, ok := board.At(i)
                if d := g.discs[i]; ok != (d.motion == resting) || ok && side != d.side {
                    t.Fatalf("square %d shows %+v", i, d)
                }
            }
            m := rules.Choose(g.state, rules.Easy, g.rnd)
            g.links = m.Links
            g.choose(m.Square)
        }
        g.slow = 1
        if g.busy() {
            g.now += 0.05 // fast-forward
        }
        if err := g.Update(); err != nil {
            t.Fatal(err)
        }
    }
    t.Fatal("the game doesn't end")
}

func TestPlayToTheEnd(t *testing.T) {
    for choice := range choices {
        if choice == 2 {
            continue // like the second, only slower
        }
        g := New(sound.Silent())
        g.start(choice)
        playOut(t, g)
        if want := [2]int{g.state.Board.Count(rules.Black), g.state.Board.Count(rules.White)}; g.score != want {
            t.Errorf("the towers have %v discs, not %v", g.score, want)
        }
        g.start(choice) // again
        if g.scene != playing || g.score != [2]int{2, 2} {
            t.Error("the next game doesn't start")
        }
    }
}

// Where a square is on the screen and which square is there have to match
func TestPointAtSquares(t *testing.T) {
    g := New(sound.Silent())
    g.start(3)
    for range 400 {
        _ = g.Update()
    }
    for i := range 64 {
        x, y, size, ok := g.stage.project(place(i))
        if size < 40 || size > 110 { // squares are 1 unit wide, and 8 of them fill most of the screen
            t.Errorf("a unit at square %d is %.0f pixels", i, size)
        }
        if !ok || x < 0 || y < 0 || x > Width || y > Height {
            t.Errorf("square %d is at %.0f, %.0f, outside the screen", i, x, y)
        }
        if got := g.squareAt(x, y); got != i {
            t.Errorf("found square %d at the place of %d", got, i)
        }
        // Tetra3D has to agree, because it draws the board
        p := g.stage.camera.WorldToScreenPixels(place(i))
        if math.Abs(float64(p.X/fine-x)) > 1 || math.Abs(float64(p.Y/fine-y)) > 1 {
            t.Errorf("square %d is at %.0f, %.0f, but Tetra3D draws it at %.0f, %.0f", i, x, y, p.X/fine, p.Y/fine)
        }
    }
    if g.squareAt(5, Height/2) != -1 {
        t.Error("found a square outside the board")
    }
}

func TestLoad(t *testing.T) {
    g := New(sound.Silent())
    g.start(3)
    for _, want := range []int{1, 2, 3, 0, 1} {
        if g.load(); g.links != want {
            t.Errorf("loaded %d links, not %d", g.links, want)
        }
    }
    g.links = 0
    g.state.Charges[rules.Black] = 1
    for _, want := range []int{1, 0} {
        if g.load(); g.links != want {
            t.Errorf("loaded %d links of the last charge, not %d", g.links, want)
        }
    }
    g.state.Charges[rules.Black] = 0
    if g.load(); g.links != 0 {
        t.Error("loaded a link without a charge")
    }
}

func TestMenu(t *testing.T) {
    if choiceAt(Width/2, menuY+menuStep*2) != 2 || choiceAt(Width/2, 100) != -1 || choiceAt(20, menuY) != -1 {
        t.Error("the menu is somewhere else")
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
    g := New(sound.Silent())
    g.input() // the mouse has come to its place
    point := func(x, y float64) {
        g.pads = gamepads{}
        g.pads.point(x, y)
        g.input()
        g.pads = gamepads{}
    }
    point(0, 1)
    point(0, 1)
    if g.choice != 3 || !g.byPad {
        t.Errorf("choice %d, by a gamepad: %v", g.choice, g.byPad)
    }
    push(g, padA, 1)
    if g.scene != playing || !g.people {
        t.Fatal("A didn't start the game")
    }
    for range 60 * 20 {
        if g.mayChoose() {
            break
        }
        _ = g.Update()
    }
    push(g, padX, 1)
    if g.links != 1 {
        t.Errorf("X loaded %d links", g.links)
    }
    point(1, 0) // shows the cursor on 27
    point(0, -1)
    if g.cursor != 19 {
        t.Errorf("the cursor is at %d", g.cursor)
    }
    push(g, padA, 2) // still held
    if g.state != rules.Start() {
        t.Error("a held button put down a disc")
    }
    push(g, padA, 1)
    if g.state == rules.Start() {
        t.Error("A didn't put down a disc")
    }
    g.pads.ticks[padA] = 16
    if !g.hurry() {
        t.Error("holding A isn't a fast-forward")
    }
    push(g, padY, 1)
    push(g, padRB, 1)
    if !g.calm || !g.mute {
        t.Error("Y and RB didn't switch calm and music")
    }
    push(g, padStart, 1)
    if g.scene != title {
        t.Error("Start didn't go back to the title")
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
}
