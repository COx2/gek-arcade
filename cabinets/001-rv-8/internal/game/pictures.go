package game

import (
    "image/color"
    "math"

    "github.com/hajimehoshi/ebiten/v2"
)

// Every path is several jobs for the processor and the graphics card, and in a browser all of them share one thread with
// the sound. So nothing that is drawn in every frame is a path: still parts are pictures, and moving lines are a mesh.

// picture keeps a small part of the design until something in it changes.
type picture struct {
    image     *ebiten.Image
    key       any
    at        canvas // without dst: where the design was when the picture was made
    left, top float64
}

// draw puts the part x, y, w, h of the design on c. It calls paint only if the key or the size of the screen is new.
func (p *picture) draw(c canvas, x, y, w, h float32, key any, paint func(c canvas)) {
    p.make(c, x, y, w, h, key, paint)
    p.stamp(c, 0, 0, 1)
}

// make paints the picture if it isn't ready yet.
func (p *picture) make(c canvas, x, y, w, h float32, key any, paint func(c canvas)) {
    at := canvas{nil, c.scale, c.x, c.y}
    if p.image == nil || p.at != at {
        if p.image != nil {
            p.image.Deallocate()
        }
        // Whole pixels, so that the picture is as sharp as if it was painted on the screen
        p.left, p.top = math.Floor(float64(c.x+x*c.scale)), math.Floor(float64(c.y+y*c.scale))
        right, bottom := math.Ceil(float64(c.x+(x+w)*c.scale)), math.Ceil(float64(c.y+(y+h)*c.scale))
        p.image, p.at, p.key = ebiten.NewImage(int(right-p.left)+1, int(bottom-p.top)+1), at, nil
    }
    if p.key != key {
        p.key = key
        p.image.Clear()
        paint(canvas{p.image, c.scale, c.x - float32(p.left), c.y - float32(p.top)})
    }
}

// stamp puts the picture on c again, moved by dx and dy.
func (p *picture) stamp(c canvas, dx, dy float32, a float64) {
    var op ebiten.DrawImageOptions
    op.GeoM.Translate(p.left+math.Round(float64(dx*c.scale)), p.top+math.Round(float64(dy*c.scale)))
    op.ColorScale.ScaleAlpha(float32(a))
    c.dst.DrawImage(p.image, &op)
}

// tint is stamp for a white picture, in another color.
func (p *picture) tint(c canvas, col color.Color) {
    var op ebiten.DrawImageOptions
    op.GeoM.Translate(p.left, p.top)
    op.ColorScale.ScaleWithColor(col)
    c.dst.DrawImage(p.image, &op)
}

// glide is stamp for things that move slowly, without jumping from pixel to pixel.
func (p *picture) glide(c canvas, dx, dy float32) {
    op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
    op.GeoM.Translate(p.left+float64(dx*c.scale), p.top+float64(dy*c.scale))
    c.dst.DrawImage(p.image, &op)
}

// oval is canvas.oval for things that change their size all the time. It stretches a picture of a circle.
func (g *Game) oval(c canvas, x, y, rx, ry float32, col color.Color) {
    const r = 30
    g.circle.make(c, -r, -r, 2*r, 2*r, 0, func(c canvas) { c.dot(0, 0, r, color.White) })
    op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
    op.GeoM.Translate(g.circle.left-float64(c.x), g.circle.top-float64(c.y))
    op.GeoM.Scale(float64(rx/r), float64(ry/r))
    op.GeoM.Translate(float64(c.x+x*c.scale), float64(c.y+y*c.scale))
    op.ColorScale.ScaleWithColor(col)
    c.dst.DrawImage(g.circle.image, &op)
}
