// Package game takes care of the screen, the input and the show. The rules are in internal/rules.
//
// Every move is a small action film: the disc falls from the sky, lightning jumps to the discs that turn over, and the
// camera doesn't know where to look first. The state of the game changes at once, and the show follows on a timeline.
package game

import (
    "math"
    "math/bits"
    "math/rand/v2"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/solarlune/tetra3d"

    "yourgame/internal/rules"
    "yourgame/internal/sound"
)

// Width and Height are the size the game is drawn at. It's scaled to fit the window.
const (
    Width  = 1280
    Height = 720
)

type scene int

const (
    title scene = iota
    playing
    tally // the discs fly into two towers and are counted
    over
)

// choices are the lines of the menu. The first three are levels of the computer.
var choices = []string{"EASY", "NORMAL", "HARD", "2 PLAYERS"}

// motion is what a disc is doing.
type motion int

const (
    gone motion = iota
    resting
    falling
    flipping
    flying // to its tower
    dying  // thrown away by an explosion
)

// disc is the picture of a disc. Its side is the one it has after the motion.
type disc struct {
    side       rules.Side
    motion     motion
    start, end float64 // seconds on the timeline
    from, to   tetra3d.Vector3
    spins      float64
    axis       float64 // the direction it turns to
}

// event is something that happens at a time on the timeline.
type event struct {
    at float64
    do func()
}

// Game implements ebiten.Game.
type Game struct {
    sound   *sound.Synth
    stage   *stage
    glow    *glow
    effects *screenEffects
    letters *letters
    rnd     *rand.Rand

    scene  scene
    choice int
    calm   bool // fewer flashes and less shaking
    mute   bool // no music

    state  rules.State
    people bool // two people play. Otherwise, a person plays black
    level  rules.Level
    answer chan rules.Move
    discs  [64]disc
    cursor int // the square you point at, or -1
    links  int // the longest chain that the next move may set off
    mx, my int
    pads   gamepads
    byPad  bool // the last input came from a gamepad, so the hints name its buttons

    now    float64 // seconds on the timeline, which can stop or go slowly
    real   float64 // seconds since the start
    events []event
    freeze float64 // seconds of standstill
    slow   float64 // the speed after an impact, which goes back to 1

    heat, heatNow float64 // how wild everything is, from 0 to 1
    combo         int
    score         [2]int // what the show has counted so far
    charges       [2]int // the charges that the show has not used yet
    view          view
    words         []word
    ripples       []ripple
    flash         [3]float64
    zoom, split   float64
    side          float64 // the color of the sky, from black to white
    lastSpark     float64
}

// New makes a game that plays on the synthesizer.
func New(synth *sound.Synth) *Game {
    g := &Game{
        sound: synth, stage: newStage(), glow: newGlow(), effects: newScreenEffects(), letters: newLetters(),
        rnd: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), choice: 1, cursor: -1, slow: 1,
    }
    g.view = view{yaw: 2.5, pitch: 0.2, far: 30}
    g.show()
    return g
}

// show sets up the title, with a pattern of discs on the board.
func (g *Game) show() {
    g.reset(title)
    for i := range 64 {
        x, y := i%8, i/8
        if (x+y)%2 == 0 || x == y {
            g.discs[i] = disc{side: rules.Side((x / 2) % 2), motion: falling, start: g.now + 0.2 + float64(x+y)*0.06, end: g.now + 0.8 + float64(x+y)*0.06}
        }
    }
    g.at(0.9, func() { g.impact(vec(0, 0.4, 0), 0.8) })
}

func (g *Game) reset(s scene) {
    g.scene, g.events, g.words, g.answer = s, nil, nil, nil
    g.discs, g.combo, g.heat = [64]disc{}, 0, 0.1
    g.freeze, g.slow, g.cursor, g.links = 0, 1, -1, 0
}

// start begins a game.
func (g *Game) start(choice int) {
    g.reset(playing)
    g.choice, g.people, g.level = choice, choice == 3, rules.Level(min(choice, 2))
    g.state, g.score = rules.Start(), [2]int{2, 2}
    g.charges = g.state.Charges
    g.sound.Crash(1)
    n := 0
    for i := range 64 {
        if side, ok := g.state.Board.At(i); ok {
            at := 0.35 + float64(n)*0.16
            g.discs[i] = disc{side: side, motion: falling, start: g.now + at, end: g.now + at + 0.4}
            g.at(at+0.4, func() { g.impact(place(i), 0.35) })
            n++
        }
    }
    g.say("READY?", 110, steel, Height*0.4, 0.9)
    g.at(1.2, func() {
        g.say("FLIP IT!!", 150, fire, Height*0.4, 0.8)
        g.sound.Crash(1)
        g.flashes(1, 0.8, 0.5, 0.7)
    })
}

// at plans something for later.
func (g *Game) at(after float64, do func()) { g.events = append(g.events, event{g.now + after, do}) }

// busy reports whether the show is still going on.
func (g *Game) busy() bool { return len(g.events) > 0 }

func (g *Game) human() bool { return g.people || g.state.Turn == rules.Black }

// mayChoose reports whether a person can put down a disc now.
func (g *Game) mayChoose() bool { return g.scene == playing && !g.busy() && g.human() }

// Layout returns the size of the screen.
func (g *Game) Layout(int, int) (int, int) { return Width, Height }

// Update is called 60 times a second.
func (g *Game) Update() error {
    const dt = 1.0 / 60
    g.real += dt
    g.sound.Tick()
    g.pads.read()
    g.input()

    // The timeline: an impact stops it for a moment, and then it goes on slowly
    step := dt * g.slow
    if g.freeze > 0 {
        g.freeze -= dt
        step = 0
    }
    g.slow += (1 - g.slow) * 0.05
    if g.busy() && g.scene != title && g.hurry() {
        step *= 3
    }
    g.now += step
    for i := 0; i < len(g.events); {
        if e := g.events[i]; e.at <= g.now {
            g.events = append(g.events[:i], g.events[i+1:]...)
            e.do()
            i = 0 // it may have changed the list
            continue
        }
        i++
    }
    if g.scene == playing && !g.busy() {
        g.turn()
    }
    g.animate(step, dt)
    return nil
}

// turn decides what happens when the board has come to rest.
func (g *Game) turn() {
    switch {
    case g.state.Over():
        g.finish()
    case g.state.Moves() == 0:
        name := g.name(g.state.Turn)
        g.say("PASS!!", 170, poison, Height*0.42, 1.1)
        g.say(name+" CAN'T MOVE", 46, steel, Height*0.6, 1.1)
        g.sound.Boom(0.5)
        g.view.kick(0.5)
        g.at(1.3, func() { g.state = g.state.Pass() })
    case !g.human():
        if g.answer == nil {
            g.answer = make(chan rules.Move, 1)
            answer, state, level := g.answer, g.state, g.level
            rnd := rand.New(rand.NewPCG(g.rnd.Uint64(), g.rnd.Uint64()))
            go func() { answer <- rules.Choose(state, level, rnd) }()
            g.at(0.45, func() {}) // the computer needs a moment, too
            return
        }
        select {
        case m := <-g.answer:
            g.answer = nil
            g.play(m)
        default:
        }
    }
}

func (g *Game) name(s rules.Side) string {
    switch {
    case g.people && s == rules.Black:
        return "BLACK"
    case g.people:
        return "WHITE"
    case s == rules.Black:
        return "YOU"
    }
    return "CPU"
}

// place is where a disc lies on a square.
func place(square int) tetra3d.Vector3 {
    return vec(float32(square%8)-3.5, discHeight/2+0.01, float32(square/8)-3.5)
}

// play puts a disc on a square and plans the show for it.
func (g *Game) play(m rules.Move) {
    side, square := g.state.Turn, m.Square
    waves := g.state.Hops(m)
    g.state = g.state.Play(m)
    g.cursor, g.links = -1, 0
    corner := square == 0 || square == 7 || square == 56 || square == 63
    at := place(square)
    color := light(side)

    // It falls
    fall := 0.42
    if corner {
        fall = 1.1
        g.say("DANGER", 90, fire, Height*0.2, 1)
        g.view.corner = g.now + fall + 1.2
        g.view.at = at
    }
    g.discs[square] = disc{side: side, motion: falling, start: g.now, end: g.now + fall, spins: 2 + g.rnd.Float64()*2, axis: g.rnd.Float64() * 7}
    g.sound.Fall(fall)
    g.view.target = at
    g.view.close = g.now + fall + 0.35
    power := 0.45 + 0.4*g.heat
    if corner {
        power = 1.5
    }
    g.at(fall, func() {
        g.score[side]++
        g.impact(at, power)
        if corner {
            g.glow.bolts = append(g.glow.bolts, bolt{from: at, to: at.Add(vec(0, 14, 0)), life: 1.4, width: 1.5, color: color, straight: true})
            g.say("CORNER CRUSH!!!", 130, fire, Height*0.3, 1.3)
            g.sound.Crash(1)
            g.view.spin += 2 * math.Pi
        }
    })

    // Lightning jumps to the others, the nearest first. Then it jumps on from there, once for each link of the chain
    n, next := 0, fall+0.12
    for link, hops := range waves {
        if link > 0 {
            g.at(next, func() { g.chain(link, hops, side) })
            next += 0.4
        }
        gap := math.Min(0.15, 1.3/float64(len(hops))) // many discs go faster
        for i, h := range hops {
            g.at(next+float64(i)*gap, func() { g.turnOver(h, n+i, side) })
        }
        n += len(hops)
        next += float64(len(hops)-1)*gap + turning
    }
    g.at(next+0.06, func() { g.praise(n, side) })
    g.at(next+0.5, func() { g.combo = 0 })
}

const turning = 0.5 // seconds a disc needs to turn over

// turnOver sends lightning to a disc, the nth one of the combo.
func (g *Game) turnOver(h rules.Hop, nth int, side rules.Side) {
    at, to, color := place(h.From), place(h.To), light(side)
    pan := float64(h.To%8)/3.5 - 1
    axis := math.Atan2(float64(to.Z-at.Z), float64(to.X-at.X)) + math.Pi/2
    g.discs[h.To] = disc{side: side, motion: flipping, start: g.now, end: g.now + turning, spins: float64(1 + min(nth/3, 5)), axis: axis}
    g.glow.bolts = append(g.glow.bolts, bolt{from: at, to: to, life: 0.28, width: 0.16, color: color})
    g.sound.Zap(pan * 0.8)
    g.at(turning, func() {
        wild := math.Min(float64(nth), 18)
        g.combo = nth + 1
        g.score[side]++
        g.score[side.Other()]--
        g.discs[h.To].motion = resting
        g.glow.burst(to, 26, 4.5, 0.7, 0.7, 0.10, color, col(1, 1, 1))
        g.glow.waves = append(g.glow.waves, wave{at: to, life: 0.45, reach: 1.3, color: color})
        g.ripple(to, 0.10+0.012*wild)
        g.view.kick(0.10 + 0.02*wild)
        g.sound.Hit(nth, pan*0.7)
        g.hit(nth+1, to, side)
    })
}

// chain announces a link of a chain, and loads the discs that it starts from.
func (g *Game) chain(link int, hops []rules.Hop, side rules.Side) {
    g.charges[side]--
    what := [rules.Charges]string{"CHAIN!", "DOUBLE CHAIN!!", "TRIPLE CHAIN!!!"}[link-1]
    g.say(what, 120+20*float64(link), linked, Height*0.3, 0.8)
    power := float64(link) / rules.Charges
    g.heat = math.Min(1, g.heat+0.1)
    g.sound.Crash(power)
    g.sound.Boom(0.4 + 0.4*power)
    g.flashes(0.4, 1, 0.7, 0.35*power)
    g.view.kick(0.3 + 0.4*power)
    g.zoom = math.Max(g.zoom, 0.2*power)
    g.split = math.Max(g.split, 20*power)
    if link == rules.Charges {
        g.slow = 0.3
        g.view.spin += 2 * math.Pi
    }
    loaded := map[int]bool{}
    for _, h := range hops {
        if !loaded[h.From] {
            loaded[h.From] = true
            at := place(h.From)
            g.glow.burst(at, 40, 5, 1, 0.8, 0.12, chainLight, col(1, 1, 1))
            g.glow.bolts = append(g.glow.bolts, bolt{from: at, to: at.Add(vec(0, 5, 0)), life: 0.7, width: 0.6, color: chainLight, straight: true})
        }
    }
}

// chainLight is the color of everything that has to do with chains.
var chainLight = col(0.3, 1, 0.55)

// praise comments on the number of discs, as loudly as possible.
func (g *Game) praise(n int, side rules.Side) {
    st := ice
    if side == rules.White {
        st = gold
    }
    what, size := "", 0.0
    switch {
    case n >= 10:
        what, size, st = "OVERKILL!!!!", 190, fire
    case n >= 7:
        what, size, st = "INSANE!!!", 170, fire
    case n >= 5:
        what, size = "AWESOME!!", 145
    case n >= 3:
        what, size = "GREAT!", 115
    default:
        return
    }
    power := math.Min(1, float64(n)/9)
    g.say(what, size, st, Height*0.36, 0.95)
    g.heat = math.Min(1, g.heat+0.12*power)
    g.sound.Crash(power)
    g.flashes(0.9, 0.7, 0.5, 0.5*power)
    g.view.kick(0.4 * power)
    g.zoom = math.Max(g.zoom, 0.25*power)
    for range int(3 * power) {
        at := vec(rand.Float32()*9-4.5, 2+rand.Float32()*3, rand.Float32()*9-4.5)
        g.glow.burst(at, 90, 7, 0.1, 1.2, 0.12, light(side), col(1, 0.9, 0.6), col(0.4, 0.9, 1))
    }
}

// impact is what happens where a disc hits the board.
func (g *Game) impact(at tetra3d.Vector3, power float64) {
    for i := range 64 {
        if g.discs[i].motion == falling && g.discs[i].end <= g.now+0.001 {
            g.discs[i].motion = resting
        }
    }
    p := float32(power)
    g.sound.Boom(math.Min(1, power))
    g.glow.burst(at, int(150*p)+20, 5+5*p, 0.9, 1.1, 0.13, col(1, 0.75, 0.3), col(1, 0.4, 0.15), col(0.8, 0.5, 1))
    for i := range 1 + int(2*p) {
        g.glow.waves = append(g.glow.waves, wave{at: at.Add(vec(0, 0.1+0.25*float32(i), 0)), life: 0.7 + 0.25*float32(i), reach: 3 + 4*p, color: col(1, 0.8, 0.5)})
    }
    g.ripple(at, 0.30*power)
    g.view.kick(0.75 * power)
    g.freeze = math.Max(g.freeze, 0.05+0.05*power)
    if power > 1 {
        g.slow = 0.25
    }
    g.flashes(1, 0.85, 0.6, 0.30*power)
    g.zoom = math.Max(g.zoom, 0.16*power)
    g.split = math.Max(g.split, 26*power)
    g.stage.flash.SetLocalPositionVec(at.Add(vec(0, 1.2, 0)))
    g.stage.flash.SetEnergy(4 * p)
}

// light is the color of the light around a side.
func light(s rules.Side) tetra3d.Color4 {
    if s == rules.White {
        return col(1, 0.62, 0.15)
    }
    return col(0.5, 0.25, 1)
}

// finish sends all discs to two towers and counts them one by one.
func (g *Game) finish() {
    g.scene, g.score, g.heat = tally, [2]int{}, 1
    g.say("FINISH!!", 200, fire, Height*0.42, 1.1)
    g.sound.Crash(1)
    g.sound.Boom(1)
    g.view.kick(0.9)
    g.flashes(1, 1, 1, 0.8)
    g.answer = nil
    last := 1.4
    var height [2]int
    for k, rest := 0, g.state.Board; rest[0]|rest[1] != 0; k++ {
        s := rules.Side(k % 2)
        if rest[s] == 0 {
            s = s.Other()
        }
        i := bits.TrailingZeros64(rest[s])
        rest[s] &= rest[s] - 1
        nth := height[s]
        height[s]++
        to := tower(s, nth)
        last = 1.4 + float64(k)*0.055
        g.at(last, func() {
            d := &g.discs[i]
            d.motion, d.start, d.end, d.spins, d.axis = flying, g.now, g.now+0.55, 2, float64(k)
            d.from, d.to = place(i), to
        })
        g.at(last+0.55, func() {
            g.score[s]++
            g.glow.burst(to, 9, 3, 0.2, 0.5, 0.1, light(s))
            g.sound.Hit(nth/3, float64(s)*1.4-0.7)
            g.view.kick(0.06)
        })
    }
    g.at(last+1.1, g.result)
}

// tower is the place of the nth disc of a tower.
func tower(s rules.Side, nth int) tetra3d.Vector3 {
    x := float32(-6.4)
    if s == rules.White {
        x = 6.4
    }
    return vec(x, -0.4+float32(nth)*(discHeight+0.01)*1.15, 0)
}

func (g *Game) result() {
    g.scene = over
    black, white := g.state.Board.Count(rules.Black), g.state.Board.Count(rules.White)
    won, what, st := rules.Black, "", fire
    switch {
    case black == white:
        what, st = "DRAW?!", poison
    case g.people && black > white:
        what, st = "BLACK WINS!!!", poison
    case g.people:
        what, st, won = "WHITE WINS!!!", gold, rules.White
    case black > white:
        what = "YOU WIN!!!"
    default:
        what, st, won = "YOU LOSE...", ice, rules.White
    }
    g.words = append(g.words, word{text: what, size: 190, style: st, x: Width / 2, y: Height * 0.34, start: g.real, life: 1e9})
    g.sound.Fanfare(g.people || black >= white)
    g.sound.Boom(1)
    g.view.kick(1)
    g.view.spin += 2 * math.Pi
    g.flashes(1, 0.9, 0.7, 0.9)
    g.zoom, g.split = 0.5, 40
    if black != white { // the other tower explodes
        center := tower(won.Other(), 8)
        for i := range 64 {
            if d := &g.discs[i]; d.motion == flying && d.side != won {
                a, v := g.rnd.Float64()*2*math.Pi, 3+g.rnd.Float64()*9
                d.motion, d.start, d.from = dying, g.now, d.to
                d.to = vec(float32(v*math.Cos(a)), float32(4+g.rnd.Float64()*11), float32(v*math.Sin(a)))
                d.spins, d.axis = 1+g.rnd.Float64()*4, a
            }
        }
        g.glow.burst(center, 700, 15, 0.3, 2.2, 0.2, light(won.Other()), col(1, 0.5, 0.2), col(1, 1, 1))
        for i := range 4 {
            g.glow.waves = append(g.glow.waves, wave{at: center.Add(vec(0, float32(i)*1.3-2, 0)), life: 1.1, reach: 9, color: light(won.Other())})
        }
    }
}

func abs(x int) int { return max(x, -x) }

var _ ebiten.Game = (*Game)(nil)
