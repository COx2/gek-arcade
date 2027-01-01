package game

import (
    "image"
    "image/color"
    "math"
    "math/rand/v2"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/solarlune/tetra3d"
)

// glow draws light: sparks, lightning and shock waves. Everything is added to the picture as soft spots and lines.
type glow struct {
    sparks   []spark
    bolts    []bolt
    waves    []wave
    spot     *ebiten.Image
    vertices []ebiten.Vertex
    indices  []uint32
}

type spark struct {
    at, speed tetra3d.Vector3
    age, life float32
    size      float32
    fall      float32 // gravity
    color     tetra3d.Color4
}

type bolt struct {
    from, to  tetra3d.Vector3
    age, life float32
    width     float32
    color     tetra3d.Color4
    straight  bool
}

type wave struct {
    at        tetra3d.Vector3
    age, life float32
    reach     float32
    color     tetra3d.Color4
}

const maxSparks = 2600

func newGlow() *glow {
    const size = 64
    img := image.NewRGBA(image.Rect(0, 0, size, size))
    for y := range size {
        for x := range size {
            d := math.Hypot(float64(x)-31.5, float64(y)-31.5) / 31.5
            v := math.Pow(math.Max(0, 1-d), 2.2)
            img.SetRGBA(x, y, color.RGBA{uint8(v * 255), uint8(v * 255), uint8(v * 255), uint8(v * 255)})
        }
    }
    return &glow{spot: ebiten.NewImageFromImage(img)}
}

// burst throws n sparks from a point. up is how much they prefer to fly upwards.
func (g *glow) burst(at tetra3d.Vector3, n int, speed, up, life, size float32, colors ...tetra3d.Color4) {
    for range n {
        a, z := rand.Float64()*2*math.Pi, rand.Float64()*2-1
        r := math.Sqrt(1 - z*z)
        v := vec(float32(r*math.Cos(a)), float32(z)+up, float32(r*math.Sin(a))).Scale(speed * (0.25 + 0.75*rand.Float32()))
        g.add(spark{at: at, speed: v, life: life * (0.4 + 0.6*rand.Float32()), size: size * (0.5 + rand.Float32()), fall: 7, color: colors[rand.IntN(len(colors))]})
    }
}

func (g *glow) add(s spark) {
    if len(g.sparks) >= maxSparks {
        g.sparks = g.sparks[1:]
    }
    g.sparks = append(g.sparks, s)
}

func (g *glow) update(dt float32) {
    sparks := g.sparks[:0]
    for _, s := range g.sparks {
        if s.age += dt; s.age < s.life {
            s.speed = s.speed.Scale(1 - 1.4*dt)
            s.speed.Y -= s.fall * dt
            s.at = s.at.Add(s.speed.Scale(dt))
            sparks = append(sparks, s)
        }
    }
    g.sparks = sparks
    bolts := g.bolts[:0]
    for _, b := range g.bolts {
        if b.age += dt; b.age < b.life {
            bolts = append(bolts, b)
        }
    }
    g.bolts = bolts
    waves := g.waves[:0]
    for _, w := range g.waves {
        if w.age += dt; w.age < w.life {
            waves = append(waves, w)
        }
    }
    g.waves = waves
}

// patch adds a soft quad from the point a to the point b.
func (g *glow) patch(ax, ay, bx, by, width float32, c tetra3d.Color4, strength float32) {
    dx, dy := bx-ax, by-ay
    d := float32(math.Hypot(float64(dx), float64(dy)))
    if d < 0.01 {
        dx, dy, d = 1, 0, 1
    }
    dx, dy = dx/d*width, dy/d*width
    i := uint32(len(g.vertices))
    for _, v := range [4][4]float32{
        {ax - dx - dy, ay - dy + dx, 0, 0}, {ax - dx + dy, ay - dy - dx, 0, 64},
        {bx + dx - dy, by + dy + dx, 64, 0}, {bx + dx + dy, by + dy - dx, 64, 64},
    } {
        g.vertices = append(g.vertices, ebiten.Vertex{
            DstX: v[0], DstY: v[1], SrcX: v[2], SrcY: v[3],
            ColorR: c.R * strength, ColorG: c.G * strength, ColorB: c.B * strength, ColorA: 0,
        })
    }
    g.indices = append(g.indices, i, i+1, i+2, i+1, i+2, i+3)
}

// line adds a beam between two points of the world. Its width is that of the end that is farther away.
func (g *glow) line(s *stage, a, b tetra3d.Vector3, width float32, c tetra3d.Color4, strength float32) {
    ax, ay, as, ok1 := s.project(a)
    bx, by, bs, ok2 := s.project(b)
    if ok1 && ok2 {
        g.patch(ax, ay, bx, by, width*min(as, bs), c, strength)
    }
}

func (g *glow) dot(s *stage, at tetra3d.Vector3, size float32, c tetra3d.Color4, strength float32) {
    if x, y, unit, ok := s.project(at); ok {
        g.patch(x, y, x, y, size*unit, c, strength)
    }
}

// flush draws what was collected on dst.
func (g *glow) flush(dst *ebiten.Image) {
    op := &ebiten.DrawTrianglesOptions{Blend: ebiten.BlendLighter, Filter: ebiten.FilterLinear, ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha}
    dst.DrawTriangles32(g.vertices, g.indices, g.spot, op)
    g.vertices, g.indices = g.vertices[:0], g.indices[:0]
}

func (g *glow) draw(dst *ebiten.Image, s *stage) {
    for _, p := range g.sparks {
        fade := 1 - p.age/p.life
        g.line(s, p.at, p.at.Sub(p.speed.Scale(0.035)), p.size, p.color, fade*fade*1.3)
    }
    for _, b := range g.bolts {
        fade := 1 - b.age/b.life
        if b.straight {
            g.line(s, b.from, b.to, b.width*(0.5+fade), b.color, fade)
            g.line(s, b.from, b.to, b.width*0.35*fade, col(1, 1, 1), fade)
            continue
        }
        const parts = 9
        for branch := range 2 {
            last := b.from
            for i := 1; i <= parts; i++ {
                t := float32(i) / parts
                p := b.from.Add(b.to.Sub(b.from).Scale(t))
                p.Y += 1.5 * t * (1 - t) * 2
                if i < parts {
                    p = p.Add(vec(rand.Float32()-0.5, rand.Float32()-0.5, rand.Float32()-0.5).Scale(0.55))
                }
                g.line(s, last, p, b.width, b.color, fade)
                if branch == 0 {
                    g.line(s, last, p, b.width*0.3, col(1, 1, 1), fade)
                }
                last = p
            }
        }
    }
    for _, w := range g.waves {
        t := w.age / w.life
        r := w.reach * (1 - (1-t)*(1-t)*(1-t))
        const parts = 56
        last := w.at.Add(vec(r, 0, 0))
        for i := 1; i <= parts; i++ {
            sin, cos := math.Sincos(float64(i) / parts * 2 * math.Pi)
            p := w.at.Add(vec(r*float32(cos), 0, r*float32(sin)))
            g.line(s, last, p, 0.1+0.3*t, w.color, (1-t)*0.8)
            last = p
        }
    }
    g.flush(dst)
}
