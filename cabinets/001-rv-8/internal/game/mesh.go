package game

import (
    "image"
    "image/color"
    "math"

    "github.com/hajimehoshi/ebiten/v2"
)

// mesh collects lines that move and draws all of them at once. The lines may bend, but not sharply.
type mesh struct {
    c        canvas
    vertices []ebiten.Vertex
    indices  []uint32
    points   [][2]float32 // the line that is being made
}

// white is one pixel in the middle of a larger picture, so that nothing else gets in at its edge.
var white = func() *ebiten.Image {
    img := ebiten.NewImage(3, 3)
    img.Fill(color.White)
    return img.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
}()

// begin empties the mesh. It returns it for lines on c.
func (m *mesh) begin(c canvas) *mesh {
    m.c, m.vertices, m.indices, m.points = c, m.vertices[:0], m.indices[:0], m.points[:0]
    return m
}

// to adds a point to the line, in the units of the design.
func (m *mesh) to(x, y float32) { m.points = append(m.points, [2]float32{x, y}) }

// direction returns the way from one point to another, one unit long.
func direction(a, b [2]float32) (x, y float32) {
    x, y = b[0]-a[0], b[1]-a[1]
    d := max(1e-6, float32(math.Hypot(float64(x), float64(y))))
    return x / d, y / d
}

// stroke ends the line. Its two ends are round.
func (m *mesh) stroke(width float32, col color.NRGBA) {
    points := m.points
    m.points = points[:0]
    last := len(points) - 1
    if last < 1 {
        return
    }
    first := len(m.vertices)
    half := width * m.c.scale / 2
    // across adds the four points across the line: the middle has the full color, and it fades out over one pixel
    across := func(x, y, dx, dy, half float32) {
        x, y = m.c.x+x*m.c.scale, m.c.y+y*m.c.scale
        full := min(1, 2*half)
        for _, side := range [4][2]float32{{-max(half, 0.5) - 0.5, 0}, {-max(half, 0.5) + 0.5, full}, {max(half, 0.5) - 0.5, full}, {max(half, 0.5) + 0.5, 0}} {
            m.vertices = append(m.vertices, ebiten.Vertex{
                DstX: x - dy*side[0], DstY: y + dx*side[0], SrcX: 1.5, SrcY: 1.5,
                ColorR: float32(col.R) / 255, ColorG: float32(col.G) / 255, ColorB: float32(col.B) / 255, ColorA: float32(col.A) / 255 * side[1],
            })
        }
    }
    // end makes a half circle that gets narrower away from the line
    const steps = 4
    end := func(p [2]float32, dx, dy, way float32, i int) {
        sin, cos := math.Sincos(float64(i) / steps * math.Pi / 2)
        d := way * width / 2 * float32(sin)
        across(p[0]+dx*d, p[1]+dy*d, dx, dy, half*float32(cos))
    }
    dx, dy := direction(points[0], points[1])
    for i := steps; i > 0; i-- {
        end(points[0], dx, dy, -1, i)
    }
    for i, p := range points {
        dx, dy = direction(points[max(0, i-1)], points[min(last, i+1)])
        across(p[0], p[1], dx, dy, half)
    }
    for i := 1; i <= steps; i++ {
        end(points[last], dx, dy, 1, i)
    }
    for i := uint32(first); int(i)+4 < len(m.vertices); i += 4 {
        for j := i; j < i+3; j++ {
            m.indices = append(m.indices, j, j+1, j+4, j+1, j+5, j+4)
        }
    }
}

// line adds a straight line.
func (m *mesh) line(width float32, col color.NRGBA, x1, y1, x2, y2 float32) {
    m.to(x1, y1)
    m.to(x2, y2)
    m.stroke(width, col)
}

// arc adds a part of a circle, like canvas.arc.
func (m *mesh) arc(x, y, r float32, from, to float64, width float32, col color.NRGBA) {
    n := 2 + int(math.Abs(to-from)*48)
    for i := range n + 1 {
        sin, cos := math.Sincos((from + (to-from)*float64(i)/float64(n)) * 2 * math.Pi)
        m.to(x+r*float32(sin), y-r*float32(cos))
    }
    m.stroke(width, col)
}

// corner adds the corner b on the way from a to c, as a part of a circle with the radius r.
func (m *mesh) corner(a, b, c [2]float32, r float32) {
    x1, y1 := direction(b, a)
    x2, y2 := direction(b, c)
    // The angle between the two ways, and how far from the corner the circle touches them
    half := math.Acos(float64(max(-1, min(1, x1*x2+y1*y2)))) / 2
    if half > 1.5 { // almost straight
        m.to(b[0], b[1])
        return
    }
    far := r / float32(math.Tan(half))
    mx, my := direction([2]float32{}, [2]float32{x1 + x2, y1 + y2})
    cx, cy := b[0]+mx*r/float32(math.Sin(half)), b[1]+my*r/float32(math.Sin(half))
    from := math.Atan2(float64(b[1]+y1*far-cy), float64(b[0]+x1*far-cx))
    to := math.Atan2(float64(b[1]+y2*far-cy), float64(b[0]+x2*far-cx))
    by := math.Remainder(to-from, 2*math.Pi)
    const steps = 6
    for i := range steps + 1 {
        sin, cos := math.Sincos(from + by*float64(i)/steps)
        m.to(cx+r*float32(cos), cy+r*float32(sin))
    }
}

// draw puts all lines on the screen.
func (m *mesh) draw() {
    if len(m.indices) > 0 {
        m.c.dst.DrawTriangles32(m.vertices, m.indices, white, nil)
    }
}
