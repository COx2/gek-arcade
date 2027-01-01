package game

import (
    "image/color"
    "strings"

    "github.com/hajimehoshi/ebiten/v2/vector"
)

// The letters are single lines like those of a pen plotter. Each glyph is its width and its strokes, on a grid where
// capital height is 6 and the baseline is at 6. All text is in lower case.
var glyphs = map[rune]struct {
    width   float32
    strokes string
}{
    'a':  {4, "0,2 4,2 4,6 0,6 0,4 4,4"},
    'b':  {4, "0,0 0,6 4,6 4,2 0,2"},
    'c':  {3.6, "3.6,2 0,2 0,6 3.6,6"},
    'd':  {4, "4,0 4,6 0,6 0,2 4,2"},
    'e':  {4, "0,4 4,4 4,2 0,2 0,6 3.6,6"},
    'f':  {2.6, "2.6,0 0.8,0 0.8,6|0,2 2.6,2"},
    'g':  {4, "4,6 0,6 0,2 4,2 4,8 0.4,8"},
    'h':  {4, "0,0 0,6|0,2 4,2 4,6"},
    'i':  {0, "0,2 0,6|0,0 0,0.1"},
    'j':  {1.2, "1.2,2 1.2,8 0,8|1.2,0 1.2,0.1"},
    'k':  {3.6, "0,0 0,6|3.4,2 0,4.3|1.4,3.5 3.6,6"},
    'l':  {1.4, "0,0 0,6 1.4,6"},
    'm':  {6, "0,6 0,2 6,2 6,6|3,2 3,6"},
    'n':  {4, "0,6 0,2 4,2 4,6"},
    'o':  {4, "2,2 4,2 4,6 0,6 0,2 2,2"},
    'p':  {4, "0,8 0,2 4,2 4,6 0,6"},
    'q':  {4, "4,8 4,2 0,2 0,6 4,6"},
    'r':  {2.8, "0,6 0,2 2.8,2"},
    's':  {3.6, "3.6,2 0,2 0,4 3.6,4 3.6,6 0,6"},
    't':  {2.8, "0.8,0 0.8,6 2.8,6|0,2 2.8,2"},
    'u':  {4, "0,2 0,6 4,6 4,2"},
    'v':  {4, "0,2 2,6 4,2"},
    'w':  {6, "0,2 0,6 6,6 6,2|3,2 3,6"},
    'x':  {3.6, "0,2 3.6,6|3.6,2 0,6"},
    'y':  {4, "0,2 0,6 4,6|4,2 4,8 0.4,8"},
    'z':  {3.6, "0,2 3.6,2 0,6 3.6,6"},
    '0':  {4, "2,0 4,0 4,6 0,6 0,0 2,0"},
    '1':  {4, "1,0 2.4,0 2.4,6"},
    '2':  {4, "0,0 4,0 4,3 0,3 0,6 4,6"},
    '3':  {4, "0,0 4,0 4,6 0,6|1,3 4,3"},
    '4':  {4, "0,0 0,3.6 4,3.6|4,0 4,6"},
    '5':  {4, "4,0 0,0 0,3 4,3 4,6 0,6"},
    '6':  {4, "4,0 0,0 0,6 4,6 4,3 0,3"},
    '7':  {4, "0,0 4,0 4,2 1.8,6"},
    '8':  {4, "2,0 4,0 4,6 0,6 0,0 2,0|0,3 4,3"},
    '9':  {4, "4,3 0,3 0,0 4,0 4,6 0,6"},
    '-':  {2.6, "0,3.8 2.6,3.8"},
    '+':  {3, "0,4 3,4|1.5,2.5 1.5,5.5"},
    '/':  {2.6, "2.6,0 0,6.6"},
    '.':  {0, "0,6 0,5.95"},
    ',':  {0.6, "0.6,5.8 0,7.2"},
    ':':  {0, "0,2.4 0,2.5|0,5.6 0,5.7"},
    '!':  {0, "0,0 0,4|0,5.95 0,6"},
    '?':  {3.6, "0,0 3.6,0 3.6,3 1.8,3 1.8,4.2|1.8,5.95 1.8,6"},
    '\'': {0, "0,0 0,1.4"},
}

const between = 1.7 // the space between letters

// textWidth returns the width of a line of text that is size high.
func textWidth(s string, size float32) float32 {
    w := float32(-between)
    for _, r := range strings.ToLower(s) {
        if r == ' ' {
            w += 3.4
            continue
        }
        w += glyphs[r].width + between
    }
    return w * size / 6
}

// text writes a line. y is the top of the capitals, and size is their height. align is 0 for left, 0.5 for the middle
// and 1 for right. weight is the thickness of the line.
func (c canvas) text(s string, x, y, size, align, weight float32, col color.Color) {
    x -= textWidth(s, size) * align
    u := size / 6
    p := c.path()
    for _, r := range strings.ToLower(s) {
        if r == ' ' {
            x += 3.4 * u
            continue
        }
        g := glyphs[r]
        for stroke := range strings.SplitSeq(g.strokes, "|") {
            var points [][2]float32
            for pair := range strings.FieldsSeq(stroke) {
                a, b, _ := strings.Cut(pair, ",")
                points = append(points, [2]float32{x + number(a)*u, y + number(b)*u})
            }
            last := len(points) - 1
            p.move(points[0][0], points[0][1])
            for i := 1; i < last; i++ { // round corners
                x1, y1 := p.at(points[i][0], points[i][1])
                x2, y2 := p.at(points[i+1][0], points[i+1][1])
                p.ArcTo(x1, y1, x2, y2, 0.95*u*c.scale)
            }
            p.line(points[last][0], points[last][1])
        }
        x += (g.width + between) * u
    }
    vector.StrokePath(c.dst, &p.Path, &vector.StrokeOptions{
        Width: weight * c.scale, LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound,
    }, options(col))
}

// number reads the small numbers of the glyphs.
func number(s string) float32 {
    whole, part, _ := strings.Cut(s, ".")
    n, unit := float32(0), float32(1)
    for _, r := range whole + part {
        n = n*10 + float32(r-'0')
    }
    for range part {
        unit *= 10
    }
    return n / unit
}
