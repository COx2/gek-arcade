package game

import "github.com/hajimehoshi/ebiten/v2"

// layer keeps a part of the picture until something in it changes. Every line and shape is a separate job for the
// graphics card, so drawing all of them in every frame would be slow.
type layer struct {
    image *ebiten.Image
    key   any
}

// draw puts the layer on the screen. It calls paint only if the key or the size of the screen is new.
func (l *layer) draw(screen *ebiten.Image, key any, paint func(c canvas)) {
    if l.image == nil || l.image.Bounds() != screen.Bounds() {
        if l.image != nil {
            l.image.Deallocate()
        }
        l.image = ebiten.NewImage(screen.Bounds().Dx(), screen.Bounds().Dy())
        l.key = nil
    }
    if l.key != key {
        l.key = key
        l.image.Clear()
        paint(fit(l.image))
    }
    screen.DrawImage(l.image, nil)
}
