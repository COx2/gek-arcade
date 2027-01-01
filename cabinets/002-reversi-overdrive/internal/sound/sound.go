// Package sound plays the music and the noises of the game. Both are made in code; there are no sound files.
//
// The music is a loop of four chords. The heat of the game decides how many instruments join in.
package sound

import (
    "encoding/binary"
    "math"
    "sync"

    "github.com/hajimehoshi/ebiten/v2/audio"
)

const (
    rate = 48000
    bpm  = 140
)

// chords are the semitones above A of A minor, F, C and G.
var chords = [4][3]float64{{0, 3, 7}, {-4, 0, 3}, {-9, -5, -2}, {-2, 2, 5}}

// scale is A minor pentatonic, which fits all four chords.
var scale = [5]float64{0, 3, 5, 7, 10}

// wave is how a voice makes its sound.
type wave int

const (
    saw   wave = iota // three saws that are slightly out of tune
    sine              // with a few overtones, like a bell
    drop              // a sine that falls, for drums and explosions
    noise             // for everything that hisses
    sweep             // noise that gets higher and louder
)

type voice struct {
    wave   wave
    wait   int
    age    int
    length int     // samples until it ends
    freq   float64 // hertz. For noise, the brightness from 0 to 1
    to     float64 // where drop ends, in hertz
    amp    float64
    decay  float64 // how fast it gets quiet
    attack float64 // seconds
    bright float64 // the filter from 0 to 1
    pan    float64
    music  bool // it makes room for the kick drum

    phase [3]float64
    low   [2]float64
    seed  uint32
}

// Synth makes all sound. Its methods can be called at any time.
type Synth struct {
    mu       sync.Mutex
    player   *audio.Player // nil when there is no sound
    voices   []voice
    heat     float64
    music    bool
    step     int     // sixteenths since the start
    left     float64 // samples until the next one
    duck     float64
    echo     [2][rate]float64
    echoAt   int
    silently []byte
}

// Silent returns a synthesizer that isn't connected to anything.
func Silent() *Synth { return &Synth{music: true, step: -1} }

// New starts the synthesizer. On a computer that can't play sound, it goes on in silence.
func New() *Synth {
    s := Silent()
    if hasDevice() {
        if p, err := audio.NewContext(rate).NewPlayer(s); err == nil {
            p.SetBufferSize(70e6) // 70 ms, so that explosions come on time
            p.Play()
            s.player = p
        }
    }
    return s
}

// Tick keeps the music going when there is nothing to play on. Call it 60 times a second.
func (s *Synth) Tick() {
    if s.player == nil {
        if s.silently == nil {
            s.silently = make([]byte, rate/60*4)
        }
        _, _ = s.Read(s.silently)
    }
}

// Set chooses how wild the music is, from 0 to 1, and whether there is any.
func (s *Synth) Set(heat float64, music bool) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.heat, s.music = heat, music
}

// Beat returns how long ago the last beat was, from 0 to 1, and the number of the beat.
func (s *Synth) Beat() (phase float64, beat int) {
    s.mu.Lock()
    defer s.mu.Unlock()
    at := float64(max(s.step, 0)) + 1 - s.left/(rate*15.0/bpm)
    return math.Mod(at, 4) / 4, max(s.step, 0) / 4
}

func (s *Synth) add(v voice) {
    if len(s.voices) > 60 {
        s.voices = s.voices[1:]
    }
    v.seed = 2463534242 + uint32(s.step*7919) + uint32(len(s.voices))
    if v.length == 0 {
        v.length = int(math.Min(5/v.decay, 6) * rate)
    }
    for i := range v.phase {
        v.phase[i] = float64(i) * 0.31
    }
    s.voices = append(s.voices, v)
}

func (s *Synth) effect(voices ...voice) {
    s.mu.Lock()
    defer s.mu.Unlock()
    for _, v := range voices {
        s.add(v)
    }
}

func seconds(t float64) int { return int(t * rate) }

func pitch(semitones float64) float64 { return 110 * math.Pow(2, semitones/12) }

// Boom is an impact. power goes from 0 to 1.
func (s *Synth) Boom(power float64) {
    s.effect(
        voice{wave: drop, freq: 170, to: 28, amp: 0.5 + 0.5*power, decay: 5 - 2.6*power, bright: 1},
        voice{wave: noise, freq: 0.9, amp: 0.25 + 0.35*power, decay: 9 - 6*power, bright: 0.25 + 0.3*power},
        voice{wave: noise, freq: 0.9, amp: 0.3 * power, decay: 1.6, bright: 0.07, pan: 0.5},
    )
}

// Fall is the sound of something that comes down for some seconds.
func (s *Synth) Fall(t float64) {
    s.effect(
        voice{wave: sweep, freq: 1, amp: 0.28, decay: 0.01, bright: 0.5, length: seconds(t)},
        voice{wave: drop, freq: 1800, to: 240, amp: 0.10, decay: 0.5 / t, bright: 1, length: seconds(t)},
    )
}

// Zap is a lightning bolt.
func (s *Synth) Zap(pan float64) {
    s.effect(
        voice{wave: noise, freq: 1, amp: 0.2, decay: 24, bright: 0.9, pan: pan},
        voice{wave: saw, freq: 1900, to: 160, amp: 0.10, decay: 20, bright: 0.8, pan: pan},
    )
}

// Hit is the nth disc of a combo. Each one is higher than the one before.
func (s *Synth) Hit(n int, pan float64) {
    f := pitch(24 + scale[n%5] + 12*float64(min(n/5, 3)))
    s.effect(
        voice{wave: sine, freq: f, amp: 0.26, decay: 5, bright: 1, pan: pan},
        voice{wave: saw, freq: f / 2, amp: 0.13, decay: 9, bright: 0.6, pan: -pan},
        voice{wave: drop, freq: 220, to: 60, amp: 0.3, decay: 18, bright: 1},
    )
}

// Crash is a cymbal with a chord, for the big words.
func (s *Synth) Crash(power float64) {
    list := []voice{{wave: noise, freq: 1, amp: 0.25 + 0.2*power, decay: 2.2, bright: 0.95}}
    for i, n := range []float64{0, 7, 12, 15, 19} {
        list = append(list, voice{wave: saw, freq: pitch(12 + n), amp: 0.08 + 0.05*power, decay: 2.4, bright: 0.8, pan: float64(i-2) / 2.5})
    }
    s.effect(list...)
}

// Fanfare ends a game.
func (s *Synth) Fanfare(won bool) {
    notes := []float64{0, 3, 7, 12, 15, 19, 24}
    if !won {
        notes = []float64{12, 10, 7, 5, 3, 1, 0}
    }
    var list []voice
    for i, n := range notes {
        wait := seconds(float64(i) * 0.107)
        list = append(list,
            voice{wave: saw, freq: pitch(12 + n), amp: 0.17, decay: 2.4, bright: 0.75, wait: wait},
            voice{wave: sine, freq: pitch(24 + n), amp: 0.14, decay: 3, bright: 1, wait: wait})
    }
    s.effect(list...)
}

// Click is a small click for the menu. low is for things that aren't allowed.
func (s *Synth) Click(low bool) {
    f := 1320.0
    if low {
        f = 150
    }
    s.effect(voice{wave: sine, freq: f, amp: 0.15, decay: 30, bright: 1})
}

// sixteenth plays one step of the music.
func (s *Synth) sixteenth() {
    s.step++
    if !s.music {
        return
    }
    at, bar := s.step%16, s.step/16
    chord, h := chords[bar%4], s.heat
    root := chord[0]
    if root < -6 {
        root += 12
    }
    if at%4 == 0 {
        s.duck = 1
        s.add(voice{wave: drop, freq: 190, to: 44, amp: 0.55, decay: 13, bright: 1})
    }
    if at == 0 { // a wide chord under everything
        for i, n := range chord {
            s.add(voice{wave: saw, freq: pitch(12 + n), amp: 0.055, decay: 0.5, attack: 0.05, bright: 0.12 + 0.4*h,
                pan: float64(i-1) * 0.8, music: true, length: seconds(60.0 / bpm * 4)})
        }
    }
    if h > 0.15 && at%4 != 0 && (at%4 == 2 || h > 0.5) {
        s.add(voice{wave: saw, freq: pitch(root - 12), amp: 0.22, decay: 12, bright: 0.22 + 0.3*h, music: true})
    }
    if h > 0.2 && at%8 == 4 {
        s.add(voice{wave: noise, freq: 1, amp: 0.17, decay: 20, bright: 0.7})
        s.add(voice{wave: drop, freq: 330, to: 170, amp: 0.15, decay: 24, bright: 1})
    }
    if h > 0.35 {
        n := chord[[16]int{0, 1, 2, 1, 2, 0, 1, 2, 0, 2, 1, 2, 0, 1, 2, 1}[at]]
        octave := 24 + 12*float64((at/3+bar)%2)
        s.add(voice{wave: saw, freq: pitch(octave + n), amp: 0.07 + 0.03*h, decay: 11, bright: 0.25 + 0.6*h,
            pan: 0.7 * math.Sin(float64(s.step)*0.7), music: true})
    }
    if h > 0.45 && at%4 == 2 || h > 0.65 {
        amp := 0.05
        if at%4 == 2 {
            amp = 0.12
        }
        s.add(voice{wave: noise, freq: 1, amp: amp, decay: 32, bright: 0.98, pan: 0.2, music: true})
    }
    if h > 0.7 { // the melody comes in last
        if n := [32]int{5, -1, -1, 7, -1, -1, 8, -1, 7, -1, 5, -1, 4, -1, 5, -1, 3, -1, -1, 5, -1, -1, 4, -1, 3, -1, 2, -1, 3, -1, 4, -1}[s.step%32]; n >= 0 {
            s.add(voice{wave: saw, freq: pitch(24 + scale[n%5] + 12*float64(n/5)), amp: 0.13, decay: 4, bright: 0.7, pan: -0.2, music: true})
        }
    }
    if h > 0.85 && bar%4 == 3 && at >= 8 { // a drum roll before the chords start again
        s.add(voice{wave: noise, freq: 1, amp: 0.05 + 0.02*float64(at-8), decay: 26, bright: 0.6})
    }
}

// blep removes the sharp edge of a saw, which would sound harsh.
func blep(phase, step float64) float64 {
    switch {
    case phase < step:
        t := phase / step
        return t + t - t*t - 1
    case phase > 1-step:
        t := (phase - 1) / step
        return t*t + t + t + 1
    }
    return 0
}

func (v *voice) next() float64 {
    t := float64(v.age) / rate
    v.age++
    f := v.freq
    if v.to > 0 {
        f = v.to + (v.freq-v.to)*math.Exp(-t*v.decay*2.2)
    }
    var out float64
    switch v.wave {
    case saw:
        for i := range v.phase {
            step := f * (1 + 0.006*float64(i-1)) / rate
            v.phase[i] += step
            if v.phase[i] >= 1 {
                v.phase[i]--
            }
            out += 2*v.phase[i] - 1 - blep(v.phase[i], step)
        }
        out *= 0.5
    case sine, drop:
        v.phase[0] += f / rate
        p := 2 * math.Pi * v.phase[0]
        out = math.Sin(p)
        if v.wave == sine {
            out = math.Sin(p + 1.4*math.Exp(-t*9)*math.Sin(3*p))
        }
    case noise, sweep:
        v.seed ^= v.seed << 13
        v.seed ^= v.seed >> 17
        v.seed ^= v.seed << 5
        out = float64(v.seed)/math.MaxUint32*2 - 1
    }
    bright, amp := v.bright, v.amp*math.Exp(-t*v.decay)
    if v.wave == sweep {
        p := float64(v.age) / float64(v.length)
        bright, amp = v.bright*p*p, v.amp*p*p
    }
    if v.attack > 0 {
        amp *= math.Min(1, t/v.attack)
    } else {
        amp *= math.Min(1, t*900)
    }
    amp *= math.Min(1, float64(v.length-v.age)/400) // no click at the end
    if bright < 1 {
        k := bright * bright
        v.low[0] += (out - v.low[0]) * k
        v.low[1] += (v.low[0] - v.low[1]) * k
        out = v.low[1]
        if v.wave == noise || v.wave == sweep {
            out *= 1 + 1.5*(1-bright) // the filter takes most of the noise away
        }
    }
    return out * amp
}

// Read makes the sound as 16-bit stereo samples. The audio player calls it from its own goroutine.
func (s *Synth) Read(p []byte) (int, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    n := len(p) / 4
    const delay = rate * 45 / bpm // three sixteenths
    for i := range n {
        if s.left <= 0 {
            s.sixteenth()
            s.left += rate * 15.0 / bpm
        }
        s.left--
        s.duck *= 0.99988
        room := 1 - 0.75*s.duck
        var mix, send [2]float64
        for j := 0; j < len(s.voices); {
            v := &s.voices[j]
            if v.wait > 0 {
                v.wait--
                j++
                continue
            }
            out := v.next()
            if v.music {
                out *= room
            }
            l, r := out*(1-math.Max(0, v.pan)), out*(1+math.Min(0, v.pan))
            mix[0], mix[1] = mix[0]+l, mix[1]+r
            if v.wave == saw || v.wave == sine {
                send[0], send[1] = send[0]+l, send[1]+r
            }
            if v.age < v.length {
                j++
            } else {
                s.voices = append(s.voices[:j], s.voices[j+1:]...)
            }
        }
        from := (s.echoAt - delay + rate) % rate
        a, b := s.echo[0][from], s.echo[1][from]
        s.echo[0][s.echoAt], s.echo[1][s.echoAt] = 0.3*send[0]+0.45*b, 0.3*send[1]+0.45*a
        s.echoAt = (s.echoAt + 1) % rate
        for c, e := range [2]float64{a, b} {
            out := math.Tanh((mix[c] + e) * 0.95)
            binary.LittleEndian.PutUint16(p[i*4+c*2:], uint16(int16(out*0.9*math.MaxInt16)))
        }
    }
    return n * 4, nil
}
