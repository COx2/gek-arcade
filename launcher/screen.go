package main

import (
    "bytes"
    _ "embed"
    "fmt"
    "image/color"
    "strings"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/inpututil"
    "github.com/hajimehoshi/ebiten/v2/text/v2"
    "github.com/hajimehoshi/ebiten/v2/vector"
)

const (
    width, height = 960, 640

    fontSize   = 24
    lineHeight = 32
    margin     = 32
    listTop    = 104
    listWidth  = 400
    detailX    = margin + listWidth + 32
    footerY    = height - 48
    rows       = (footerY - listTop) / lineHeight // games that fit on the screen
)

var (
    back   = color.RGBA{0x15, 0x18, 0x1b, 0xff}
    panel  = color.RGBA{0x2a, 0x30, 0x36, 0xff}
    ink    = color.RGBA{0xf1, 0xf1, 0xef, 0xff}
    muted  = color.RGBA{0x9a, 0xa0, 0xa6, 0xff}
    gold   = color.RGBA{0xff, 0xc8, 0x3d, 0xff}
    red    = color.RGBA{0xff, 0x7a, 0x6b, 0xff}
    letter = &text.GoTextFace{Source: font(), Size: fontSize}
)

// DotGothic16 covers Japanese, too, because names of games and errors of the system may be in Japanese.
//
//go:embed fonts/DotGothic16-Regular.ttf
var fontFile []byte

func font() *text.GoTextFaceSource {
    s, err := text.NewGoTextFaceSource(bytes.NewReader(fontFile))
    if err != nil {
        panic(err) // the file is part of the program, so this can't happen after the tests
    }
    return s
}

// screen implements ebiten.Game.
type screen struct{ menu *menu }

func (s *screen) Layout(int, int) (int, int) { return width, height }

func (s *screen) Update() error {
    m := s.menu
    m.update()
    switch {
    case pressed(ebiten.KeyArrowUp):
        m.move(-1)
    case pressed(ebiten.KeyArrowDown):
        m.move(1)
    case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeySpace):
        m.start()
    case inpututil.IsKeyJustPressed(ebiten.KeyR) && m.playing == "":
        m.problem = ""
        m.reload()
    case inpututil.IsKeyJustPressed(ebiten.KeyEscape) && m.playing == "":
        return ebiten.Termination
    }
    return nil
}

// pressed returns true at the moment of the press, and repeatedly while the key is held.
func pressed(key ebiten.Key) bool {
    d := inpututil.KeyPressDuration(key)
    return d == 1 || d >= 24 && d%5 == 0
}

func (s *screen) Draw(dst *ebiten.Image) {
    m := s.menu
    dst.Fill(back)
    write(dst, "GEK ARCADE", margin, 36, gold)
    write(dst, "↑↓ Choose   Enter Play   R Reload   Esc Quit", margin, footerY+4, muted)
    if len(m.cabinets) == 0 {
        write(dst, "There are no games yet.\nMake the first one with: arcade new <name>", margin, listTop, ink)
        s.problem(dst, margin, width-2*margin)
        return
    }

    top := max(0, min(m.selected-rows/2, len(m.cabinets)-rows))
    for i := top; i < min(top+rows, len(m.cabinets)); i++ {
        c, y := m.cabinets[i], float64(listTop+(i-top)*lineHeight)
        ground := ink
        if i == m.selected {
            vector.FillRect(dst, margin-8, float32(y)+4, listWidth+8, lineHeight, panel, false)
            ground = gold
        }
        if c.Problem != "" {
            ground = red
        }
        number, _, _ := strings.Cut(c.ID, "-")
        write(dst, first(wrap(number+"  "+c.Name, listWidth-8)), margin, y, ground)
    }
    write(dst, fmt.Sprintf("%d / %d", m.selected+1, len(m.cabinets)), detailX, 36, muted)

    c := m.cabinets[m.selected]
    room := width - margin - detailX
    lines := []string{c.Name, strings.TrimSpace(c.ID + "  " + c.Version), ""}
    if m.problem != "" {
        c.Description, c.Controls = "", "" // the error needs the space
    }
    if c.Description != "" {
        lines = append(lines, c.Description, "")
    }
    if c.Controls != "" {
        lines = append(lines, "Controls: "+c.Controls)
    }
    write(dst, strings.Join(wrap(strings.Join(lines, "\n"), room), "\n"), detailX, listTop, ink)
    if m.playing != "" {
        write(dst, "Running. Come back here when you are done.", detailX, footerY-lineHeight*2, gold)
    }
    s.problem(dst, detailX, room)
}

// problem shows the last part of the error near the bottom, because the cause is usually at the end.
func (s *screen) problem(dst *ebiten.Image, x, room int) {
    if s.menu.problem == "" {
        return
    }
    const most = 8
    lines := wrap(s.menu.problem, room)
    if len(lines) > most {
        lines = append([]string{"…"}, lines[len(lines)-most+1:]...)
    }
    lines = append([]string{"That didn't work"}, lines...)
    write(dst, strings.Join(lines, "\n"), float64(x), float64(footerY-lineHeight*(len(lines))-16), red)
}

func write(dst *ebiten.Image, s string, x, y float64, c color.Color) {
    var op text.DrawOptions
    op.GeoM.Translate(x, y)
    op.ColorScale.ScaleWithColor(c)
    op.LineSpacing = lineHeight
    text.Draw(dst, s, letter, &op)
}

// wrap splits lines to fit into room (in screen pixels). It breaks at a space if there is one,
// and otherwise between any two letters, because names may be in Japanese.
func wrap(s string, room int) []string {
    var lines []string
    s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\t", "  ")
    for _, line := range strings.Split(s, "\n") {
        used := 0.0
        var now strings.Builder
        for _, r := range line {
            w := text.Advance(string(r), letter)
            if used+w > float64(room) && now.Len() > 0 {
                full, rest := now.String(), ""
                if r == ' ' {
                    lines = append(lines, full)
                    now.Reset()
                    used = 0
                    continue
                }
                if i := strings.LastIndex(full, " "); strings.TrimSpace(full[:max(i, 0)]) != "" {
                    full, rest = full[:i], full[i+1:]
                }
                lines = append(lines, full)
                now.Reset()
                now.WriteString(rest)
                used = text.Advance(rest, letter)
            }
            now.WriteRune(r)
            used += w
        }
        lines = append(lines, now.String())
    }
    return lines
}

func first(lines []string) string { return lines[0] }
