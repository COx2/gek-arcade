package sound

import (
    "encoding/binary"
    "math"
    "testing"
)

// loudest renders seconds of sound and returns the largest sample.
func loudest(s *Synth, seconds int) (peak float64) {
    buf := make([]byte, rate*4)
    for range seconds {
        _, _ = s.Read(buf)
        for i := 0; i < len(buf); i += 2 {
            peak = math.Max(peak, math.Abs(float64(int16(binary.LittleEndian.Uint16(buf[i:])))/math.MaxInt16))
        }
    }
    return peak
}

func TestTheBoardPlays(t *testing.T) {
    s := Silent()
    s.Set(1<<28|1<<35, 1<<27|1<<36, true, 120, 0.6, 0)
    if p := loudest(s, 2); p < 0.1 || p > 0.96 {
        t.Errorf("the loudest sample is %.2f", p)
    }
    // 120 beats a minute are 4 columns a second, so 2 seconds end on the last column
    if step, _ := s.Now(); step != 7 {
        t.Errorf("column %d plays", step)
    }
}

func TestSilence(t *testing.T) {
    s := Silent()
    s.Set(^uint64(0), 0, false, 120, 1, 0)
    if p := loudest(s, 1); p != 0 {
        t.Errorf("the loop is off, but the loudest sample is %.2f", p)
    }
    s.Set(^uint64(0), 0, true, 120, 0, 0)
    if p := loudest(s, 1); p != 0 {
        t.Errorf("the volume is 0, but the loudest sample is %.2f", p)
    }
}
