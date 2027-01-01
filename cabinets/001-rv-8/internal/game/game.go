// Package game takes care of the screen, the input and saving the settings. The rules are in internal/rules.
//
// The game is a small synthesizer: the board is a pad matrix, the discs are the notes of its sequencer, and its display
// shows a town on the water with a window for each square.
package game

import (
    "encoding/json"
    "math/bits"
    "math/rand/v2"
    "os"
    "path/filepath"
    "runtime"
    "time"

    "github.com/hajimehoshi/ebiten/v2"

    "yourgame/internal/rules"
    "yourgame/internal/sound"
)

// Width and Height are the units of the design. The window can have any size.
const (
    Width  = 1200
    Height = 760
)

// Who plays against the computer.
const (
    playBlack = iota
    playWhite
    twoPlayers
    sides
)

// settings are saved between games. The knobs and keys change them.
type settings struct {
    Level  int  `json:"level"`
    Tempo  int  `json:"tempo"` // beats per minute
    Mood   int  `json:"mood"`
    Volume int  `json:"volume"` // 0 to 10
    Side   int  `json:"side"`
    Loop   bool `json:"loop"`
    Wins   int  `json:"wins"` // against the computer
    Losses int  `json:"losses"`
}

const (
    flipTicks   = 16 // how long a disc takes to turn over
    flipStagger = 5  // how much later the next disc in the line starts
    dropTicks   = 9
    passTicks   = 90
    thinkTicks  = 36 // the computer never answers faster than this
)

// move is one entry of the history, for undo.
type move struct {
    state rules.State
    last  int
}

// Game implements ebiten.Game.
type Game struct {
    dir   string // where the settings are saved. If it's empty, nothing is saved
    set   settings
    sound *sound.Synth
    rnd   *rand.Rand
    tick  int

    state   rules.State
    side    int // the side of this game. A change of settings.Side counts from the next one
    last    int // the square of the last move, or -1
    history []move
    passing int // ticks left until a pass
    over    bool
    counted bool

    flipAt [64]int // the tick when a disc starts to turn
    dropAt [64]int // the tick when a disc was put down

    answer  chan int // where the computer sends its move
    askedAt int

    view           canvas // how the design was last put on the screen
    mouseX, mouseY float64
    cursor         int
    keyboard       bool // the cursor shows only while you use the keyboard or a gamepad
    pads           gamepads
    hover          int // the square under the mouse, or -1
    pressedAt      [5]int
    turning        int // the knob that is held, or -1
    turnedFrom     float64
    turned         bool
    knobAngle      [4]float64
    shown          int // the knob that the display shows
    shownUntil     int
    message        string
    messageTill    int

    body   layer
    parts  parts
    circle picture
    lines  mesh
}

// parts are the pictures of what is drawn in every frame.
type parts struct {
    // the board and the controls
    lights, discs, hover     [2]picture
    move, last, ring, cursor picture
    knobs                    [4]picture
    keys                     [5][2]picture
    // the display
    night, top, star      picture
    houses                [8]picture
    windows               [64]picture
    towers, ground, ferry picture
    marks, scores, above  picture
    page, bolt            picture // while you turn a knob
}

// New makes a game that saves its settings in dir and plays on the synthesizer.
func New(dir string, synth *sound.Synth) *Game {
    g := &Game{
        dir: dir, sound: synth, rnd: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
        set:    settings{Level: 1, Tempo: 96, Volume: 6, Loop: true},
        cursor: 19, hover: -1, turning: -1, view: canvas{scale: 1},
    }
    if b, err := os.ReadFile(g.file()); err == nil && dir != "" {
        saved := g.set
        if json.Unmarshal(b, &saved) == nil {
            g.set = saved
        }
    }
    for i, k := range knobs {
        v := k.value(&g.set)
        *v = max(k.low, min(k.high, *v))
        g.knobAngle[i] = k.angle(*v)
    }
    g.set.Side = max(0, min(sides-1, g.set.Side))
    g.restart()
    return g
}

func (g *Game) file() string { return filepath.Join(g.dir, "settings.json") }

func (g *Game) save() {
    // The game goes on even if the settings can't be saved
    if g.dir == "" || os.MkdirAll(g.dir, 0o755) != nil {
        return
    }
    if b, err := json.MarshalIndent(g.set, "", "  "); err == nil {
        _ = os.WriteFile(g.file(), append(b, '\n'), 0o644)
    }
}

func (g *Game) restart() {
    g.state, g.last, g.history = rules.Start(), -1, nil
    g.side, g.over, g.counted, g.passing, g.answer = g.set.Side, false, false, 0, nil
    for i := range 64 {
        g.flipAt[i], g.dropAt[i] = -1000, -1000
        if _, ok := g.state.Board.At(i); ok {
            g.dropAt[i] = g.tick + i%4*4
        }
    }
    g.tune()
}

// tune tells the synthesizer about the board and the settings.
func (g *Game) tune() {
    b := g.state.Board
    g.sound.Set(b[rules.Black], b[rules.White], g.set.Loop, float64(g.set.Tempo), float64(g.set.Volume)/10, g.set.Mood)
}

// human reports whether the side to move is a person.
func (g *Game) human() bool {
    return g.side == twoPlayers || int(g.state.Turn) == g.side
}

// busy reports whether discs are still moving.
func (g *Game) busy() bool {
    for i := range 64 {
        if g.tick < g.flipAt[i]+flipTicks {
            return true
        }
    }
    return false
}

// LayoutF uses every pixel of the screen, also on displays with a high density.
func (g *Game) LayoutF(w, h float64) (float64, float64) {
    s := ebiten.Monitor().DeviceScaleFactor()
    return w * s, h * s
}

// Layout isn't called, because there is LayoutF.
func (g *Game) Layout(w, h int) (int, int) { return w, h }

// Update is called 60 times a second.
func (g *Game) Update() error {
    g.tick++
    g.sound.Tick()
    g.pads.read()
    g.input()
    for i, k := range knobs {
        g.knobAngle[i] += (k.angle(*k.value(&g.set)) - g.knobAngle[i]) * 0.3
    }
    if g.over || g.busy() {
        return nil
    }
    moves := g.state.Moves()
    switch {
    case g.state.Over():
        g.finish()
    case moves == 0:
        if g.passing == 0 {
            g.passing = passTicks
            g.sound.Note(sound.Bass, 2, 0, 0.3, 0)
        }
        if g.passing--; g.passing == 0 {
            g.state = g.state.Pass()
        }
    case !g.human():
        g.think()
    }
    return nil
}

// rest returns what the computer does between its thoughts. In a browser, everything runs on one thread, so it has to let
// the picture and the sound go on every few milliseconds. Elsewhere it has a thread of its own, and nothing to do.
func rest() func() {
    if runtime.GOOS != "js" {
        return nil
    }
    since := time.Now()
    return func() {
        if time.Since(since) > 4*time.Millisecond {
            time.Sleep(time.Millisecond)
            since = time.Now()
        }
    }
}

// think asks the computer in the background, and plays its move when it's ready.
func (g *Game) think() {
    if g.answer == nil {
        g.answer, g.askedAt = make(chan int, 1), g.tick
        // Everything is handed over, because an undo or a new game can change it in the meantime
        answer, state, level := g.answer, g.state, rules.Level(g.set.Level)
        rnd := rand.New(rand.NewPCG(g.rnd.Uint64(), g.rnd.Uint64()))
        go func() { answer <- rules.Choose(state, level, rnd, rest()) }()
    }
    if g.tick < g.askedAt+thinkTicks {
        return
    }
    select {
    case square := <-g.answer:
        g.answer = nil
        g.play(square)
    default:
    }
}

// play puts a disc on the square and turns the others over, the nearest first. Each one plays a note.
func (g *Game) play(square int) {
    g.history = append(g.history, move{g.state, g.last})
    turned := g.state.Flips(square)
    g.state = g.state.Play(square)
    g.last = square
    g.dropAt[square] = g.tick
    pan := func(square int) float64 { return (float64(square%8) - 3.5) / 5 }
    g.sound.Note(sound.Mallet, 7-square/8, 0, 0.5, pan(square))
    for distance, n := 1, 0; distance < 8; distance++ {
        for i := range 64 {
            if turned>>i&1 == 1 && max(abs(i%8-square%8), abs(i/8-square/8)) == distance {
                g.flipAt[i] = g.tick + dropTicks + (distance-1)*flipStagger
                if n < 9 { // more notes would only be noise
                    g.sound.Note(sound.Bell, n, float64(g.flipAt[i]-g.tick+flipTicks/2)/60, 0.2, pan(i))
                }
                n++
            }
        }
    }
    g.tune()
}

func (g *Game) finish() {
    g.over = true
    black, white := g.state.Board.Count(rules.Black), g.state.Board.Count(rules.White)
    won := g.side == twoPlayers || (black > white) == (g.side == playBlack)
    for i, degree := range []int{0, 2, 4, 5, 7} {
        if !won {
            degree = 4 - i
        }
        g.sound.Note(sound.Bell, degree, float64(i)*0.13, 0.4, float64(i-2)/3)
    }
    if g.side != twoPlayers && black != white && !g.counted {
        g.counted = true
        if won {
            g.set.Wins++
        } else {
            g.set.Losses++
        }
        g.save()
    }
}

// undo goes back to the last position where a person could choose.
func (g *Game) undo() {
    for i := len(g.history) - 1; i >= 0; i-- {
        m := g.history[i]
        if g.side != twoPlayers && int(m.state.Turn) != g.side {
            continue
        }
        for square := range 64 {
            was, had := m.state.Board.At(square)
            is, has := g.state.Board.At(square)
            if had && has && was != is {
                g.flipAt[square] = g.tick
            }
        }
        // A finished game stays counted, so undo can't be used to win twice
        g.state, g.last, g.history = m.state, m.last, g.history[:i]
        g.over, g.passing, g.answer = false, 0, nil
        g.sound.Note(sound.Bass, 4, 0, 0.3, 0)
        g.tune()
        return
    }
    g.say("nothing to undo")
}

func (g *Game) say(message string) { g.message, g.messageTill = message, g.tick+110 }

// status is the line of text on the display.
func (g *Game) status() string {
    black, white := g.state.Board.Count(rules.Black), g.state.Board.Count(rules.White)
    name := [2]string{"black", "white"}[g.state.Turn]
    switch {
    case g.tick < g.messageTill:
        return g.message
    case g.over && black == white:
        return "a draw. lagom!"
    case g.over && g.side == twoPlayers && black > white:
        return "black wins"
    case g.over && g.side == twoPlayers:
        return "white wins"
    case g.over && (black > white) == (g.side == playBlack):
        return "you win!"
    case g.over:
        return "you lose"
    case g.state.Moves() == 0 && !g.busy():
        return name + " has to pass"
    case g.side == twoPlayers:
        return name + " to play"
    case g.human():
        return "your turn"
    }
    return "thinking" + "..."[:g.tick/15%4]
}

func abs(x int) int { return max(x, -x) }

func has(set uint64, square int) bool { return square >= 0 && set>>square&1 == 1 }

func (g *Game) discs() int { return bits.OnesCount64(g.state.Board[0] | g.state.Board[1]) }
