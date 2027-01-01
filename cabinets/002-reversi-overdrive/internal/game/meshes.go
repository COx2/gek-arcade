package game

import (
    "math"

    "github.com/solarlune/tetra3d"
)

// builder collects flat and smooth surfaces and turns them into a mesh. Every vertex carries its color.
type builder struct {
    vertices []tetra3d.VertexInfo
    indices  []int
}

func (b *builder) vertex(p, normal tetra3d.Vector3, c tetra3d.Color4) int {
    v := tetra3d.NewVertex(p.X, p.Y, p.Z, 0, 0)
    n := normal.Unit()
    v.NormalX, v.NormalY, v.NormalZ = n.X, n.Y, n.Z
    v.Colors = append(v.Colors, c)
    b.vertices = append(b.vertices, v)
    return len(b.vertices) - 1
}

// triangle adds three vertices so that the front is on the side of their normals.
func (b *builder) triangle(i, j, k int) {
    at := func(i int) tetra3d.Vector3 {
        return vec(b.vertices[i].X, b.vertices[i].Y, b.vertices[i].Z)
    }
    normal := vec(b.vertices[i].NormalX, b.vertices[i].NormalY, b.vertices[i].NormalZ).
        Add(vec(b.vertices[j].NormalX, b.vertices[j].NormalY, b.vertices[j].NormalZ))
    if at(j).Sub(at(i)).Cross(at(k).Sub(at(i))).Dot(normal) < 0 {
        j, k = k, j
    }
    b.indices = append(b.indices, i, j, k)
}

// quad adds a flat surface with four corners in a circle.
func (b *builder) quad(p [4]tetra3d.Vector3, normal tetra3d.Vector3, c [4]tetra3d.Color4) {
    var v [4]int
    for i := range p {
        v[i] = b.vertex(p[i], normal, c[i])
    }
    b.triangle(v[0], v[1], v[2])
    b.triangle(v[0], v[2], v[3])
}

func (b *builder) mesh(name string, shadeless bool) *tetra3d.Mesh {
    m := tetra3d.NewMesh(name)
    material := tetra3d.NewMaterial(name)
    material.Shadeless = shadeless
    material.Fogless = true
    part := m.AddMeshPart(material)
    m.AddVertices(b.vertices...)
    part.AddTriangles(b.indices...)
    m.VertexActiveColorChannel = 0
    m.UpdateBounds()
    return m
}

func vec(x, y, z float32) tetra3d.Vector3 { return tetra3d.NewVector3(x, y, z) }

func col(r, g, b float32) tetra3d.Color4 { return tetra3d.NewColor4(r, g, b, 1) }

// ring is one step of a shape that is turned like on a lathe.
type ring struct {
    radius, y float32
    color     tetra3d.Color4
}

// lathe turns the rings around the y axis. Between two rings with the same place, the color changes sharply.
func lathe(name string, sides int, rings []ring) *tetra3d.Mesh {
    var b builder
    for r := 0; r+1 < len(rings); r++ {
        lower, upper := rings[r], rings[r+1]
        dr, dy := upper.radius-lower.radius, upper.y-lower.y
        if dr == 0 && dy == 0 {
            continue
        }
        // At right angles to the slope. Faces look up in the upper half and down in the lower half, and walls look out
        nr, ny := -dy, dr
        if dr != 0 && ny*(lower.y+upper.y) < 0 || dr == 0 && nr < 0 {
            nr, ny = -nr, -ny
        }
        var at [2][]int
        for i := range sides {
            sin, cos := math.Sincos(float64(i) / float64(sides) * 2 * math.Pi)
            s, c := float32(sin), float32(cos)
            normal := vec(nr*c, ny, nr*s)
            at[0] = append(at[0], b.vertex(vec(lower.radius*c, lower.y, lower.radius*s), normal, lower.color))
            at[1] = append(at[1], b.vertex(vec(upper.radius*c, upper.y, upper.radius*s), normal, upper.color))
        }
        for i := range sides {
            j := (i + 1) % sides
            if lower.radius > 0 {
                b.triangle(at[0][i], at[0][j], at[1][i])
            }
            if upper.radius > 0 {
                b.triangle(at[1][i], at[1][j], at[0][j])
            }
        }
    }
    return b.mesh(name, false)
}

const (
    discRadius = 0.41
    discHeight = 0.2
)

// discMesh has a dark face on top and a bright one below, each with a neon line.
func discMesh() *tetra3d.Mesh {
    dark, darker := col(0.10, 0.07, 0.17), col(0.05, 0.03, 0.10)
    violet := col(0.75, 0.25, 1.6)
    white, cream := col(0.66, 0.63, 0.60), col(0.55, 0.50, 0.44)
    gold := col(1.1, 0.5, 0.06)
    const r, h = discRadius, discHeight / 2
    return lathe("disc", 22, []ring{
        {0, h * 0.72, darker}, {r * 0.52, h * 0.78, dark}, {r * 0.52, h * 0.78, violet}, {r * 0.62, h, violet},
        {r * 0.62, h, dark}, {r * 0.9, h, dark}, {r, h * 0.45, darker}, {r, 0, dark},
        {r, 0, cream}, {r, -h * 0.45, cream}, {r * 0.9, -h, white},
        {r * 0.62, -h, white}, {r * 0.62, -h, gold}, {r * 0.52, -h * 0.78, gold}, {r * 0.52, -h * 0.78, white}, {0, -h * 0.72, cream},
    })
}

// boxMesh is a box that stands on y = 0, with slanted edges on top.
func boxMesh(name string, w, h, edge float32, top, side, foot tetra3d.Color4) *tetra3d.Mesh {
    var b builder
    r, in := w/2, w/2-edge
    corners := [4][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
    at := func(i int, r, y float32) tetra3d.Vector3 { return vec(corners[i%4][0]*r, y, corners[i%4][1]*r) }
    b.quad([4]tetra3d.Vector3{at(0, in, h), at(1, in, h), at(2, in, h), at(3, in, h)}, vec(0, 1, 0), [4]tetra3d.Color4{top, top, top, top})
    for i := range 4 {
        out := at(i, 1, 0).Add(at(i+1, 1, 0))
        b.quad([4]tetra3d.Vector3{at(i, in, h), at(i+1, in, h), at(i+1, r, h-edge), at(i, r, h-edge)},
            out.Add(vec(0, 2, 0)), [4]tetra3d.Color4{side, side, side, side})
        b.quad([4]tetra3d.Vector3{at(i, r, h-edge), at(i+1, r, h-edge), at(i+1, r, 0), at(i, r, 0)},
            out, [4]tetra3d.Color4{side, side, foot, foot})
    }
    return b.mesh(name, false)
}

// frameMesh is a flat square frame that lies on y = 0.
func frameMesh(name string, outer, inner float32, c tetra3d.Color4) *tetra3d.Mesh {
    var b builder
    corners := [4][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
    at := func(i int, r float32) tetra3d.Vector3 { return vec(corners[i%4][0]*r, 0, corners[i%4][1]*r) }
    for i := range 4 {
        b.quad([4]tetra3d.Vector3{at(i, outer), at(i+1, outer), at(i+1, inner), at(i, inner)}, vec(0, 1, 0), [4]tetra3d.Color4{c, c, c, c})
    }
    return b.mesh(name, true)
}

// gemMesh is an octahedron.
func gemMesh(name string, r, h float32, a, c tetra3d.Color4) *tetra3d.Mesh {
    var b builder
    for i := range 4 {
        s0, c0 := math.Sincos(float64(i) * math.Pi / 2)
        s1, c1 := math.Sincos(float64(i+1) * math.Pi / 2)
        p, q := vec(r*float32(c0), 0, r*float32(s0)), vec(r*float32(c1), 0, r*float32(s1))
        for _, end := range []float32{h, -h} {
            tip := vec(0, end, 0)
            n := p.Add(q).Add(tip)
            b.triangle(b.vertex(p, n, a), b.vertex(q, n, a), b.vertex(tip, n, c))
        }
    }
    return b.mesh(name, false)
}

// hoopMesh is a thin ring around the y axis, made of separate plates.
func hoopMesh(name string, r float32, c tetra3d.Color4) *tetra3d.Mesh {
    var b builder
    const plates = 40
    for i := range plates {
        if i%5 == 4 {
            continue // a gap shows that it turns
        }
        a0, a1 := float64(i)/plates*2*math.Pi, (float64(i)+0.86)/plates*2*math.Pi
        at := func(a float64, r, y float32) tetra3d.Vector3 {
            sin, cos := math.Sincos(a)
            return vec(r*float32(cos), y, r*float32(sin))
        }
        out := at((a0+a1)/2, 1, 0)
        dim := tetra3d.NewColor4(c.R*0.35, c.G*0.35, c.B*0.35, 1)
        for _, side := range []float32{1, -1} {
            b.quad([4]tetra3d.Vector3{at(a0, r, 0.22), at(a1, r, 0.22), at(a1, r, -0.22), at(a0, r, -0.22)},
                out.Scale(side), [4]tetra3d.Color4{c, c, dim, dim})
        }
    }
    return b.mesh(name, true)
}
