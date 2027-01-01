package game

import (
    "math"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/solarlune/tetra3d"
)

const (
    pillars = 30
    shards  = 110
    fine    = 2 // the 3D picture is this much larger than the screen, for smooth edges
)

// stage holds everything that Tetra3D draws.
type stage struct {
    scene  *tetra3d.Scene
    camera *tetra3d.Camera
    view   tetra3d.Matrix4 // from the world to the screen, for the 2D effects

    tiles   [64]*tetra3d.Model
    discs   [64]*tetra3d.Model
    gems    [64]*tetra3d.Model
    pillars [pillars]*tetra3d.Model
    shards  [shards]*tetra3d.Model
    hoops   [3]*tetra3d.Model
    tilt    float64 // of the hoops
    slab    *tetra3d.Model
    frame   *tetra3d.Model // the square you point at
    flash   *tetra3d.PointLight
}

func newStage() *stage {
    s := &stage{scene: tetra3d.NewScene("arena"), camera: tetra3d.NewCamera("camera", Width*fine, Height*fine)}
    s.camera.SetFieldOfView(50)
    s.camera.SetNear(0.5)
    s.camera.SetFar(90)
    root, world := s.scene.Root, s.scene.World
    world.FogOn = false
    world.ClearColor = tetra3d.NewColor4(0, 0, 0, 0)
    world.AmbientLight.SetColor(tetra3d.NewColor4(0.75, 0.7, 1, 1))
    world.AmbientLight.SetEnergy(0.55)

    sun := tetra3d.NewDirectionalLight("sun", 1, 0.93, 0.85, 0.75)
    sun.SetLocalRotation(tetra3d.NewMatrix4LookAt(vec(0, 0, 0), vec(-3, 6, 4), tetra3d.WorldUp))
    rim := tetra3d.NewDirectionalLight("rim", 0.35, 0.5, 1, 0.6)
    rim.SetLocalRotation(tetra3d.NewMatrix4LookAt(vec(0, 0, 0), vec(4, 2, -6), tetra3d.WorldUp))
    s.flash = tetra3d.NewPointLight("flash", 1, 0.8, 0.5, 0)
    s.flash.SetRange(9)
    root.AddChildren(sun, rim, s.flash, s.camera)

    // Models with the same mesh are drawn together, which is much faster
    group := func(name string, mesh *tetra3d.Mesh, models []*tetra3d.Model) {
        owner := tetra3d.NewModel(name, mesh)
        owner.FrustumCulling = false
        root.AddChildren(owner)
        for i := range models {
            models[i] = tetra3d.NewModel(name, mesh)
            root.AddChildren(models[i])
        }
        if err := owner.DynamicBatchAdd(mesh.MeshParts[0], models...); err != nil {
            panic(err) // the numbers of triangles are fixed, so the tests would find this
        }
    }
    top, side := col(0.10, 0.30, 0.27), col(0.10, 0.75, 0.62)
    group("tile", boxMesh("tile", 0.96, 0.3, 0.05, top, side, col(0.02, 0.10, 0.12)), s.tiles[:])
    group("disc", discMesh(), s.discs[:])
    group("gem", gemMesh("gem", 0.13, 0.22, col(0.3, 1.5, 1.3), col(0.9, 2, 1.8)), s.gems[:])
    group("pillar", boxMesh("pillar", 0.8, 1, 0.1, col(1.5, 0.5, 1.7), col(0.25, 0.12, 0.45), col(0.02, 0.02, 0.06)), s.pillars[:])
    group("shard", gemMesh("shard", 0.12, 0.2, col(0.5, 0.4, 0.8), col(1.2, 1.1, 1.5)), s.shards[:])
    for i, c := range []tetra3d.Color4{col(0.2, 1.3, 1.5), col(1.5, 0.35, 1.2), col(1.6, 0.8, 0.2)} {
        s.hoops[i] = tetra3d.NewModel("hoop", hoopMesh("hoop", 10.5+float32(i)*1.6, c))
        root.AddChildren(s.hoops[i])
    }
    s.slab = tetra3d.NewModel("slab", boxMesh("slab", 9, 0.7, 0.18, col(0.07, 0.06, 0.13), col(0.35, 0.12, 0.6), col(0.02, 0.01, 0.05)))
    s.frame = tetra3d.NewModel("frame", frameMesh("frame", 0.5, 0.42, col(1.8, 1.5, 0.5)))
    edge := tetra3d.NewModel("edge", frameMesh("edge", 4.28, 4.2, col(0.6, 0.25, 1.5)))
    s.slab.AddChildren(edge)
    edge.SetLocalPosition(0, 0.71, 0)
    root.AddChildren(s.slab, s.frame)
    return s
}

// look points the camera at target.
func (s *stage) look(from, target tetra3d.Vector3, roll float64) {
    s.camera.SetLocalPositionVec(from)
    up := vec(float32(math.Sin(roll)), float32(math.Cos(roll)), 0)
    s.camera.SetLocalRotation(tetra3d.NewMatrix4LookAt(target, from, up)) // a camera looks back along its z axis
    s.view = s.camera.ViewMatrix().Mult(s.camera.Projection())
}

// project returns where a point of the world is on the screen, and how large one unit is there. It's false for points
// behind the camera.
func (s *stage) project(p tetra3d.Vector3) (x, y, size float32, ok bool) {
    m := &s.view
    cx := m[0][0]*p.X + m[1][0]*p.Y + m[2][0]*p.Z + m[3][0]
    cy := m[0][1]*p.X + m[1][1]*p.Y + m[2][1]*p.Z + m[3][1]
    cw := m[0][3]*p.X + m[1][3]*p.Y + m[2][3]*p.Z + m[3][3]
    if cw < 0.3 {
        return 0, 0, 0, false
    }
    // Tetra3D's view goes from -0.5 to 0.5
    up := vec(m[0][1], m[1][1], m[2][1]).Magnitude()
    return (cx/cw + 0.5) * Width, (0.5 - cy/cw) * Height, up * Height / cw, true
}

// draw renders the scene and puts it on dst.
func (s *stage) draw(dst *ebiten.Image) {
    s.camera.Clear()
    s.camera.RenderScene(s.scene)
    var op ebiten.DrawImageOptions
    op.GeoM.Scale(1.0/fine, 1.0/fine)
    op.Filter = ebiten.FilterLinear
    dst.DrawImage(s.camera.ColorTexture(), &op)
}
