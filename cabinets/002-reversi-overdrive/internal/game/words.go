package game

import (
    "bytes"
    "fmt"
    "image/color"
    "math"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/text/v2"
    "golang.org/x/image/font/gofont/gobold"
    "golang.org/x/image/font/gofont/gobolditalic"
)

// style is the look of big letters: a color at the top and the bottom, and the color of their depth.
type style struct{ top, bottom, depth color.RGBA }

var (
    fire   = style{rgb(0xfff6c0), rgb(0xff6a10), rgb(0x8a1030)}
    ice    = style{rgb(0xe8ffff), rgb(0x28b8ff), rgb(0x2a1a8c)}
    poison = style{rgb(0xf6e0ff), rgb(0xb040ff), rgb(0x3a0a70)}
    steel  = style{rgb(0xffffff), rgb(0x98a4c8), rgb(0x202848)}
    linked = style{rgb(0xf0ffe0), rgb(0x20e070), rgb(0x064a38)} // for chains
    gold   = style{rgb(0xffffe8), rgb(0xffb020), rgb(0x7a3a00)}
)

func rgb(hex uint32) color.RGBA {
    return color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 0xff}
}

// letters draws text, and keeps the pictures of big words because making them is slow.
type letters struct {
    plain, slanted *text.GoTextFaceSource
    made           map[string]*ebiten.Image
    white          *ebiten.Image
}

func newLetters() *letters {
    load := func(ttf []byte) *text.GoTextFaceSource {
        s, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
        if err != nil {
            panic(err) // the font is built in, so this doesn't happen
        }
        return s
    }
    l := &letters{plain: load(gobold.TTF), slanted: load(gobolditalic.TTF), made: map[string]*ebiten.Image{}, white: ebiten.NewImage(3, 3)}
    l.white.Fill(color.White)
    return l
}

// big returns a picture of a word with depth, an outline and a gradient.
func (l *letters) big(s string, size float64, st style) *ebiten.Image {
    key := fmt.Sprint(s, size, st)
    if img, ok := l.made[key]; ok {
        return img
    }
    if len(l.made) > 400 { // enough for all scores
        for k, img := range l.made {
            img.Deallocate()
            delete(l.made, k)
        }
    }
    face := &text.GoTextFace{Source: l.slanted, Size: size}
    w, h := text.Measure(s, face, 0)
    depth := math.Ceil(size / 9)
    room := math.Ceil(size / 8)
    img := ebiten.NewImage(int(w+2*room+depth+size/5), int(h+2*room+depth))
    write := func(dst *ebiten.Image, x, y float64, c color.Color) {
        var op text.DrawOptions
        op.GeoM.Translate(room+x, room+y)
        op.ColorScale.ScaleWithColor(c)
        text.Draw(dst, s, face, &op)
    }
    edge := math.Max(1.5, size/26)
    for i := range 12 {
        sin, cos := math.Sincos(float64(i) * math.Pi / 6)
        for _, d := range []float64{0, depth} {
            write(img, d*0.6+edge*cos, d+edge*sin, color.RGBA{8, 4, 20, 255})
        }
    }
    for d := depth; d > 0; d-- {
        write(img, d*0.6, d, st.depth)
    }
    // The gradient goes only where the letters are
    face1 := ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
    defer face1.Deallocate()
    write(face1, 0, 0, color.White)
    top, bottom := float32(room+h*0.18), float32(room+h*0.85)
    right := float32(img.Bounds().Dx())
    vertex := func(x, y float32, c color.RGBA) ebiten.Vertex {
        return ebiten.Vertex{DstX: x, DstY: y, SrcX: 1, SrcY: 1,
            ColorR: float32(c.R) / 255, ColorG: float32(c.G) / 255, ColorB: float32(c.B) / 255, ColorA: 1}
    }
    middle := (top + bottom) / 2
    for _, band := range []struct {
        from, to float32
        a, b     color.RGBA
    }{{0, middle, st.top, st.bottom}, {middle, right + bottom, st.top, st.bottom}} {
        to := min(band.to, float32(img.Bounds().Dy()))
        face1.DrawTriangles([]ebiten.Vertex{vertex(0, band.from, band.a), vertex(right, band.from, band.a), vertex(0, to, band.b), vertex(right, to, band.b)},
            []uint16{0, 1, 2, 1, 2, 3}, l.white, &ebiten.DrawTrianglesOptions{Blend: ebiten.BlendSourceAtop})
    }
    img.DrawImage(face1, nil)
    l.made[key] = img
    return img
}

// stamp draws a big word with its middle at x and y.
func (l *letters) stamp(dst *ebiten.Image, s string, size float64, st style, x, y, scale, turn, alpha float64) {
    if alpha <= 0 || scale <= 0 || s == "" {
        return
    }
    img := l.big(s, size, st)
    var op ebiten.DrawImageOptions
    op.GeoM.Translate(-float64(img.Bounds().Dx())/2, -float64(img.Bounds().Dy())/2)
    op.GeoM.Scale(scale, scale)
    op.GeoM.Rotate(turn)
    op.GeoM.Translate(x, y)
    op.ColorScale.ScaleAlpha(float32(alpha))
    op.Filter = ebiten.FilterLinear
    dst.DrawImage(img, &op)
}

// small writes a line of plain text. align is 0 for left, 0.5 for the middle and 1 for right.
func (l *letters) small(dst *ebiten.Image, s string, size, x, y, align float64, c color.Color) {
    face := &text.GoTextFace{Source: l.plain, Size: size}
    w, _ := text.Measure(s, face, 0)
    var op text.DrawOptions
    op.GeoM.Translate(x-w*align, y)
    op.ColorScale.ScaleWithColor(c)
    text.Draw(dst, s, face, &op)
}
