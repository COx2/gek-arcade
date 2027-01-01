package game

import (
    "fmt"
    "math"
    "math/bits"
    "math/rand/v2"
    "strconv"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/vector"
    "github.com/solarlune/tetra3d"

    "yourgame/internal/rules"
)

// view is the camera man.
type view struct {
    yaw, pitch, far float64
    middle, target  tetra3d.Vector3
    close           float64 // stays near the target until this time
    corner          float64 // films a corner from below until this time
    at              tetra3d.Vector3
    spin            float64 // how far it still has to turn around the board
    shake           float64
}

func (v *view) kick(power float64) { v.shake = math.Min(1.3, math.Max(v.shake, power)) }

// ripple is a wave that runs through the board.
type ripple struct {
    at    tetra3d.Vector3
    start float64
    power float64
}

func (g *Game) ripple(at tetra3d.Vector3, power float64) {
    if len(g.ripples) > 12 {
        g.ripples = g.ripples[1:]
    }
    g.ripples = append(g.ripples, ripple{at, g.now, power})
}

// lift returns how far the ripples move a place up.
func (g *Game) lift(at tetra3d.Vector3) float32 {
    sum := 0.0
    for _, r := range g.ripples {
        d := math.Hypot(float64(at.X-r.at.X), float64(at.Z-r.at.Z))
        t := (g.now - r.start) - d*0.06
        if t > 0 && t < 2 {
            sum -= r.power * math.Exp(-d*0.22-t*4) * math.Sin(t*17)
        }
    }
    return float32(sum)
}

// word is a big text that slams onto the screen.
type word struct {
    text        string
    size        float64
    style       style
    x, y        float64
    start, life float64
    small       bool // flies up instead of slamming down
}

func (g *Game) say(text string, size float64, st style, y, life float64) {
    for i := range g.words { // one big word at a time in the same place
        if w := &g.words[i]; !w.small && math.Abs(w.y-y) < 110 && w.size > 60 && size > 60 {
            w.life = math.Min(w.life, g.real-w.start)
        }
    }
    g.words = append(g.words, word{text: text, size: size, style: st, x: Width / 2, y: y, start: g.real, life: life})
}

// hit shows the number of a combo where the disc is.
func (g *Game) hit(n int, at tetra3d.Vector3, side rules.Side) {
    if x, y, _, ok := g.stage.project(at); ok {
        st := ice
        if side == rules.White {
            st = gold
        }
        g.words = append(g.words, word{text: strconv.Itoa(n), size: 50 + 5*math.Min(float64(n), 10), style: st,
            x: float64(x), y: float64(y) - 30, start: g.real, life: 0.7, small: true})
    }
}

func (g *Game) flashes(r, gr, b, power float64) {
    for i, v := range [3]float64{r, gr, b} {
        g.flash[i] = math.Max(g.flash[i], v*power)
    }
}

// animate moves everything. step is the time on the timeline, and dt the real time.
func (g *Game) animate(step, dt float64) {
    // The heat follows the game: it starts warm and ends in overdrive
    goal := 0.12
    if g.scene == playing {
        discs := bits.OnesCount64(g.state.Board[0] | g.state.Board[1])
        goal = math.Max(0.25+0.65*float64(discs-4)/60, math.Min(1, g.heat))
        g.heat = math.Max(g.heat-0.01*dt, 0.25+0.65*float64(discs-4)/60)
    } else if g.scene != title {
        goal = 1
    }
    g.heatNow += (goal - g.heatNow) * 0.02
    g.sound.Set(g.heatNow, !g.mute)

    side := 0.0
    if g.scene == title {
        side = 0.5 + 0.5*math.Sin(g.real*0.5)
    } else if g.state.Turn == rules.White {
        side = 1
    }
    g.side += (side - g.side) * 0.05
    for i := range g.flash {
        g.flash[i] *= 0.88
    }
    g.zoom *= 0.91
    g.split *= 0.9
    g.glow.update(float32(step))
    g.stage.flash.SetEnergy(g.stage.flash.Energy() * 0.92)
    words := g.words[:0]
    for _, w := range g.words {
        if g.real < w.start+w.life+0.25 {
            words = append(words, w)
        }
    }
    g.words = words

    if g.scene == over && g.real > g.lastSpark+0.35 { // fireworks
        g.lastSpark = g.real
        a := rand.Float64() * 2 * math.Pi
        c := tetra3d.NewColor4FromHSV(rand.Float32(), 0.75, 1)
        at := vec(float32(9*math.Cos(a)), 3+rand.Float32()*8, float32(9*math.Sin(a)))
        g.glow.burst(at, 110, 8, 0.15, 1.5, 0.15, c, col(1, 1, 1))
        g.sound.Boom(0.15)
    }
    for i := range g.discs { // falling discs burn
        if d := g.discs[i]; d.motion == falling && g.now > d.start && step > 0 {
            at, _ := g.pose(i)
            for range 4 {
                g.glow.add(spark{at: at, speed: vec(rand.Float32()-0.5, 2+rand.Float32()*3, rand.Float32()-0.5), life: 0.45, size: 0.3,
                    color: [2]tetra3d.Color4{light(d.side), col(1, 0.45, 0.12)}[rand.IntN(2)]})
            }
        }
    }
    g.film(dt)
    g.arrange()
}

// film moves the camera.
func (g *Game) film(dt float64) {
    v := &g.view
    yaw, pitch, far, middle, speed := 0.13*math.Sin(g.real*0.31), 0.98, 11.6, vec(0, -0.3, 0.35), 0.06
    switch {
    case g.scene == title:
        yaw, pitch, far, middle = g.real*0.22, 0.42+0.1*math.Sin(g.real*0.4), 15, vec(0, 1.9, 0)
        if g.real < 3 {
            speed = 0.03
        }
    case g.scene == tally:
        h := g.towers()
        yaw, pitch, far, middle = 0.5*math.Sin(g.real*0.5), 0.26, 15+0.55*h, vec(0, float32(0.42*h), 0)
    case g.scene == over:
        h := g.towers()
        yaw, pitch, far, middle = 0.35*math.Sin(g.real*0.4), 0.2, 16+0.55*h, vec(0, float32(0.45*h), 0)
    case g.now < v.corner:
        // From outside and low, so that the disc falls into the picture
        yaw, pitch, far, middle = math.Atan2(float64(v.at.X), float64(v.at.Z)), 0.34, 8, v.at.Add(vec(0, 1.5, 0))
        if yaw > math.Pi/2 {
            yaw -= math.Pi
        } else if yaw < -math.Pi/2 {
            yaw += math.Pi
        }
        speed = 0.09
    case g.now < v.close:
        pitch, far, middle = 0.8, 8.6, v.target.Scale(0.55)
        speed = 0.1
    }
    // The shortest way around
    yaw = v.yaw + math.Remainder(yaw-v.yaw, 2*math.Pi)
    v.yaw += (yaw - v.yaw) * speed
    v.pitch += (pitch - v.pitch) * speed
    v.far += (far - v.far) * speed
    v.middle = v.middle.Add(middle.Sub(v.middle).Scale(float32(speed)))
    turn := v.spin * 0.045
    v.spin -= turn
    v.shake *= 0.9

    shake := v.shake * v.shake * 0.55
    if g.calm {
        shake *= 0.2
    }
    wobble := func(seed float64) float64 {
        return shake * (math.Sin(g.real*61+seed*7) + math.Sin(g.real*89+seed*13)) / 2
    }
    sin, cos := math.Sincos(v.yaw + v.spin)
    flat := v.far * math.Cos(v.pitch)
    from := v.middle.Add(vec(float32(flat*sin+wobble(1)), float32(v.far*math.Sin(v.pitch)+wobble(2)), float32(flat*cos+wobble(3))))
    g.stage.look(from, v.middle.Add(vec(float32(wobble(4)), float32(wobble(5)), 0)), wobble(6)*0.12)
}

// towers returns the height of the higher tower.
func (g *Game) towers() float64 {
    return float64(tower(rules.Black, max(g.state.Board.Count(rules.Black), g.state.Board.Count(rules.White))).Y)
}

func ease(t float64) float64 { return t * t * (3 - 2*t) }

// pose returns where a disc is and how it's turned.
func (g *Game) pose(square int) (tetra3d.Vector3, tetra3d.Matrix4) {
    d := &g.discs[square]
    at := place(square)
    at.Y += g.lift(at)
    face := 0.0 // the dark face is on top
    if d.side == rules.White {
        face = math.Pi
    }
    ax, az := float32(math.Cos(d.axis)), float32(math.Sin(d.axis))
    t := 1.0
    if d.end > d.start {
        t = math.Max(0, math.Min(1, (g.now-d.start)/(d.end-d.start)))
    }
    switch d.motion {
    case falling:
        at.Y += float32(17 * (1 - t*t))
        return at, tetra3d.NewMatrix4Rotate(ax, 0.2, az, float32((1-t)*d.spins*2*math.Pi)).Mult(tetra3d.NewMatrix4Rotate(1, 0, 0, float32(face)))
    case flipping:
        at.Y += float32((1.5 + 0.35*d.spins) * 4 * t * (1 - t))
        turn := face - math.Pi*(2*d.spins-1)*(1-ease(t))
        return at, tetra3d.NewMatrix4Rotate(ax, 0, az, float32(turn))
    case flying:
        p := float32(ease(t))
        at = d.from.Add(d.to.Sub(d.from).Scale(p))
        at.Y += float32(5 * 4 * t * (1 - t))
        return at, tetra3d.NewMatrix4Rotate(ax, 0, az, float32(face+(1-ease(t))*d.spins*2*math.Pi))
    case dying:
        s := float32(g.now - d.start)
        at = d.from.Add(d.to.Scale(s))
        at.Y -= 9 * s * s
        return at, tetra3d.NewMatrix4Rotate(ax, 0.3, az, float32(face)+s*float32(d.spins)*4)
    }
    return at, tetra3d.NewMatrix4Rotate(ax, 0, az, float32(face))
}

// arrange puts the models of the stage in their places.
func (g *Game) arrange() {
    s := g.stage
    phase, beat := g.sound.Beat()
    pulse := math.Exp(-phase*4) * (0.3 + 0.7*g.heatNow)
    var hover [64]float32
    for wave, hops := range g.planned() {
        for _, h := range hops {
            hover[h.To] = g.hover(wave)
        }
    }
    for i := range 64 {
        at := place(i)
        s.tiles[i].SetLocalPosition(at.X, -0.3+g.lift(at), at.Z)
        d := &g.discs[i]
        show := d.motion != gone && !(d.motion == falling && g.now < d.start) && !(d.motion == dying && g.now > d.start+4)
        s.discs[i].SetVisible(show, false)
        if show {
            p, turn := g.pose(i)
            p.Y += hover[i]
            s.discs[i].SetLocalPositionVec(p)
            s.discs[i].SetLocalRotation(turn)
        }
        may := g.mayChoose() && g.state.Moves()>>i&1 == 1
        s.gems[i].SetVisible(may, false)
        if may {
            size := float32(0.9 + 0.35*pulse)
            if i == g.cursor {
                size *= 1.6
            }
            s.gems[i].SetLocalPosition(at.X, 0.42+0.07*float32(math.Sin(g.real*4+float64(i))), at.Z)
            s.gems[i].SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, float32(g.real*3)))
            s.gems[i].SetLocalScale(size, size, size)
        }
    }
    s.slab.SetLocalPosition(0, -1.02, 0)
    s.frame.SetVisible(g.cursor >= 0 && g.mayChoose(), false)
    if g.cursor >= 0 {
        at := place(g.cursor)
        s.frame.SetLocalPosition(at.X, 0.05+g.lift(at), at.Z)
    }
    for i, p := range s.pillars { // they dance like the bars of an equalizer
        a := float64(i) / pillars * 2 * math.Pi
        sin, cos := math.Sincos(a + g.real*0.03)
        r := 9.3 + 0.7*float64(i%2)
        h := 0.8 + 1.1*math.Abs(math.Sin(float64(i*7+beat*3))) + pulse*3.2*math.Abs(math.Sin(float64(i*5+beat*11)))
        was := float64(p.LocalScale().Y)
        h = was + (h-was)*0.35
        p.SetLocalPosition(float32(r*cos), -3, float32(r*sin))
        p.SetLocalScale(1, float32(h), 1)
        p.SetLocalRotation(tetra3d.NewMatrix4Rotate(0, 1, 0, float32(-a-g.real*0.03)))
    }
    for i, p := range s.shards { // broken pieces float around the arena
        k := float64(i)
        a := k*2.399 + g.real*(0.05+0.12*g.heatNow)*(1+math.Mod(k, 3)*0.4)
        r := 7 + math.Mod(k*1.7, 9)
        y := -3.5 + math.Mod(k*2.3, 9) + 0.4*math.Sin(g.real+k)
        at := vec(float32(r*math.Cos(a)), float32(y), float32(r*math.Sin(a)))
        p.SetLocalPositionVec(at)
        p.SetVisible(at.DistanceTo(s.camera.LocalPosition()) > 4.5, false) // not right in front of the camera
        p.SetLocalRotation(tetra3d.NewMatrix4Rotate(1, float32(math.Mod(k, 2)), 0.5, float32(g.real*1.3+k)))
        size := float32(0.5 + math.Mod(k*0.37, 1.3) + 0.5*pulse)
        p.SetLocalScale(size, size, size)
    }
    tilt := 1.0
    if g.scene == tally || g.scene == over {
        tilt = 0.3 // the camera is farther away, and they shouldn't get in front of it
    }
    s.tilt += (tilt - s.tilt) * 0.05
    for i, h := range s.hoops {
        k := float64(i)
        speed := g.real * (0.15 + 0.5*g.heatNow)
        h.SetLocalPosition(0, -0.8, 0)
        h.SetVisible(g.now >= g.view.corner, false) // they would be in front of the camera
        h.SetLocalRotation(tetra3d.NewMatrix4Rotate(float32(math.Cos(k*2)), 0, float32(math.Sin(k*2)), float32(s.tilt*(0.22+0.2*k+0.1*math.Sin(g.real*0.5+k)))).
            Mult(tetra3d.NewMatrix4Rotate(0, 1, 0, float32(speed*(1-2*math.Mod(k, 2))))))
    }
}

// Draw draws the screen.
func (g *Game) Draw(screen *ebiten.Image) {
    e, picture := g.effects, g.effects.picture
    e.drawSky(g.real, g.heatNow, g.side)
    phase, _ := g.sound.Beat()
    pulse := float32(math.Exp(-phase*4) * (0.25 + 0.75*g.heatNow))
    // A burning heart under the board
    heart := mixed(col(0.45, 0.2, 1), col(1, 0.45, 0.12), float32(g.side))
    g.glow.dot(g.stage, vec(0, -3, 0), 9+2.5*pulse, heart, 0.35+0.35*pulse)
    g.glow.flush(picture)
    g.stage.draw(picture)

    if g.mayChoose() {
        for i := range 64 {
            if g.state.Moves()>>i&1 == 1 {
                at := place(i)
                g.glow.dot(g.stage, at.Add(vec(0, 0.4, 0)), 0.55+0.2*pulse, col(0.15, 0.9, 0.75), 0.45)
            }
        }
        g.plan()
    }
    g.glow.draw(picture, g.stage)
    bloom := float32(0.55 + 0.35*g.heatNow)
    if g.calm {
        bloom = 0.4
    }
    e.bloom(bloom)
    g.drawWords(picture, float64(pulse))

    flash, limit := [3]float32{}, 1.0
    zoom, split := g.zoom, 2+g.split+5*g.heatNow*float64(pulse)
    if g.calm {
        limit, zoom, split = 0.12, zoom*0.15, 1
    }
    for i := range flash {
        flash[i] = float32(math.Min(g.flash[i], 0.75) * limit)
    }
    e.finish(screen, split, zoom, g.real, flash, Width/2, Height/2)
}

// planned returns what the move you point at would do. It's empty while no chain is loaded.
func (g *Game) planned() [][]rules.Hop {
    if g.links == 0 || !g.mayChoose() || g.cursor < 0 || g.state.Moves()>>g.cursor&1 == 0 {
        return nil
    }
    return g.state.Hops(rules.Move{Square: g.cursor, Links: g.links})
}

// hover is how high the discs of a planned wave float, so that you see them in any light.
func (g *Game) hover(wave int) float32 {
    return 0.3 + 0.1*float32(wave) + 0.05*float32(math.Sin(g.real*7-float64(wave)))
}

// plan draws the way of the planned chain.
func (g *Game) plan() {
    height := map[int]float32{g.cursor: 0.3}
    for wave, hops := range g.planned() {
        c := light(g.state.Turn)
        if wave > 0 {
            c = chainLight
        }
        for _, h := range hops {
            height[h.To] = g.hover(wave) + 0.2
            from, to := place(h.From).Add(vec(0, height[h.From], 0)), place(h.To).Add(vec(0, height[h.To], 0))
            g.glow.line(g.stage, from, to, 0.3, c, 1.2)
            g.glow.line(g.stage, from, to, 0.1, col(1, 1, 1), 0.9)
            g.glow.dot(g.stage, to, 0.5, c, 1)
        }
    }
}

func mixed(a, b tetra3d.Color4, t float32) tetra3d.Color4 {
    return col(a.R+(b.R-a.R)*t, a.G+(b.G-a.G)*t, a.B+(b.B-a.B)*t)
}

func (g *Game) drawWords(dst *ebiten.Image, pulse float64) {
    l := g.letters
    switch g.scene {
    case title:
        in := math.Min(1, g.real*1.3)
        kick := 1 + 0.03*pulse
        l.stamp(dst, "REVERSI", 150, ice, Width/2-40-700*(1-ease(in)), 118, kick, -0.05, in)
        l.stamp(dst, "OVERDRIVE", 190, fire, Width/2+30+700*(1-ease(in)), 258, kick+0.02*pulse, -0.05, in)
        for i, c := range choices {
            st, scale := steel, 0.8
            if i == g.choice {
                st, scale = gold, 1.05+0.08*pulse
            }
            l.stamp(dst, c, 50, st, Width/2, float64(menuY+i*menuStep), scale, 0, 1)
        }
        hint := "Arrows + Enter or mouse     C: calm %s     M: music %s     F: full screen     X or right click: chain"
        if g.byPad {
            hint = "Stick or D-pad + A/Cross     Y/Triangle: calm %s     RB/R1: music %s     Back: full screen     X/Square: chain"
        }
        l.small(dst, fmt.Sprintf(hint, onOff(g.calm), onOff(!g.mute)), 17, Width/2, Height-36, 0.5, rgb(0xc8c0e0))
    case playing, tally, over:
        g.drawScore(dst, pulse)
    }
    for _, w := range g.words {
        t, rest := (g.real - w.start), w.start+w.life-g.real
        scale, alpha, turn, y := 1.0, 1.0, -0.06, w.y
        switch {
        case w.small:
            scale = 1 + 1.2*math.Exp(-t*16)
            y -= 70 * t
            turn = 0
        case t < 0.13: // it comes from the front and hits the glass
            p := t / 0.13
            scale, alpha = 4.5-3.5*p*p, p
        default:
            scale = 1 + 0.16*math.Exp(-(t-0.13)*9)*math.Cos((t-0.13)*38) + 0.03*t/w.life
        }
        if rest < 0 {
            alpha = 1 + rest/0.25
            scale *= 1 + (1-alpha)*0.8
        }
        fit := 1.0
        if width := float64(l.big(w.text, w.size, w.style).Bounds().Dx()); width > Width*0.94 {
            fit = Width * 0.94 / width
        }
        l.stamp(dst, w.text, w.size, w.style, w.x, y, scale*fit, turn, alpha)
    }
    if g.scene == over && math.Mod(g.real, 1) < 0.7 {
        hint := "ENTER: AGAIN     ESC: TITLE"
        if g.byPad {
            hint = "A/CROSS: AGAIN     START: TITLE"
        }
        l.stamp(dst, hint, 34, steel, Width/2, Height-60, 1, 0, 1)
    }
}

func onOff(b bool) string {
    if b {
        return "on"
    }
    return "off"
}

// drawScore draws the scores as a tug of war, and the gauge that fills up to overdrive.
func (g *Game) drawScore(dst *ebiten.Image, pulse float64) {
    l := g.letters
    black, white := g.score[rules.Black], g.score[rules.White]
    const left, right, top = 190.0, Width - 190.0, 34.0
    share := 0.5
    if black+white > 0 {
        share = float64(black) / float64(black+white)
    }
    middle := left + (right-left)*share
    bar := func(x, y, w, h float64, c tetra3d.Color4, a float32) {
        vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), c.MultiplyRGBA(a, a, a, a).ToNRGBA64(), true)
    }
    bar(left-4, top-4, right-left+8, 24, col(0.02, 0.01, 0.06), 0.8)
    bar(left, top, middle-left, 16, col(0.55, 0.25, 1), 1)
    bar(middle, top, right-middle, 16, col(1, 0.66, 0.15), 1)
    bar(middle-3, top-9, 6, 34, col(1, 1, 1), 1)
    size := func(s rules.Side) float64 {
        if g.scene == playing && g.state.Turn == s {
            return 1.05 + 0.1*pulse
        }
        return 0.85
    }
    l.stamp(dst, strconv.Itoa(black), 92, poison, 95, 62, size(rules.Black), 0, 1)
    l.stamp(dst, strconv.Itoa(white), 92, gold, Width-95, 62, size(rules.White), 0, 1)
    l.small(dst, g.name(rules.Black), 20, left, top+24, 0, rgb(0xd0b0ff))
    l.small(dst, g.name(rules.White), 20, right, top+24, 1, rgb(0xffd890))
    if g.scene != playing {
        return
    }
    // The charges for chains. Those that the next move may use are blinking
    for s, x := range [2]float64{left, right} {
        align, step := 0.0, 1.0
        if s == int(rules.White) {
            align, step = 1, -1
        }
        l.small(dst, "CHAIN", 16, x, top+50, align, rgb(0xa0ffc8))
        for i := range rules.Charges {
            c := chainLight
            switch {
            case i >= g.charges[s]:
                c = col(0.25, 0.25, 0.35)
            case g.mayChoose() && int(g.state.Turn) == s && i >= g.charges[s]-g.links:
                c = mixed(chainLight, col(1, 1, 1), float32(0.5+0.5*math.Sin(g.real*12)))
            }
            px := x + step*(64+float64(i)*30)
            if step < 0 {
                px -= 24
            }
            bar(px-2, top+52, 28, 14, col(0.02, 0.01, 0.06), 0.8)
            bar(px, top+54, 24, 10, c, 1)
        }
    }
    if g.mayChoose() && g.charges[g.state.Turn] > 0 {
        if g.links > 0 {
            l.stamp(dst, "CHAIN x"+strconv.Itoa(g.links), 54, linked, 180, Height-90, 1+0.08*pulse, -0.06, 1)
        }
        hint := "X or right click: chain"
        if g.byPad {
            hint = "X/Square: chain"
        }
        l.small(dst, hint, 17, 40, Height-40, 0, rgb(0xa0ffc8))
    }
    if g.combo > 1 {
        l.stamp(dst, fmt.Sprintf("%d COMBO", g.combo), 62, fire, Width-190, 190, 1+0.1*pulse, -0.08, 1)
    }
    status := g.name(g.state.Turn) + " TO MOVE"
    switch {
    case g.busy() || !g.human():
        status = ""
    case !g.people:
        status = "YOUR TURN"
    }
    if status != "" {
        l.stamp(dst, status, 30, steel, Width/2, top+40, 1, 0, 1)
    }
    if moves := g.state.Moves(); g.mayChoose() && g.cursor >= 0 && moves>>g.cursor&1 == 1 {
        if x, y, _, ok := g.stage.project(place(g.cursor)); ok {
            // One number for each wave: first the ordinary move, and then the links of the chain
            what, st := "", fire
            for link, hops := range g.state.Hops(rules.Move{Square: g.cursor, Links: g.links}) {
                if link > 0 {
                    what, st = what+" ", linked
                }
                what += "+" + strconv.Itoa(len(hops))
            }
            l.stamp(dst, what, 40, st, float64(x), float64(y)-58, 1+0.1*pulse, 0, 1)
        }
    }
    // The gauge
    const gw = 360.0
    x, y := (Width-gw)/2, Height-34.0
    bar(x-3, y-3, gw+6, 16, col(0.02, 0.01, 0.06), 0.8)
    bar(x, y, gw*g.heatNow, 10, mixed(col(0.2, 0.9, 1), col(1, 0.3, 0.1), float32(g.heatNow)), 1)
    l.small(dst, "OVERDRIVE "+strconv.Itoa(int(g.heatNow*100))+"%", 16, Width/2, y-24, 0.5, rgb(0xe8e0ff))
}
