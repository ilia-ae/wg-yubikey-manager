package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// Minimal 16x16 PNG icons for the menu bar.
var (
	iconConnected    = generateCircleIcon(0x00, 0xD4, 0xAA) // green
	iconDisconnected = generateCircleIcon(0xA0, 0xA0, 0xB0) // gray
)

func generateCircleIcon(r, g, b uint8) []byte {
	const size = 16
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	cx, cy := float64(size)/2, float64(size)/2
	radius := float64(size)/2 - 2

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist <= radius {
				img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 0xFF})
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
