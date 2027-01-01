package sound

import (
    "encoding/binary"
    "math"
    "testing"
)

// power renders seconds of sound and returns its average power.
func power(t *testing.T, s *Synth, seconds int) float64 {
    buf := make([]byte, rate*4)
    sum := 0.0
    for range seconds {
        _, _ = s.Read(buf)
        for i := 0; i < len(buf); i += 2 {
            v := float64(int16(binary.LittleEndian.Uint16(buf[i:]))) / math.MaxInt16
            sum += v * v
        }
    }
    if math.IsNaN(sum) {
        t.Fatal("the sound is broken")
    }
    return math.Sqrt(sum / float64(seconds*rate*2))
}

func TestTheMusicGrowsWithTheHeat(t *testing.T) {
    last := 0.0
    for _, heat := range []float64{0, 0.5, 1} {
        s := Silent()
        s.Set(heat, true)
        p := power(t, s, 7)
        t.Logf("heat %.1f: %.3f", heat, p)
        if p <= last || p > 0.6 {
            t.Errorf("heat %.1f: the power is %.3f after %.3f", heat, p, last)
        }
        last = p
    }
}

func TestEffectsEnd(t *testing.T) {
    s := Silent()
    s.Set(1, false)
    if p := power(t, s, 1); p != 0 {
        t.Errorf("the music is off, but the power is %.3f", p)
    }
    s.Boom(1)
    s.Fall(0.5)
    s.Zap(0)
    s.Hit(30, 1)
    s.Crash(1)
    s.Fanfare(true)
    s.Click(true)
    if p := power(t, s, 1); p < 0.02 {
        t.Errorf("the power is only %.3f", p)
    }
    power(t, s, 7)
    if len(s.voices) != 0 {
        t.Errorf("%d voices never end", len(s.voices))
    }
}

func BenchmarkRead(b *testing.B) { // one second of the busiest music
    s := Silent()
    s.Set(1, true)
    buf := make([]byte, rate*4)
    for b.Loop() {
        _, _ = s.Read(buf)
    }
}
