package game

import (
    "fmt"
    "image/color"
    "math"

    "github.com/hajimehoshi/ebiten/v2"

    "yourgame/internal/rules"
)

// The display is a dark screen with thin lines. Its town has 8 houses with 8 windows each: every window is a square of
// the board, and every house is a column. The houses hop when the sequencer plays their column.

const (
    screenX, screenY = sideX, 60
    screenW, screenH = sideWidth, 288
    waterY           = screenY + 206
    lineY            = screenY + screenH - 36
    houseX           = screenX + 76
    houseW           = 33
)

var (
    night  = rgb(0x0f1519)
    dim    = rgb(0x4a5a64)
    lamp   = rgb(0xffd27a)
    plains = []color.RGBA{rgb(0xe3a63a), rgb(0xc8553d), rgb(0xe8c9a0), rgb(0x7fb0a2), rgb(0xd98a6a), rgb(0xe3a63a), rgb(0x9fb8c8), rgb(0xc8553d)}
    tall   = []float32{104, 118, 96, 112, 124, 100, 116, 94}
    skies  = [3][2]color.RGBA{ // morning and evening for each mood
        {rgb(0x24505f), rgb(0x3a2b45)},
        {rgb(0x2b3a44), rgb(0x141c2a)},
        {rgb(0x1c3550), rgb(0x0d1526)},
    }
)

func (g *Game) drawDisplay(screen *ebiten.Image, step int, loud float64) {
    c := g.view.clip(screenX, screenY, screenW, screenH)
    if g.tick < g.shownUntil {
        c.box(screenX, screenY, screenW, screenH, 9, night)
        g.drawKnobPage(c)
        return
    }
    day := float64(g.discs()-4) / 60
    type sky struct{ mood, discs int }
    g.sky.draw(screen, sky{g.set.Mood, g.discs()}, func(c canvas) { g.drawSky(c.clip(screenX, screenY, screenW, screenH), day) })
    g.drawWeather(c.clip(screenX, screenY, screenW, waterY-screenY), day)

    type town struct {
        board rules.Board
        step  int
        tick  int
    }
    now := town{g.state.Board, step, 0}
    if g.busy() {
        now.tick = g.tick
    } else if g.over {
        now.tick = g.tick / 4
    }
    g.town.draw(screen, now, func(c canvas) { g.drawTown(c, step) })
    g.drawWater(c, loud)

    type line struct {
        status       string
        board        rules.Board
        level        int
        wins, losses int
        side         int
    }
    g.line.draw(screen, line{g.status(), g.state.Board, g.set.Level, g.set.Wins, g.set.Losses, g.side}, g.drawLine)
    if !g.over {
        x := float32(screenX + 22)
        if g.state.Turn == rules.White {
            x = screenX + screenW - 22
        }
        c.arc(x, lineY+10, 11.5, float64(g.tick%90)/90, float64(g.tick%90)/90+0.7, 1.6, orange)
    }
}

// drawLine writes the scores and whose turn it is.
func (g *Game) drawLine(c canvas) {
    const y = lineY
    black, white := g.state.Board.Count(rules.Black), g.state.Board.Count(rules.White)
    c.arc(screenX+22, y+10, 7, 0, 1, 1.8, chalk)
    c.text(fmt.Sprintf("%02d", black), screenX+38, y, 20, 0, 2.6, chalk)
    c.dot(screenX+screenW-22, y+10, 8, chalk)
    c.text(fmt.Sprintf("%02d", white), screenX+screenW-38, y, 20, 1, 2.6, chalk)
    c.text(g.status(), screenX+screenW/2, y+4, 12, 0.5, 1.7, orange)
    if g.side != twoPlayers {
        c.text(fmt.Sprintf("won %d  lost %d", g.set.Wins, g.set.Losses), screenX+screenW-14, screenY+13, 7.5, 1, 1, alpha(chalk, 0.6))
    }
    c.text(knobs[0].names[g.set.Level], screenX+14, screenY+13, 7.5, 0, 1, alpha(chalk, 0.6))
}

// drawSky draws what stays the same until the next move.
func (g *Game) drawSky(c canvas, day float64) {
    c.box(screenX, screenY, screenW, screenH, 9, night)
    sky := skies[g.set.Mood]
    top := mix(sky[0], sky[1], day)
    const bands = 9
    for i := range bands {
        c.box(screenX, screenY+float32(i)*23, screenW, 23.5, 9*b2f(i == 0), mix(top, night, 1-float64(i+1)/(bands+2)))
    }
    // The sun crosses the sky once in a game, and the moon follows
    sin, cos := math.Sincos(math.Pi * (0.12 + 0.95*day))
    sx, sy := float32(screenX+screenW/2-190*cos), float32(float64(waterY)-155*sin)
    sun := mix(lamp, orange, day)
    if g.set.Mood == 1 {
        sun = mix(rgb(0xe6e2d6), sun, 0.3)
    }
    air := c.clip(screenX, screenY, screenW, waterY-screenY) // the sun sets behind the water
    air.dot(sx, sy, 21, alpha(sun, 0.18))
    air.dot(sx, sy, 15, sun)
    if day > 0.6 {
        y := float32(screenY + 30 + 90*(1-math.Min(1, (day-0.6)*4)))
        c.arc(screenX+70, y, 9, 0.05, 0.62, 2, alpha(chalk, (day-0.6)*4))
    }
}

// drawWeather draws what moves in the sky.
func (g *Game) drawWeather(c canvas, day float64) {
    // Stars come out as the game goes on. They twinkle in three groups, and each group is one path
    for group := range 3 {
        a := min(1, day*1.7-0.5) * (0.7 + 0.3*math.Sin(float64(g.tick+group*50)/22))
        if a <= 0 {
            continue
        }
        p := c.path()
        for i := group; i < 34 && float64(i)/34 < day; i += 3 {
            p.box(screenX+10+float32(i*97%397), screenY+28+float32(i*53%90), 1.8, 1.8, 0.9)
        }
        p.fill(alpha(chalk, a))
    }
    if g.set.Mood == 2 { // northern lights
        for i := range 5 {
            p := c.path()
            for j := range 22 {
                x := float32(screenX + j*20)
                y := float32(float64(screenY+44+i*7) + 13*math.Sin(float64(j)*0.42+float64(g.tick)/70+float64(i)*0.3) + 6*math.Sin(float64(j)*0.9-float64(g.tick)/45))
                if j == 0 {
                    p.move(x, y)
                } else {
                    p.line(x, y)
                }
            }
            p.stroke(5, alpha(mix(rgb(0x58e0a8), rgb(0x8a6be0), float64(i)/4), 0.10+0.16*day))
        }
    }
    if g.set.Mood == 1 { // rain
        p := c.path()
        for i := range 40 {
            x := float32((i*61 + g.tick) % screenW)
            y := float32((i*47 + g.tick*4) % 206)
            p.move(screenX+x, screenY+y).line(screenX+x-2, screenY+y+8)
        }
        p.stroke(0.8, alpha(chalk, 0.25))
    }
}

func (g *Game) drawTown(c canvas, step int) {
    line := rgb(0x8fa3ad)
    wall := rgb(0x1b262d)
    // Left: a brick tower on the water with three crowns on top
    c.path().move(screenX+18, waterY).line(screenX+18, waterY-122, screenX+22, waterY-128, screenX+44, waterY-128, screenX+48, waterY-122, screenX+48, waterY).close().fill(rgb(0x4a2420))
    c.line(1.4, rgb(0xc8553d), screenX+18, waterY, screenX+18, waterY-122, screenX+48, waterY-122, screenX+48, waterY)
    c.line(1.4, rgb(0x7fb0a2), screenX+23, waterY-122, screenX+25, waterY-140, screenX+41, waterY-140, screenX+43, waterY-122)
    c.line(1.4, rgb(0x7fb0a2), screenX+28, waterY-140, screenX+33, waterY-154, screenX+38, waterY-140)
    for i := range 3 {
        x := float32(screenX + 26 + i*7)
        c.line(1.2, lamp, x-2.4, waterY-161+float32(i%2*-4), x, waterY-158+float32(i%2*-4), x+2.4, waterY-161+float32(i%2*-4))
    }
    for i := range 5 {
        c.line(1.2, alpha(lamp, 0.5), screenX+33, waterY-20-float32(i)*20, screenX+33, waterY-26-float32(i)*20)
    }
    // Right: a church with an open iron spire
    c.path().move(screenX+356, waterY).line(screenX+356, waterY-62, screenX+366, waterY-72, screenX+402, waterY-72, screenX+402, waterY).close().fill(wall)
    c.line(1.4, line, screenX+356, waterY, screenX+356, waterY-62, screenX+366, waterY-72, screenX+402, waterY-72, screenX+402, waterY)
    c.line(1.4, line, screenX+370, waterY-72, screenX+370, waterY-96, screenX+392, waterY-96, screenX+392, waterY-72)
    c.line(1.4, line, screenX+370, waterY-96, screenX+381, waterY-172, screenX+392, waterY-96)
    for i := range 5 {
        w, y := 9.2-float32(i)*1.9, waterY-106-float32(i)*12
        c.line(0.9, line, screenX+381-w, y, screenX+381+w, y)
        c.line(0.9, line, screenX+381-w, y, screenX+381+w-1.9, y-12)
    }

    for column := range 8 {
        g.drawHouse(c, column, column == step)
    }
    c.line(1.6, line, screenX, waterY, screenX+screenW, waterY)
}

// drawHouse draws one of the 8 houses. Its windows are the squares of a column, two in a row from the top.
func (g *Game) drawHouse(c canvas, column int, sounding bool) {
    x, h, col := float32(houseX+column*houseW), tall[column], plains[column]
    top := float32(waterY) - h
    if sounding {
        top -= 4
    }
    const w = houseW
    wall := mix(col, night, 0.72)
    p := c.path().move(x, waterY).line(x, top)
    switch column % 4 {
    case 0: // steps
        p.line(x+5, top, x+5, top-7, x+11, top-7, x+11, top-14, x+w-11, top-14, x+w-11, top-7, x+w-5, top-7, x+w-5, top)
    case 1: // a point
        p.line(x+w/2, top-17)
    case 2: // a curve
        p.curve(x+5, top-2, x+7, top-9).curve(x+w/2, top-22, x+w-7, top-9).curve(x+w-5, top-2, x+w, top)
    case 3: // a flat roof with a chimney
        p.line(x+4, top-10, x+w-11, top-10, x+w-11, top-17, x+w-6, top-17, x+w-6, top-10, x+w-4, top-10)
    }
    p.line(x+w, top, x+w, waterY)
    p.fill(wall)
    p.stroke(1.4, col)
    lit, glowing, curtains, folds, empty := c.path(), c.path(), c.path(), c.path(), c.path()
    for row := range 8 {
        wx := x + 6.5 + float32(row%2)*12
        wy := top + 7 + float32(row/2)*(h-26)/4
        side, ok := g.state.Board.At(row*8 + column)
        if t := g.tick - g.flipAt[row*8+column]; t < flipTicks/2 {
            side = side.Other()
        }
        switch {
        case ok && side == rules.White: // the light is on
            glowing.box(wx-1.5, wy-1.5, 11, 15, 2)
            lit.box(wx, wy, 8, 12, 1)
        case ok: // the curtains are closed
            curtains.box(wx, wy, 8, 12, 1)
            folds.move(wx+4, wy).line(wx+4, wy+12)
        default:
            empty.box(wx, wy, 8, 12, 1)
        }
    }
    glow := 1.0
    if g.over {
        glow = 0.65 + 0.35*math.Sin(float64(g.tick+column*14)/9)
    }
    glowing.fill(alpha(lamp, 0.25*glow))
    lit.fill(alpha(lamp, glow))
    curtains.fill(col)
    folds.stroke(0.8, wall)
    empty.stroke(0.9, alpha(col, 0.45))
    c.box(x+w/2-3.5, waterY-11, 7, 11, 1, alpha(col, 0.55)) // the door
}

func (g *Game) drawWater(c canvas, loud float64) {
    c.box(screenX, waterY+1, screenW, 42, 0, rgb(0x122430))
    for i := range 5 {
        y := waterY + 7 + float32(i)*7.5
        p := c.path()
        for j := range 53 {
            x := float32(screenX + j*8)
            wave := (0.6 + 4*loud) * math.Sin(float64(j)*(0.5+0.06*float64(i))+float64(g.tick)/(18+float64(i)*3))
            if j == 0 {
                p.move(x, y+float32(wave))
            } else {
                p.line(x, y+float32(wave))
            }
        }
        p.stroke(1.1, alpha(rgb(0x5fa3bd), 0.65-0.1*float64(i)))
    }
    // A ferry between the islands
    t := float32(g.tick%2400) / 2400
    x := screenX - 60 + t*(screenW+120)
    y := float32(waterY) + 15 + float32(math.Sin(float64(g.tick)/25))
    c.path().move(x-27, y).line(x+27, y, x+21, y+8, x-21, y+8).close().fill(chalk)
    c.box(x-17, y-8, 30, 8, 1.5, chalk)
    c.box(x-9, y-14, 14, 6, 1.5, chalk)
    c.box(x+6, y-17, 5, 9, 1, orange)
    for i := range 5 {
        c.box(x-14+float32(i)*5.4, y-5.5, 3, 3, 0.5, sea)
    }
}

// drawKnobPage fills the display with the knob you are turning.
func (g *Game) drawKnobPage(c canvas) {
    k, x, y := knobs[g.shown], float32(screenX+screenW/2), float32(screenY+112)
    col := [4]color.RGBA{rgb(0x67b3d4), ochre, chalk, orange}[g.shown]
    v := *k.value(&g.set)
    t := float64(g.tick)
    switch g.shown {
    case 0:
        g.drawLevel(c, v, x, y, col)
    case 1: // a reel for the tempo
        for i := range 3 {
            r := float32(66 - i*20)
            a := t * float64(g.set.Tempo) / 60 / 60 / 4
            if i%2 == 1 {
                a = -a
            }
            c.arc(x, y, r, 0, 1, 1.4, alpha(col, 0.35))
            c.arc(x, y, r, a, a+0.3, 4, col)
        }
        beat := math.Pow(1-math.Mod(t*float64(g.set.Tempo)/3600, 1), 3)
        c.dot(x, y, 6+float32(8*beat), col)
    case 2:
        g.drawMood(c, v, x, y)
    case 3: // rings in the water for the volume
        for i := range 10 {
            a := 0.18
            if i < v {
                a = 1
            }
            c.arc(x, y+56, 12+float32(i)*12, -0.19, 0.19, 4, alpha(col, a))
        }
        c.dot(x, y+56, 4, col)
    }
    text := fmt.Sprint(v)
    if k.names != nil {
        text = k.names[v]
    }
    c.text(text, x, screenY+220, 24, 0.5, 3, col)
    c.text(k.label, x, screenY+260, 9, 0.5, 1.2, alpha(chalk, 0.6))
}

// drawLevel shows how hard it gets: a coffee break, a calm forest or a storm.
func (g *Game) drawLevel(c canvas, v int, x, y float32, col color.RGBA) {
    switch v {
    case 0:
        c.path().move(x-34, y-12).line(x-28, y+38).curve(x-26, y+46, x-16, y+46).line(x+16, y+46).curve(x+26, y+46, x+28, y+38).line(x+34, y-12).close().stroke(3, col)
        c.path().move(x+32, y).curve(x+58, y-2, x+52, y+16).curve(x+48, y+30, x+29, y+28).stroke(3, col)
        for i := range 3 {
            sx := x - 16 + float32(i)*16
            s := float32(6 * math.Sin(float64(g.tick)/16+float64(i)))
            c.path().move(sx, y-24).curve(sx+s, y-36, sx, y-46).curve(sx-s, y-56, sx, y-66).stroke(2.4, alpha(chalk, 0.7))
        }
    case 1:
        for i, size := range []float32{0.7, 1, 0.8} {
            tx := x - 62 + float32(i)*62
            for j := range 3 {
                w, ty := (16+float32(j)*9)*size, y+40-size*(96-float32(j)*26)
                c.path().move(tx, ty).line(tx+w, ty+34*size, tx-w, ty+34*size).close().stroke(2.8, col)
            }
            c.line(3, birch, tx, y+34, tx, y+50)
        }
    case 2:
        for i := range 4 {
            p := c.path()
            for j := range 60 {
                px := x - 150 + float32(j)*5
                f := float64(j)*0.24 + float64(g.tick)/9 + float64(i)*0.9
                py := y - 20 + float32(i)*16 + float32(24*math.Pow(math.Abs(math.Sin(f/2)), 0.6))
                if j == 0 {
                    p.move(px, py)
                } else {
                    p.line(px, py)
                }
            }
            p.stroke(2.8, alpha(col, 1-0.2*float64(i)))
        }
        if g.tick%50 < 9 {
            c.line(3, lamp, x+20, y-74, x+4, y-46, x+22, y-46, x+2, y-12)
        }
    }
}

func (g *Game) drawMood(c canvas, v int, x, y float32) {
    t := float64(g.tick)
    switch v {
    case 0: // a maypole with leaves and two rings
        green := rgb(0x7fb36a)
        c.line(4, green, x, y-66, x, y+62)
        c.line(4, green, x-46, y-30, x+46, y-30)
        for _, s := range []float32{-1, 1} {
            c.arc(x+s*40, y-10, 17, 0, 1, 5, green)
            for i := range 6 {
                sin, cos := math.Sincos(float64(i)/3*math.Pi + t/40)
                c.dot(x+s*40+17*float32(sin), y-10-17*float32(cos), 3, []color.RGBA{lamp, chalk, orange}[i%3])
            }
        }
        c.dot(x, y-70, 6, lamp)
    case 1: // an umbrella in the rain
        c.path().move(x-54, y).curve(x-50, y-52, x, y-54).curve(x+50, y-52, x+54, y).curve(x+36, y-12, x+18, y).curve(x, y-12, x-18, y).curve(x-36, y-12, x-54, y).close().fill(falu)
        c.path().move(x, y-6).line(x, y+44).curve(x, y+56, x+10, y+54).stroke(3, chalk)
        for i := range 26 {
            rx := float32(i*67%300) - 150
            ry := float32(math.Mod(float64(i*41)+t*3, 170)) - 90
            if rx > -56 && rx < 56 && ry > -58 {
                continue
            }
            c.line(1.6, alpha(rgb(0x9fb8c8), 0.7), x+rx, y+ry, x+rx, y+ry+10)
        }
    case 2: // northern lights over a mountain
        for i := range 24 {
            px := x - 115 + float32(i)*10
            top := y - 50 + float32(18*math.Sin(float64(i)*0.45+t/30))
            c.line(5, alpha(mix(rgb(0x58e0a8), rgb(0x8a6be0), float64(i)/24), 0.75), px, top, px, top+46+float32(8*math.Sin(float64(i)+t/20)))
        }
        c.path().move(x-120, y+62).line(x-60, y+14, x-34, y+36, x+14, y-2, x+52, y+36, x+78, y+20, x+120, y+62).close().fill(night)
        c.line(3, chalk, x-120, y+62, x-60, y+14, x-34, y+36, x+14, y-2, x+52, y+36, x+78, y+20, x+120, y+62)
    }
}
