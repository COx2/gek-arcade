package game

import (
    "github.com/hajimehoshi/ebiten/v2"
)

// screenEffects are the shaders that work on the whole picture.
type screenEffects struct {
    sky, bright, blur, lens *ebiten.Shader
    picture                 *ebiten.Image
    small, tiny             [2]*ebiten.Image
}

const skyShader = `//kage:unit pixels
package main

var Time float
var Heat float
var Side float // 0 for black, 1 for white
var Size vec2

func hash(p vec2) float {
    return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453)
}

func smooth(p vec2) float {
    i, f := floor(p), fract(p)
    f = f * f * (3 - 2*f)
    return mix(mix(hash(i), hash(i+vec2(1, 0)), f.x), mix(hash(i+vec2(0, 1)), hash(i+vec2(1, 1)), f.x), f.y)
}

func clouds(p vec2) float {
    v, a := 0.0, 0.5
    for i := 0; i < 5; i++ {
        v += a * smooth(p)
        p = mat2(1.6, 1.2, -1.2, 1.6) * p
        a *= 0.5
    }
    return v
}

func Fragment(dst vec4, src vec2, color vec4) vec4 {
    p := (dst.xy - imageDstOrigin() - Size/2) / Size.y
    r, a := length(p), atan2(p.y, p.x)
    // A whirlpool of clouds, seen from above
    swirl := a + 0.9/(r+0.25) + Time*0.12
    q := vec2(cos(swirl), sin(swirl)) * (r*2.2 + 0.4)
    n := clouds(q*2.3 + vec2(Time*0.05, 0))
    m := clouds(q*4.1 - vec2(0, Time*0.09) + n)
    cold := mix(vec3(0.02, 0.01, 0.09), vec3(0.42, 0.08, 0.85), n)
    hot := mix(vec3(0.07, 0.01, 0.05), vec3(1.0, 0.36, 0.10), n)
    c := mix(cold, hot, Side) * (0.25 + 0.95*m*m*(0.6+Heat))
    c += vec3(0.05, 0.35, 0.45) * pow(m, 5) * (1 + 3*Heat)
    // Rays from the middle
    rays := smooth(vec2(a*9, Time*0.7)) * smooth(vec2(a*23+4, Time*-0.4))
    c += mix(vec3(0.5, 0.2, 1), vec3(1, 0.6, 0.2), Side) * rays * Heat * 0.55 * (1 - clamp(r, 0, 1))
    // Stars
    cell := floor((dst.xy - imageDstOrigin()) / 7)
    star := step(0.9965, hash(cell)) * (0.5 + 0.5*sin(Time*3+hash(cell+9)*40))
    c += vec3(star) * (1 - 0.7*m)
    return vec4(c*(1-0.35*r), 1)
}
`

const brightShader = `//kage:unit pixels
package main

func Fragment(dst vec4, src vec2, color vec4) vec4 {
    c := imageSrc0At(src).rgb
    light := max(c.r, max(c.g, c.b))
    return vec4(c*smoothstep(0.55, 1, light), 1)
}
`

const blurShader = `//kage:unit pixels
package main

var Step vec2

func Fragment(dst vec4, src vec2, color vec4) vec4 {
    c := imageSrc0At(src).rgb * 0.227
    c += (imageSrc0At(src+Step*1).rgb + imageSrc0At(src-Step*1).rgb) * 0.1946
    c += (imageSrc0At(src+Step*2).rgb + imageSrc0At(src-Step*2).rgb) * 0.1216
    c += (imageSrc0At(src+Step*3).rgb + imageSrc0At(src-Step*3).rgb) * 0.0541
    c += (imageSrc0At(src+Step*4).rgb + imageSrc0At(src-Step*4).rgb) * 0.0162
    return vec4(c, 1)
}
`

// The lens splits the colors, blurs towards the middle, and darkens the corners.
const lensShader = `//kage:unit pixels
package main

var Split float
var Zoom float
var Flash vec3
var Time float
var Middle vec2

func Fragment(dst vec4, src vec2, color vec4) vec4 {
    origin, size := imageSrc0Origin(), imageSrc0Size()
    low, high := origin+0.5, origin+size-0.5
    d := (src - origin - size/2) / size.y
    c := vec3(0)
    away := src - origin - Middle
    for i := 0; i < 6; i++ {
        at := src - away*Zoom*float(i)/6
        shift := d * Split * (1 + float(i)*0.1)
        c.r += imageSrc0At(clamp(at+shift, low, high)).r
        c.g += imageSrc0At(clamp(at, low, high)).g
        c.b += imageSrc0At(clamp(at-shift, low, high)).b
    }
    c /= 6
    c += Flash * (1.1 - 0.6*dot(d, d))
    c *= 1 - 0.42*dot(d, d)
    c *= 0.975 + 0.025*sin((src.y-origin.y)*2.1)
    return vec4(c, 1)
}
`

func newScreenEffects() *screenEffects {
    compile := func(source string) *ebiten.Shader {
        s, err := ebiten.NewShader([]byte(source))
        if err != nil {
            panic(err) // the source is part of the program, so this can't happen after the first start
        }
        return s
    }
    e := &screenEffects{sky: compile(skyShader), bright: compile(brightShader), blur: compile(blurShader), lens: compile(lensShader)}
    e.picture = ebiten.NewImage(Width, Height)
    for i := range 2 {
        e.small[i] = ebiten.NewImage(Width/4, Height/4)
        e.tiny[i] = ebiten.NewImage(Width/16, Height/16)
    }
    return e
}

func (e *screenEffects) drawSky(time, heat, side float64) {
    e.picture.DrawRectShader(Width, Height, e.sky, &ebiten.DrawRectShaderOptions{Uniforms: map[string]any{
        "Time": float32(time), "Heat": float32(heat), "Side": float32(side), "Size": []float32{Width, Height},
    }})
}

// bloom lets bright parts shine over their surroundings.
func (e *screenEffects) bloom(strength float32) {
    shrink := func(to, from *ebiten.Image) {
        var op ebiten.DrawImageOptions
        op.GeoM.Scale(float64(to.Bounds().Dx())/float64(from.Bounds().Dx()), float64(to.Bounds().Dy())/float64(from.Bounds().Dy()))
        op.Filter = ebiten.FilterLinear
        op.Blend = ebiten.BlendCopy
        to.DrawImage(from, &op)
    }
    shader := func(to, from *ebiten.Image, s *ebiten.Shader, uniforms map[string]any) {
        op := &ebiten.DrawRectShaderOptions{Uniforms: uniforms, Blend: ebiten.BlendCopy}
        op.Images[0] = from
        to.DrawRectShader(from.Bounds().Dx(), from.Bounds().Dy(), s, op)
    }
    soften := func(pair [2]*ebiten.Image) {
        for range 2 {
            shader(pair[1], pair[0], e.blur, map[string]any{"Step": []float32{1, 0}})
            shader(pair[0], pair[1], e.blur, map[string]any{"Step": []float32{0, 1}})
        }
    }
    shrink(e.small[1], e.picture)
    shader(e.small[0], e.small[1], e.bright, nil)
    shrink(e.tiny[0], e.small[0])
    soften(e.small)
    soften(e.tiny)
    for _, from := range []*ebiten.Image{e.small[0], e.tiny[0]} {
        var op ebiten.DrawImageOptions
        op.GeoM.Scale(float64(Width)/float64(from.Bounds().Dx()), float64(Height)/float64(from.Bounds().Dy()))
        op.Filter = ebiten.FilterLinear
        op.Blend = ebiten.BlendLighter
        op.ColorScale.Scale(strength, strength, strength, 0)
        e.picture.DrawImage(from, &op)
    }
}

// finish puts the picture on the screen.
func (e *screenEffects) finish(screen *ebiten.Image, split, zoom, time float64, flash [3]float32, x, y float32) {
    op := &ebiten.DrawRectShaderOptions{Uniforms: map[string]any{
        "Split": float32(split), "Zoom": float32(zoom), "Time": float32(time), "Flash": flash[:], "Middle": []float32{x, y},
    }}
    op.Images[0] = e.picture
    screen.DrawRectShader(Width, Height, e.lens, op)
}
