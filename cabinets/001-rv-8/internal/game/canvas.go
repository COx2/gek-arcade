package game

import (
    "image"
    "image/color"
    "math"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/vector"
)

// canvas draws in the units of the design (Width x Height) at the real size of the window, so that lines stay sharp.
type canvas struct {
    dst         *ebiten.Image
    scale, x, y float32
}

// fit returns a canvas that puts the whole design in the middle of dst.
func fit(dst *ebiten.Image) canvas {
    w, h := float32(dst.Bounds().Dx()), float32(dst.Bounds().Dy())
    s := min(w/Width, h/Height)
    return canvas{dst, s, (w - Width*s) / 2, (h - Height*s) / 2}
}

// design turns a position on the screen into the units of the design.
func (c canvas) design(x, y int) (float64, float64) {
    return float64((float32(x) - c.x) / c.scale), float64((float32(y) - c.y) / c.scale)
}

// clip returns a canvas that only draws inside the rectangle.
func (c canvas) clip(x, y, w, h float32) canvas {
    at := func(x, y float32) image.Point {
        return image.Pt(int(c.x+x*c.scale+0.5), int(c.y+y*c.scale+0.5))
    }
    c.dst = c.dst.SubImage(image.Rectangle{Min: at(x, y), Max: at(x+w, y+h)}).(*ebiten.Image)
    return c
}

func options(col color.Color) *vector.DrawPathOptions {
    op := &vector.DrawPathOptions{AntiAlias: true}
    op.ColorScale.ScaleWithColor(col)
    return op
}

// path builds a path with points in the units of the design.
type path struct {
    vector.Path
    c canvas
}

func (c canvas) path() *path { return &path{c: c} }

func (p *path) at(x, y float32) (float32, float32) { return p.c.x + x*p.c.scale, p.c.y + y*p.c.scale }

func (p *path) move(x, y float32) *path {
    p.MoveTo(p.at(x, y))
    return p
}

// line adds straight lines through pairs of x and y.
func (p *path) line(points ...float32) *path {
    for i := 0; i+1 < len(points); i += 2 {
        p.LineTo(p.at(points[i], points[i+1]))
    }
    return p
}

func (p *path) curve(x1, y1, x, y float32) *path {
    x1, y1 = p.at(x1, y1)
    x, y = p.at(x, y)
    p.QuadTo(x1, y1, x, y)
    return p
}

func (p *path) close() *path {
    p.Close()
    return p
}

func (p *path) fill(col color.Color) { vector.FillPath(p.c.dst, &p.Path, nil, options(col)) }

func (p *path) stroke(width float32, col color.Color) {
    vector.StrokePath(p.c.dst, &p.Path, &vector.StrokeOptions{
        Width: width * p.c.scale, LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound,
    }, options(col))
}

// box adds a rectangle with round corners.
func (p *path) box(x, y, w, h, r float32) *path {
    r = min(r, w/2, h/2)
    s := p.c.scale
    corner := func(x1, y1, x2, y2 float32) {
        x1, y1 = p.at(x1, y1)
        x2, y2 = p.at(x2, y2)
        p.ArcTo(x1, y1, x2, y2, r*s)
    }
    p.move(x+r, y)
    corner(x+w, y, x+w, y+h)
    corner(x+w, y+h, x, y+h)
    corner(x, y+h, x, y)
    corner(x, y, x+w, y)
    return p.close()
}

func (c canvas) box(x, y, w, h, r float32, col color.Color) { c.path().box(x, y, w, h, r).fill(col) }

// oval draws a filled ellipse.
func (c canvas) oval(x, y, rx, ry float32, col color.Color) {
    p := c.path()
    const k = 0.5522847 // makes four Bezier curves look like a circle
    px := func(x1, y1, x2, y2, x3, y3 float32) {
        x1, y1 = p.at(x1, y1)
        x2, y2 = p.at(x2, y2)
        x3, y3 = p.at(x3, y3)
        p.CubicTo(x1, y1, x2, y2, x3, y3)
    }
    p.move(x+rx, y)
    px(x+rx, y+k*ry, x+k*rx, y+ry, x, y+ry)
    px(x-k*rx, y+ry, x-rx, y+k*ry, x-rx, y)
    px(x-rx, y-k*ry, x-k*rx, y-ry, x, y-ry)
    px(x+k*rx, y-ry, x+rx, y-k*ry, x+rx, y)
    p.close().fill(col)
}

func (c canvas) dot(x, y, r float32, col color.Color) { c.oval(x, y, r, r, col) }

// arc draws a part of a circle. The angles are clockwise from the top, in turns.
func (c canvas) arc(x, y, r float32, from, to float64, width float32, col color.Color) {
    p := c.path()
    cx, cy := p.at(x, y)
    p.Arc(cx, cy, r*c.scale, float32((from-0.25)*2*math.Pi), float32((to-0.25)*2*math.Pi), vector.Clockwise)
    p.stroke(width, col)
}

func (c canvas) line(width float32, col color.Color, points ...float32) {
    c.path().move(points[0], points[1]).line(points[2:]...).stroke(width, col)
}

// shadow draws a soft shadow of a box as a stack of thin layers.
func (c canvas) shadow(x, y, w, h, r, size float32, strength float64) {
    const layers = 28
    for i := range layers {
        d := size * (1 - float32(i)/layers*1.6)
        c.box(x-d, y-d, w+2*d, h+2*d, max(2, r+d), alpha(shade, strength/layers))
    }
}

func alpha(col color.RGBA, a float64) color.NRGBA {
    return color.NRGBA{col.R, col.G, col.B, uint8(max(0, min(1, a))*float64(col.A) + 0.5)}
}

// mix goes from a to b as t goes from 0 to 1.
func mix(a, b color.RGBA, t float64) color.RGBA {
    t = max(0, min(1, t))
    f := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t + 0.5) }
    return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), f(a.A, b.A)}
}

func rgb(hex uint32) color.RGBA {
    return color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 0xff}
}
