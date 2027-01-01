// Package icon draws the icon in code. Both the window of the game and the installed app use it.
package icon

import (
    "image"
    "image/color"
    "math"
)

var (
    night  = color.NRGBA{0x1a, 0x0c, 0x3a, 0xff}
    violet = color.NRGBA{0x8a, 0x3c, 0xff, 0xff}
    dark   = color.NRGBA{0x0c, 0x06, 0x1c, 0xff}
    white  = color.NRGBA{0xff, 0xfa, 0xf0, 0xff}
    fire   = color.NRGBA{0xff, 0x7a, 0x18, 0xff}
    spark  = color.NRGBA{0xff, 0xe0, 0x60, 0xff}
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
    if math.Pow(math.Abs(u/0.95), 6)+math.Pow(math.Abs(v/0.95), 6) >= 1 { // a square with round corners
        return color.NRGBA{}
    }
    // A disc that is half dark and half bright, split by lightning, in front of rays
    r := math.Hypot(u, v)
    split := u + 0.35*v
    if v > -0.12 && v < 0.12 {
        split += v*2.6 - 0.05
    }
    switch {
    case math.Abs(split) < 0.075 && math.Abs(v) < 0.8:
        return spark
    case r < 0.52 && split < 0:
        return dark
    case r < 0.52:
        return white
    case r < 0.64 && split < 0:
        return violet
    case r < 0.64:
        return fire
    case math.Mod(math.Atan2(v, u)+math.Pi+0.12, math.Pi/6) < 0.2 && r > 0.72:
        return violet
    }
    return night
}
