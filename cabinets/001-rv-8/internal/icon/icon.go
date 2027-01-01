// Package icon draws the icon in code. Both the window of the game and the installed app use it.
package icon

import (
    "image"
    "image/color"
    "math"
)

var (
    shell  = color.NRGBA{0xe9, 0xe8, 0xe3, 0xff}
    pad    = color.NRGBA{0xcb, 0xca, 0xc4, 0xff}
    coal   = color.NRGBA{0x20, 0x23, 0x26, 0xff}
    chalk  = color.NRGBA{0xff, 0xff, 0xff, 0xff}
    orange = color.NRGBA{0xff, 0x5a, 0x1f, 0xff}
)

// Draw draws the icon at size x size. To change the picture, edit at below.
func Draw(size int) *image.NRGBA {
    img := image.NewNRGBA(image.Rect(0, 0, size, size))
    const sub = 4 // look at 4 x 4 points in each pixel for smooth edges
    for y := range size {
        for x := range size {
            var r, g, b, n int
            for i := range sub * sub {
                u := (float64(x)+(float64(i%sub)+0.5)/sub)/float64(size)*2 - 1
                v := (float64(y)+(float64(i/sub)+0.5)/sub)/float64(size)*2 - 1
                if c := at(u, v); c.A > 0 {
                    r, g, b, n = r+int(c.R), g+int(c.G), b+int(c.B), n+1
                }
            }
            if n > 0 {
                img.SetNRGBA(x, y, color.NRGBA{uint8(r / n), uint8(g / n), uint8(b / n), uint8(n * 255 / (sub * sub))})
            }
        }
    }
    return img
}

// at returns the color of one point. u and v go from -1 (top left) to 1 (bottom right).
func at(u, v float64) color.NRGBA {
    // Four pads: two dark discs, a light one and a lamp
    x, y := math.Abs(u)-0.4, math.Abs(v)-0.4
    switch d := math.Hypot(x, y); {
    case u > 0 && v < 0 && d < 0.27:
        return chalk
    case u < 0 && v > 0 && d < 0.14:
        return orange
    case u*v > 0 && d < 0.27:
        return coal
    case math.Pow(math.Abs(x/0.34), 6)+math.Pow(math.Abs(y/0.34), 6) < 1:
        return pad
    case math.Pow(math.Abs(u/0.95), 6)+math.Pow(math.Abs(v/0.95), 6) < 1: // a square with round corners
        return shell
    }
    return color.NRGBA{}
}
