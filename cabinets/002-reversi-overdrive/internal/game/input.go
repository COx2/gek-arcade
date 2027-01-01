package game

import (
    "math"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/inpututil"

    "yourgame/internal/rules"
)

const (
    menuY    = 468 // the middle of the first line of the menu
    menuStep = 54
)

func (g *Game) confirmed() bool {
    return inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) || g.pads.hit(padA)
}

func clicked() bool { return inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) }

// hurry is true while you hold a button, to make the show faster.
func (g *Game) hurry() bool {
    return inpututil.MouseButtonPressDuration(ebiten.MouseButtonLeft) > 15 || inpututil.KeyPressDuration(ebiten.KeySpace) > 15 ||
        inpututil.KeyPressDuration(ebiten.KeyEnter) > 15 || g.pads.ticks[padA] > 15
}

// held is true when the key goes down, and again and again while it stays down.
func held(key ebiten.Key) bool { return repeats(inpututil.KeyPressDuration(key)) }

// repeats says in which ticks something that is held down counts.
func repeats(ticks int) bool { return ticks == 1 || ticks >= 20 && ticks%5 == 0 }

func (g *Game) input() {
    x, y := ebiten.CursorPosition()
    moved := x != g.mx || y != g.my
    g.mx, g.my = x, y
    if g.pads.used() {
        g.byPad = true
    } else if moved || clicked() || len(inpututil.AppendJustPressedKeys(nil)) > 0 {
        g.byPad = false
    }

    switch {
    case inpututil.IsKeyJustPressed(ebiten.KeyF) || g.pads.hit(padBack):
        ebiten.SetFullscreen(!ebiten.IsFullscreen())
    case inpututil.IsKeyJustPressed(ebiten.KeyC) || g.pads.hit(padY):
        g.calm = !g.calm
        g.sound.Click(false)
    case inpututil.IsKeyJustPressed(ebiten.KeyM) || g.pads.hit(padRB):
        g.mute = !g.mute
    case (inpututil.IsKeyJustPressed(ebiten.KeyEscape) || g.pads.hit(padStart)) && g.scene != title:
        g.show()
        return
    }

    step := g.pads.step()
    switch g.scene {
    case title:
        was := g.choice
        if held(ebiten.KeyArrowDown) || step == 8 {
            g.choice = (g.choice + 1) % len(choices)
        }
        if held(ebiten.KeyArrowUp) || step == -8 {
            g.choice = (g.choice + len(choices) - 1) % len(choices)
        }
        line := choiceAt(x, y)
        if line >= 0 && moved {
            g.choice = line
        }
        if g.choice != was {
            g.sound.Click(false)
        }
        if g.confirmed() || g.pads.hit(padStart) || clicked() && line >= 0 {
            g.start(g.choice)
        }
    case playing:
        if !g.mayChoose() {
            return
        }
        was := g.cursor
        if moved || clicked() {
            g.cursor = g.squareAt(float32(x), float32(y))
        }
        for key, d := range map[ebiten.Key]int{
            ebiten.KeyArrowLeft: -1, ebiten.KeyArrowRight: 1, ebiten.KeyArrowUp: -8, ebiten.KeyArrowDown: 8,
        } {
            if held(key) {
                g.step(d)
            }
        }
        if step != 0 {
            g.step(step)
        }
        if g.cursor != was && g.cursor >= 0 {
            g.sound.Click(false)
        }
        if g.cursor >= 0 && (clicked() || g.confirmed()) {
            g.choose(g.cursor)
        } else if inpututil.IsKeyJustPressed(ebiten.KeyX) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || g.pads.hit(padX) {
            g.load()
        }
    case over:
        if g.confirmed() || clicked() {
            g.start(g.choice)
        }
    }
}

// step moves the cursor. The first step only shows it.
func (g *Game) step(d int) {
    if g.cursor < 0 {
        g.cursor = 27
    } else if to := g.cursor + d; to >= 0 && to < 64 && (abs(d) == 8 || to/8 == g.cursor/8) {
        g.cursor = to
    }
}

// choose plays on a square if it's allowed.
func (g *Game) choose(square int) {
    if g.state.Moves()>>square&1 == 0 {
        g.sound.Click(true)
        g.view.kick(0.15)
        return
    }
    g.play(rules.Move{Square: square, Links: g.links})
}

// load makes the chain of the next move one link longer. After the last charge, it starts again without a chain.
func (g *Game) load() {
    left := g.state.Charges[g.state.Turn]
    if left == 0 {
        g.sound.Click(true)
        return
    }
    g.links = (g.links + 1) % (left + 1)
    if g.links == 0 {
        g.sound.Click(false)
        return
    }
    g.sound.Hit(g.links*2, 0)
    g.view.kick(0.1 * float64(g.links))
}

func choiceAt(x, y int) int {
    line := int(math.Round(float64(y-menuY) / menuStep))
    if line < 0 || line >= len(choices) || abs(x-Width/2) > 190 {
        return -1
    }
    return line
}

// squareAt finds the square at a place on the screen: the one whose middle is the nearest.
func (g *Game) squareAt(x, y float32) int {
    best, nearest := -1, float32(math.MaxFloat32)
    for i := range 64 {
        sx, sy, size, ok := g.stage.project(place(i))
        d := (sx-x)*(sx-x) + (sy-y)*(sy-y)
        if ok && d < nearest && d < size*size*0.5 {
            best, nearest = i, d
        }
    }
    return best
}
