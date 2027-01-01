package game

import (
    "math"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/inpututil"

    "yourgame/internal/sound"
)

// Where things are, in the units of the design.
const (
    boardX, boardY = 76, 104
    pitch          = 72 // from one pad to the next
    padSize        = 66

    sideX     = 708 // the right half of the body
    sideWidth = 416

    knobX, knobY = 760, 424
    knobPitch    = 104
    knobRadius   = 33

    keyX, keyY        = sideX, 512
    keyPitch          = 85.5
    keyWidth, keyHigh = 74, 62
)

// knob is one of the four settings with a range.
type knob struct {
    label     string
    low, high int
    step      int
    wraps     bool
    names     []string // instead of the number
    value     func(*settings) *int
}

var knobs = [4]knob{
    {"level", 0, 2, 1, true, []string{"fika", "lagom", "storm"}, func(s *settings) *int { return &s.Level }},
    {"tempo", 60, 180, 4, false, nil, func(s *settings) *int { return &s.Tempo }},
    {"mood", 0, 2, 1, true, []string{"midsummer", "november", "aurora"}, func(s *settings) *int { return &s.Mood }},
    {"volume", 0, 10, 1, false, nil, func(s *settings) *int { return &s.Volume }},
}

// angle returns where the pointer is for a value, in turns from the top.
func (k knob) angle(v int) float64 {
    return (float64(v-k.low)/float64(k.high-k.low) - 0.5) * 0.75
}

// marks returns the values that get a dot around the knob: every value, or
// every third one when there are too many to tell the dots apart.
func (k knob) marks() []int {
    step := k.step
    if (k.high-k.low)/step > 10 {
        step *= 3
    }
    var values []int
    for v := k.low; v <= k.high; v += step {
        values = append(values, v)
    }
    return values
}

// keys are the buttons under the knobs.
const (
    keyNew = iota
    keyUndo
    keySide
    keyLoop
    keyFull
)

// holdTicks is how long Start has to be held for a new game.
const holdTicks = 45

// turn moves a knob by some steps and shows it on the display.
func (g *Game) turn(i, steps int) {
    k := knobs[i]
    v := k.value(&g.set)
    *v += steps * k.step
    switch {
    case k.wraps:
        span := k.high - k.low + 1
        *v = k.low + ((*v-k.low)%span+span)%span
    default:
        *v = max(k.low, min(k.high, *v))
    }
    g.shown, g.shownUntil = i, g.tick+80
    g.tune()
    g.save()
    g.sound.Note(sound.Tick, 0, 0, 0.25, 0)
}

// drag turns the held knob while the mouse moves: up is to the right. A click
// without moving is one step.
func (g *Game) drag(y float64, held bool) {
    k, distance := knobs[g.turning], 9.0
    if k.names != nil {
        distance = 40 // so that the whole range is about as long as the volume's
    }
    moved := g.turnedFrom - y
    steps := int(moved / distance)
    if !held && !g.turned && steps == 0 && math.Abs(moved) > 10 {
        steps = int(math.Copysign(1, moved)) // a short drag counts, too, but not a shaky click
    }
    if steps != 0 {
        g.turnedFrom, g.turned = g.turnedFrom-float64(steps)*distance, true
        if k.wraps { // only clicks go around
            v := *k.value(&g.set)
            steps = max(k.low-v, min(k.high-v, steps))
        }
        if steps != 0 {
            g.turn(g.turning, steps)
        }
    }
    if !held {
        if !g.turned {
            g.turn(g.turning, 1)
        }
        g.turning = -1
    }
}

func (g *Game) press(key int) {
    g.pressedAt[key] = g.tick
    g.sound.Note(sound.Tick, 0, 0, 0.35, 0)
    switch key {
    case keyNew:
        g.restart()
        g.say("new game")
    case keyUndo:
        g.undo()
    case keySide:
        g.set.Side = (g.set.Side + 1) % sides
        name := []string{"you are black", "you are white", "two players"}[g.set.Side]
        if len(g.history) == 0 {
            g.restart()
        } else if g.set.Side != g.side {
            name += " next time"
        }
        g.say(name)
        g.save()
    case keyLoop:
        g.set.Loop = !g.set.Loop
        g.tune()
        g.save()
    case keyFull:
        ebiten.SetFullscreen(!ebiten.IsFullscreen())
    }
}

func (g *Game) input() {
    x, y := g.view.design(ebiten.CursorPosition())
    if x != g.mouseX || y != g.mouseY {
        g.mouseX, g.mouseY, g.keyboard = x, y, false
    }
    g.hover = padAt(x, y)
    under := knobAt(x, y)
    if _, wheel := ebiten.Wheel(); wheel != 0 && under >= 0 {
        g.turn(under, int(math.Copysign(1, wheel)))
    }

    if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
        if key := keyAt(x, y); key >= 0 {
            g.press(key)
        }
        g.turning, g.turnedFrom, g.turned = under, y, false
        g.choose(g.hover)
    }
    if g.turning >= 0 {
        g.drag(y, ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft))
    }
    if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) && under >= 0 {
        g.turn(under, -1)
    }

    for key, d := range map[ebiten.Key]int{
        ebiten.KeyArrowLeft: -1, ebiten.KeyArrowRight: 1, ebiten.KeyArrowUp: -8, ebiten.KeyArrowDown: 8,
    } {
        if held(key) {
            g.step(d)
        }
    }
    if d := g.pads.step(); d != 0 {
        g.step(d)
    }
    if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) || g.pads.hit(padA) {
        if g.keyboard {
            g.choose(g.cursor)
        }
        g.keyboard = true
    }
    for i, key := range []ebiten.Key{ebiten.KeyN, ebiten.KeyU, ebiten.KeyS, ebiten.KeyL, ebiten.KeyF} {
        if inpututil.IsKeyJustPressed(key) {
            g.press(i)
        }
    }
    for i, key := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4} {
        if held(key) {
            steps := 1
            if ebiten.IsKeyPressed(ebiten.KeyShift) {
                steps = -1
            }
            g.turn(i, steps)
        }
    }

    for button, key := range map[ebiten.StandardGamepadButton]int{
        padB: keyUndo, padY: keySide, padX: keyLoop, padBack: keyFull,
    } {
        if g.pads.hit(button) {
            g.press(key)
        }
    }
    // Start is easily taken for a pause, so it has to be held
    switch g.pads.ticks[padStart] {
    case 1:
        g.say("hold for new game")
    case holdTicks:
        g.press(keyNew)
    }
    for button, d := range map[ebiten.StandardGamepadButton]int{padLB: -1, padRB: 1} {
        if g.pads.hit(button) {
            g.look(d)
        }
    }
    for button, steps := range map[ebiten.StandardGamepadButton]int{padLT: -1, padRT: 1} {
        if repeats(g.pads.ticks[button]) {
            g.turn(g.shown, steps)
        }
    }
}

// step moves the cursor. The first step only shows it.
func (g *Game) step(d int) {
    to := g.cursor + d
    if to >= 0 && to < 64 && (abs(d) == 8 || to/8 == g.cursor/8) && g.keyboard {
        g.cursor = to
    }
    g.keyboard = true
}

// look goes to another knob and shows it on the display, for gamepads to turn it. The first step only shows it.
func (g *Game) look(d int) {
    if g.tick < g.shownUntil {
        g.shown = (g.shown + d + len(knobs)) % len(knobs)
    }
    g.shownUntil = g.tick + 150
    g.sound.Note(sound.Tick, 0, 0, 0.25, 0)
}

// held is true when the key goes down, and again and again while it stays down.
func held(key ebiten.Key) bool { return repeats(inpututil.KeyPressDuration(key)) }

// repeats says in which ticks something that is held down counts.
func repeats(ticks int) bool { return ticks == 1 || ticks >= 20 && ticks%4 == 0 }

// choose plays on the square if it's allowed.
func (g *Game) choose(square int) {
    if square < 0 || g.over || g.busy() || !g.human() {
        return
    }
    if !has(g.state.Moves(), square) {
        g.sound.Note(sound.Bass, 0, 0, 0.18, 0)
        return
    }
    g.play(square)
}

func padAt(x, y float64) int {
    column, row := math.Floor((x-boardX)/pitch), math.Floor((y-boardY)/pitch)
    if column < 0 || row < 0 || column > 7 || row > 7 {
        return -1
    }
    return int(row)*8 + int(column)
}

func knobAt(x, y float64) int {
    for i := range knobs {
        if math.Hypot(x-float64(knobX+i*knobPitch), y-knobY) < knobRadius+6 {
            return i
        }
    }
    return -1
}

func keyAt(x, y float64) int {
    for i := range 5 {
        left := keyX + float64(i)*keyPitch
        if x >= left && x < left+keyWidth && y >= keyY && y < keyY+keyHigh {
            return i
        }
    }
    return -1
}
