// Package sound is a small synthesizer. The board is its 8-step sequencer: each column is a step, and the rows are
// the notes. There are no sound files.
package sound

import (
    "encoding/binary"
    "math"
    "sync"

    "github.com/hajimehoshi/ebiten/v2/audio"
)

const rate = 48000

// Scales are the moods of the music, as semitones above the root.
var scales = [][]int{
    {0, 2, 4, 7, 9},        // major pentatonic
    {0, 3, 5, 7, 10},       // minor pentatonic
    {0, 2, 4, 6, 7, 9, 11}, // lydian
}

// Kind is the instrument of a note.
type Kind int

const (
    Mallet Kind = iota
    Bass
    Bell
    Kick
    Tick
)

type voice struct {
    kind       Kind
    wait       int // samples until it starts
    age        int
    freq, amp  float64
    left, rest float64 // rest is the volume on the right
    phase      float64
    noise      uint32
}

// Synth makes all sound. Its methods can be called at any time.
type Synth struct {
    mu       sync.Mutex
    player   *audio.Player // nil when there is no sound
    voices   []voice
    discs    [2]uint64
    loop     bool
    bpm      float64
    volume   float64
    mood     int
    step     int // the column that plays now
    bar      int
    left     float64 // samples until the next step
    echo     [2][rate]float64
    echoAt   int
    peak     float64 // how loud it is now, for the picture
    silently []byte
}

// Silent returns a synthesizer that isn't connected to anything.
func Silent() *Synth { return &Synth{bpm: 96, volume: 0.6, step: 7} }

// New starts the synthesizer. On a computer that can't play sound, it goes on in silence.
func New() *Synth {
    s := Silent()
    if hasDevice() {
        if p, err := audio.NewContext(rate).NewPlayer(s); err == nil {
            p.SetBufferSize(60e6) // 60 ms, so that keys feel quick
            p.Play()
            s.player = p
        }
    }
    return s
}

// Tick keeps the steps going when there is nothing to play on. Call it 60 times a second.
func (s *Synth) Tick() {
    if s.player == nil {
        if s.silently == nil {
            s.silently = make([]byte, rate/60*4)
        }
        _, _ = s.Read(s.silently)
    }
}

// Set changes what the sequencer plays.
func (s *Synth) Set(black, white uint64, loop bool, bpm, volume float64, mood int) {
    s.mu.Lock()
    defer s.mu.Unlock()
    if loop && !s.loop {
        s.step, s.left, s.bar = 7, 0, 0
    }
    s.discs, s.loop, s.bpm, s.volume, s.mood = [2]uint64{black, white}, loop, bpm, volume, mood%len(scales)
}

// Now returns the column that plays, or -1 when the loop is off, and how loud it is from 0 to 1.
func (s *Synth) Now() (step int, loud float64) {
    s.mu.Lock()
    defer s.mu.Unlock()
    step = s.step
    if !s.loop {
        step = -1
    }
    return step, math.Min(s.peak, 1)
}

// Note plays one note. degree counts up the scale, and pan goes from -1 (left) to 1 (right).
func (s *Synth) Note(kind Kind, degree int, after, amp, pan float64) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.note(kind, degree, after, amp, pan)
}

func (s *Synth) note(kind Kind, degree int, after, amp, pan float64) {
    scale := scales[s.mood]
    octave := 0
    for degree < 0 {
        degree, octave = degree+len(scale), octave-1
    }
    semitone := scale[degree%len(scale)] + 12*(degree/len(scale)+octave)
    base := 196.0 // G3
    switch kind {
    case Bass:
        base /= 4
    case Bell:
        base *= 2
    }
    if len(s.voices) > 40 {
        s.voices = s.voices[1:]
    }
    s.voices = append(s.voices, voice{
        kind: kind, wait: int(after * rate), freq: base * math.Pow(2, float64(semitone)/12), amp: amp,
        left: math.Sqrt((1 - pan) / 2), rest: math.Sqrt((1 + pan) / 2), noise: 2463534242,
    })
}

// column plays one step. To keep it simple however full the board is, a step has at most one note for each side.
func (s *Synth) column() {
    s.step = (s.step + 1) % 8
    if s.step == 0 {
        s.bar++
    }
    const firstColumn = 0x0101010101010101
    pan := (float64(s.step) - 3.5) / 7
    row := func(discs uint64, fromTop bool) int {
        found := -1
        for r := range 8 {
            if discs>>(r*8+s.step)&1 == 1 {
                if found = r; fromTop {
                    break
                }
            }
        }
        return found
    }
    if r := row(s.discs[0]&(firstColumn<<s.step), s.bar%2 == 1); r >= 0 {
        s.note(Mallet, 9-r, 0, 0.34, pan)
    }
    if r := row(s.discs[1]&(firstColumn<<s.step), s.bar%4 == 0); r >= 0 && (s.step%2 == 0 || s.bar%2 == 0) {
        s.note(Bass, 7-r, 0, 0.42, 0)
    }
    if s.step%4 == 0 {
        s.note(Kick, 0, 0, 0.5, 0)
    } else if s.step%2 == 0 || s.bar%4 == 0 {
        s.note(Tick, 0, 0, 0.05, -pan)
    }
}

// next returns the following sample of a voice, and whether the voice goes on.
func (v *voice) next() (float64, bool) {
    t := float64(v.age) / rate
    v.age++
    v.phase += v.freq / rate
    p := 2 * math.Pi * v.phase
    attack := math.Min(1, t*700)
    var out, length float64
    switch v.kind {
    case Mallet:
        length = 0.9
        out = math.Sin(p)*math.Exp(-t*6) + 0.35*math.Sin(4*p)*math.Exp(-t*26)
    case Bass:
        length = 0.7
        out = math.Tanh(1.8*math.Sin(p)+0.5*math.Sin(2*p)) * math.Exp(-t*5)
    case Bell:
        length = 1.4
        out = math.Sin(p+1.6*math.Exp(-t*7)*math.Sin(3.5*p)) * math.Exp(-t*4.5)
    case Kick:
        length = 0.25
        out = math.Sin(2*math.Pi*(46*t+2.6*(1-math.Exp(-t*38)))) * math.Exp(-t*15)
    case Tick:
        length = 0.05
        v.noise ^= v.noise << 13
        v.noise ^= v.noise >> 17
        v.noise ^= v.noise << 5
        out = (float64(v.noise)/math.MaxUint32*2 - 1) * math.Exp(-t*110)
    }
    return out * attack * v.amp, t < length
}

// Read makes the sound as 16-bit stereo samples. The audio player calls it from its own goroutine.
func (s *Synth) Read(p []byte) (int, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    n := len(p) / 4
    for i := range n {
        if s.loop {
            if s.left <= 0 {
                s.column()
                swing := 1.08
                if s.step%2 == 1 {
                    swing = 0.92
                }
                s.left += rate * 30 / s.bpm * swing
            }
            s.left--
        }
        var mix [2]float64
        for j := 0; j < len(s.voices); {
            v := &s.voices[j]
            if v.wait > 0 {
                v.wait--
                j++
                continue
            }
            out, on := v.next()
            mix[0] += out * v.left
            mix[1] += out * v.rest
            if on {
                j++
            } else {
                s.voices = append(s.voices[:j], s.voices[j+1:]...)
            }
        }
        // The echo jumps from one side to the other, three sixteenths later
        delay := min(rate-1, int(rate*45/s.bpm))
        from := (s.echoAt - delay + rate) % rate
        a, b := s.echo[0][from], s.echo[1][from]
        s.echo[0][s.echoAt] = 0.25*mix[0] + 0.42*b
        s.echo[1][s.echoAt] = 0.25*mix[1] + 0.42*a
        s.echoAt = (s.echoAt + 1) % rate
        for c, e := range [2]float64{a, b} {
            out := math.Tanh((mix[c] + e) * s.volume * 1.3)
            s.peak = math.Max(s.peak*0.99992, math.Abs(out))
            binary.LittleEndian.PutUint16(p[i*4+c*2:], uint16(int16(out*0.95*math.MaxInt16)))
        }
    }
    return n * 4, nil
}
