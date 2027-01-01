package game

import (
    "math"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/inpututil"
)

// The buttons have different letters on different gamepads, so they are told apart by their places. The names are those
// of an Xbox controller.
const (
    padA     = ebiten.StandardGamepadButtonRightBottom
    padX     = ebiten.StandardGamepadButtonRightLeft
    padY     = ebiten.StandardGamepadButtonRightTop
    padRB    = ebiten.StandardGamepadButtonFrontTopRight
    padBack  = ebiten.StandardGamepadButtonCenterLeft
    padStart = ebiten.StandardGamepadButtonCenterRight
)

// gamepads is what all gamepads together do in this tick.
type gamepads struct {
    ticks [ebiten.StandardGamepadButtonMax + 1]int // how long each button has been down. The newest press counts
    way   int                                      // where the stick or the D-pad points, as a step on the board, or 0
    since int                                      // how long it has pointed there
}

func (p *gamepads) read() {
    p.ticks = [len(p.ticks)]int{}
    var x, y float64
    if ebiten.IsFocused() { // gamepads reach windows in the background, too
        for _, id := range ebiten.AppendGamepadIDs(nil) {
            for b, t := range p.ticks {
                if d := inpututil.StandardGamepadButtonPressDuration(id, ebiten.StandardGamepadButton(b)); d > 0 && (t == 0 || d < t) {
                    p.ticks[b] = d
                }
            }
            sx := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
            sy := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
            if math.Hypot(sx, sy) > math.Hypot(x, y) {
                x, y = sx, sy
            }
        }
    }
    pushed := func(less, more ebiten.StandardGamepadButton) float64 {
        return float64(min(p.ticks[more], 1) - min(p.ticks[less], 1))
    }
    dx := pushed(ebiten.StandardGamepadButtonLeftLeft, ebiten.StandardGamepadButtonLeftRight)
    dy := pushed(ebiten.StandardGamepadButtonLeftTop, ebiten.StandardGamepadButtonLeftBottom)
    if dx != 0 || dy != 0 {
        x, y = dx, dy
    }
    p.point(x, y)
}

// point turns a direction into one of the four ways. A way stays until the stick has clearly left it, so a stick that
// trembles or points between two ways doesn't step again and again.
func (p *gamepads) point(x, y float64) {
    along := func(way int) float64 {
        switch way {
        case -1, 1:
            return x * float64(way)
        case -8, 8:
            return y * float64(way/8)
        }
        return 0
    }
    if along(p.way) > 0.35 {
        p.since++
        return
    }
    most := 0.6
    p.way, p.since = 0, 0
    for _, way := range []int{-1, 1, -8, 8} {
        if v := along(way); v > most {
            p.way, p.since, most = way, 1, v
        }
    }
}

// hit reports whether a button just went down.
func (p *gamepads) hit(b ebiten.StandardGamepadButton) bool { return p.ticks[b] == 1 }

// step returns the step to take on the board in this tick, or 0. Like the keys, it repeats.
func (p *gamepads) step() int {
    if repeats(p.since) {
        return p.way
    }
    return 0
}

// used reports whether any button went down or the stick moved on in this tick.
func (p *gamepads) used() bool {
    for _, t := range p.ticks {
        if t == 1 {
            return true
        }
    }
    return p.since == 1
}
