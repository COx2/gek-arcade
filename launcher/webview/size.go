package main

// The size of the page at 100%. It leaves 1280 x 720 for the game below the bar.
const pageWidth, pageHeight = 1280, 720 + 40

// fit returns the size of the page for the scale of the display. It leaves some room around the window on small displays.
func fit(scale float64, roomWidth, roomHeight int) (width, height int) {
    scale = min(scale, 0.9*float64(roomWidth)/pageWidth, 0.9*float64(roomHeight)/pageHeight)
    return int(pageWidth * scale), int(pageHeight * scale)
}
