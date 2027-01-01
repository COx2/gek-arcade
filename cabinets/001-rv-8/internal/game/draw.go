package game

import (
    "image/color"
    "math"

    "github.com/hajimehoshi/ebiten/v2"

    "yourgame/internal/rules"
)

var (
    fog     = rgb(0xc9d2d6) // the table, like the sky of a winter morning
    fogDeep = rgb(0xb9c5cb)
    shell   = rgb(0xe9e8e3) // the body
    light   = rgb(0xf7f6f2)
    groove  = rgb(0xd2d1cb)
    pad     = rgb(0xdfded8)
    shade   = rgb(0x1a2730)
    coal    = rgb(0x202326)
    grey    = rgb(0x8b8e8f)
    chalk   = rgb(0xfbfaf6)
    orange  = rgb(0xff5a1f)
    ochre   = rgb(0xe3a63a)
    sea     = rgb(0x3c7f9e)
    falu    = rgb(0x9c3b2e) // the red of wooden houses
    birch   = rgb(0xd9bd94)
)

// Draw draws the screen.
func (g *Game) Draw(screen *ebiten.Image) {
    g.view = fit(screen)
    step, loud := g.sound.Now()
    g.body.draw(screen, 0, func(c canvas) {
        c.dst.Fill(fog)
        drawBody(c)
    })

    g.drawControls(g.view)
    if loud > 0.01 { // a light that gets longer
        g.lines.begin(g.view).line(5, color.NRGBA(orange), sideX+128.5, 624.5, sideX+128.5+float32(max(0, 64*loud-5)), 624.5)
        g.lines.draw()
    }
    g.drawBoard(g.view, step)
    g.drawDisplay(screen, step, loud)
}

// down reports whether a key was pressed a moment ago.
func (g *Game) down(key int) bool { return g.pressedAt[key] > 0 && g.tick-g.pressedAt[key] < 8 }

// mayChoose reports whether a person can put down a disc now.
func (g *Game) mayChoose() bool { return g.human() && !g.busy() && !g.over }

// drawBody draws everything that doesn't move.
func drawBody(c canvas) {
    // A table with the light of a window on it
    c.path().move(-400, 760).line(520, -40, 900, -40, -20, 760).close().fill(alpha(light, 0.16))
    c.path().move(120, 760).line(1040, -40, 1130, -40, 210, 760).close().fill(alpha(light, 0.16))

    c.shadow(40, 52, 1120, 690, 30, 34, 0.55)
    c.box(36, 28, 1128, 704, 28, rgb(0xb4b3ad)) // the lower edge
    c.box(36, 24, 1128, 702, 28, light)
    c.box(38, 27, 1124, 698, 26, shell)
    // A strip of birch along the left edge
    c.box(38, 27, 22, 698, 26, birch)
    c.box(50, 27, 14, 698, 0, shell)
    for i := range 9 {
        y := float32(70 + i*72)
        c.path().move(41, y).curve(45, y+20, 42, y+46).stroke(0.7, alpha(falu, 0.25))
    }
    for _, at := range [][2]float32{{1142, 46}, {1142, 706}, {72, 46}, {72, 706}} {
        c.dot(at[0], at[1], 5, groove)
        c.line(1.2, grey, at[0]-2.4, at[1]-2.4, at[0]+2.4, at[1]+2.4)
    }

    c.text("rv-8", 88, 40, 13, 0, 2.2, coal)
    c.text("portable reversi", 141, 42, 9, 0, 1.1, grey)

    // The board: a sunken field with 64 pads
    c.box(boardX-9, boardY-9, 8*pitch+12, 8*pitch+12, 14, groove)
    c.box(boardX-7, boardY-6, 8*pitch+8, 8*pitch+7, 12, rgb(0xc4c3bd))
    for i := range 64 {
        x, y := padCorner(i)
        c.box(x, y+2, padSize, padSize, 9, rgb(0xa9a8a2))
        c.box(x, y, padSize, padSize-1, 9, light)
        c.box(x+1, y+1.5, padSize-2, padSize-3, 8, pad)
    }
    for i := range 8 {
        at := float32(i*pitch) + padSize/2
        c.text(string(rune('a'+i)), boardX+at, 74, 8, 0.5, 1.1, grey)
        c.text(string(rune('1'+i)), 662, boardY+at-4, 8, 0.5, 1.1, grey)
    }

    // The display
    c.box(sideX-8, 52, sideWidth+16, 304, 16, groove)
    c.box(sideX-6, 54, sideWidth+12, 301, 14, coal)

    // The knobs
    for i, k := range knobs {
        x := float32(knobX + i*knobPitch)
        for _, v := range k.marks() {
            sin, cos := math.Sincos(k.angle(v) * 2 * math.Pi)
            r := float32(knobRadius + 9)
            c.dot(x+r*float32(sin), knobY-r*float32(cos), 1.1, grey)
        }
        c.shadow(x-knobRadius+3, knobY-knobRadius+9, 2*knobRadius-6, 2*knobRadius-4, knobRadius, 7, 0.55)
        c.text(k.label, x, knobY+knobRadius+14, 8.5, 0.5, 1.1, grey)
    }

    // The speaker and the name
    for i := range 9 {
        for j := range 22 {
            if (i == 0 || i == 8) && (j == 0 || j == 21) {
                continue
            }
            c.dot(924+float32(j)*9.5, 616+float32(i)*9.5, 2.5, rgb(0x6f716f))
            c.dot(924+float32(j)*9.5, 616.7+float32(i)*9.5, 2, coal)
        }
    }
    c.text("rv-8", sideX+3, 622, 32, 0, 5, coal)
    c.text("stockholm", sideX+3, 676, 8.5, 0, 1.2, grey)
    c.text("59.33 n  18.07 e", sideX+88, 676, 8.5, 0, 1.2, grey)
    for i, col := range []color.RGBA{falu, ochre, sea, orange} {
        c.box(sideX+126+float32(i)*17, 640, 13, 13, 6.5, col)
    }
}

func padCorner(square int) (x, y float32) {
    return boardX + float32(square%8)*pitch, boardY + float32(square/8)*pitch
}

func (g *Game) drawBoard(c canvas, step int) {
    p := &g.parts
    // What is the same on every pad is painted around 0, 0, and then put on each of them
    for i := range p.lights {
        p.lights[i].make(c, -7, -7, 14, 14, 0, func(c canvas) {
            if i == 0 {
                c.dot(0, 0, 2.8, rgb(0xcfcec8))
                return
            }
            c.dot(0, 0, 6, alpha(orange, 0.25))
            c.dot(0, 0, 2.8, orange)
        })
    }
    p.move.make(c, -5, -5, 10, 10, 0, func(c canvas) { c.dot(0, 0, 4, orange) })
    p.last.make(c, -5, -5, 10, 10, 0, func(c canvas) { c.dot(0, 0, 3.4, orange) })
    p.ring.make(c, -30, -30, 60, 60, 0, func(c canvas) {
        c.path().box(-28, -28, 56, 56, 28).stroke(1.6, alpha(orange, 0.8))
    })
    for side := range p.discs {
        p.discs[side].make(c, -32, -32, 64, 64, 0, func(c canvas) {
            drawDisc(c.oval, 0, 0, 1, 1, rules.Side(side))
        })
    }

    for i := range 8 { // a light over each column of the sequencer
        light := &p.lights[0]
        if i == step {
            light = &p.lights[1]
        }
        light.stamp(c, boardX+float32(i*pitch)+padSize/2, 90, 1)
    }

    var moves uint64
    if g.mayChoose() {
        moves = g.state.Moves()
    }
    for i := range 64 {
        x, y := padCorner(i)
        mx, my := x+padSize/2, y+padSize/2
        side, ok := g.state.Board.At(i)
        pointed := i == g.hover && !g.keyboard || i == g.cursor && g.keyboard
        if has(moves, i) {
            if pointed {
                hover := &p.hover[g.state.Turn]
                hover.make(c, 0, 0, padSize, padSize, 0, func(c canvas) {
                    col := coal
                    if g.state.Turn == rules.White {
                        col = chalk
                    }
                    c.box(1, 1.5, padSize-2, padSize-3, 8, light)
                    c.dot(padSize/2, padSize/2, 25, alpha(col, 0.45))
                })
                hover.stamp(c, x, y, 1)
            }
            p.move.stamp(c, mx, my, 1)
        }
        if ok {
            if g.tick > max(g.dropAt[i]+dropTicks, g.flipAt[i]+flipTicks) {
                p.discs[side].stamp(c, mx, my, 1)
                if i == g.last {
                    p.last.stamp(c, mx, my, 1)
                }
            } else {
                g.disc(c, i, mx, my, side)
            }
            if i%8 == step {
                p.ring.stamp(c, mx, my, 1)
            }
        }
        if g.keyboard && i == g.cursor {
            p.cursor.make(c, 0, 0, padSize, padSize, 0, func(c canvas) {
                c.path().box(3, 3, padSize-6, padSize-7, 7).stroke(2, orange)
            })
            p.cursor.stamp(c, x, y, 1)
        }
    }
}

// disc draws a disc that may be landing or turning over.
func (g *Game) disc(c canvas, square int, x, y float32, side rules.Side) {
    size, squash := float32(1), float32(1)
    if t := g.tick - g.dropAt[square]; t < dropTicks {
        if t < 0 {
            return
        }
        size = 1 + 0.35*float32(1-float64(t)/dropTicks)
    }
    if t := g.tick - g.flipAt[square]; t < flipTicks {
        if t < flipTicks/2 {
            side = side.Other() // it still shows its old face
        }
        if t > 0 {
            squash = max(0.06, float32(math.Abs(math.Cos(math.Pi*float64(t)/flipTicks))))
            size = 1 + 0.12*float32(math.Sin(math.Pi*float64(t)/flipTicks))
        }
    }
    oval := func(x, y, rx, ry float32, col color.Color) { g.oval(c, x, y, rx, ry, col) }
    drawDisc(oval, x, y, size, squash, side)
    if square == g.last {
        oval(x, y, 3.4*squash, 3.4, orange)
    }
}

// drawDisc draws a disc with the given way to draw an ellipse.
func drawDisc(oval func(x, y, rx, ry float32, col color.Color), x, y, size, squash float32, side rules.Side) {
    const r = 25
    rx, ry := r*size*squash, r*size
    lift := 2 + 12*(size-1)
    oval(x+lift*0.4, y+lift+1.5, rx+1.5, ry+1.5, alpha(shade, 0.18))
    oval(x, y+lift, rx, ry, alpha(shade, 0.35))
    edge, face, top := rgb(0x0f1112), rgb(0x2b2f32), rgb(0x24272a)
    if side == rules.White {
        edge, face, top = rgb(0xbdbcb6), chalk, rgb(0xf3f2ed)
    }
    oval(x, y+1.5, rx, ry, edge)
    oval(x, y-0.5, rx, ry, face)
    oval(x, y, rx*0.72, ry*0.72, top)
}

func (g *Game) drawControls(c canvas) {
    colors := [4]color.RGBA{sea, ochre, rgb(0xa9adaa), orange}
    for i := range knobs {
        x := float32(knobX + i*knobPitch)
        g.parts.knobs[i].draw(c, x-knobRadius-1, knobY-knobRadius-1, 2*knobRadius+2, 2*knobRadius+5, 0, func(c canvas) {
            col := colors[i]
            c.dot(x, knobY+2, knobRadius, mix(col, shade, 0.45))
            c.dot(x, knobY, knobRadius, mix(col, light, 0.3))
            c.dot(x, knobY+0.8, knobRadius-1, col)
            c.dot(x, knobY, knobRadius-9, mix(col, light, 0.16))
        })
        sin, cos := math.Sincos(g.knobAngle[i] * 2 * math.Pi)
        s, k := float32(sin), float32(cos)
        g.lines.begin(c).line(3.4, color.NRGBA(chalk), x+s*13, knobY-k*13, x+s*27, knobY-k*27)
        g.lines.draw()
    }

    for i := range g.parts.keys {
        x, y := float32(keyX+float64(i)*keyPitch), float32(keyY)
        var look any = 0
        switch i {
        case keySide:
            look = g.set.Side
        case keyLoop:
            look = g.set.Loop
        }
        for s := range 2 { // up and down
            key := &g.parts.keys[i][s]
            key.make(c, x-4, y-4, keyWidth+8, keyHigh+10, look, func(c canvas) { g.drawKey(c, i, x, y, s == 1) })
            if g.down(i) == (s == 1) {
                key.stamp(c, 0, 0, 1)
            }
        }
    }
}

func (g *Game) drawKey(c canvas, key int, x, y float32, pressed bool) {
    label := [5]string{"new", "undo", "", "loop", "full"}[key]
    if key == keySide {
        label = []string{"black", "white", "both"}[g.set.Side]
    }
    down := float32(0)
    if pressed {
        down = 3
    }
    c.box(x-3, y-3, keyWidth+6, keyHigh+8, 12, rgb(0xc4c3bd))
    c.box(x, y+4, keyWidth, keyHigh-2, 10, rgb(0xa09f99))
    face, ink := light, coal
    if key == keyNew {
        face, ink = orange, chalk
    }
    c.box(x, y+down, keyWidth, keyHigh-3, 10, mix(face, light, 0.35))
    c.box(x+1, y+down+1.5, keyWidth-2, keyHigh-5, 9, face)
    g.keySign(c, key, x+keyWidth/2, y+down+22, ink)
    c.text(label, x+keyWidth/2, y+down+43, 7.5, 0.5, 1.1, mix(ink, face, 0.25))
    if key == keyLoop && g.set.Loop {
        c.dot(x+keyWidth-10, y+10, 2.8, orange)
    }
}

// keySign draws the picture on a key.
func (g *Game) keySign(c canvas, key int, x, y float32, col color.RGBA) {
    switch key {
    case keyNew:
        c.line(2.4, col, x-8, y, x+8, y)
        c.line(2.4, col, x, y-8, x, y+8)
    case keyUndo:
        c.path().move(x-8, y-3).line(x+3, y-3).curve(x+9, y-3, x+9, y+2).curve(x+9, y+8, x+3, y+8).line(x-3, y+8).stroke(2.2, col)
        c.line(2.2, col, x-4, y-8, x-9, y-3, x-4, y+2)
    case keySide:
        if g.set.Side != playWhite {
            c.dot(x-5*b2f(g.set.Side == twoPlayers), y, 8, col)
        }
        if g.set.Side != playBlack {
            x += 5 * b2f(g.set.Side == twoPlayers)
            c.dot(x, y, 8, light)
            c.arc(x, y, 7.4, 0, 1, 1.6, col)
        }
    case keyLoop:
        c.path().box(x-11, y-6, 22, 12, 6).stroke(2.2, col)
        c.path().move(x-3, y-10).line(x+2, y-6, x-3, y-2).stroke(2.2, col)
    case keyFull:
        for _, s := range [][2]float32{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
            c.line(2.2, col, x+s[0]*3, y+s[1]*8, x+s[0]*9, y+s[1]*8, x+s[0]*9, y+s[1]*3)
        }
    }
}

func b2f(b bool) float32 {
    if b {
        return 1
    }
    return 0
}
