// this was written by chatGPT. It runs smoothly, but may not be the best way
// to do things..

package main

import (
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct {
}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	cx, cy := 320, 240
	faceRadius := 100

	eyeOffsetX := 60
	eyeOffsetY := 40
	eyeRadius := 35
	pupilRadius := 13
	pupilMoveRadius := 13.0

	drawCircle(screen, cx, cy, faceRadius, color.RGBA{255, 224, 189, 255})

	mx, my := ebiten.CursorPosition()

	for _, ex := range []int{cx - eyeOffsetX, cx + eyeOffsetX} {
		ey := cy - eyeOffsetY

		drawCircle(screen, ex, ey, eyeRadius, color.White)

		dx := float64(mx - ex)
		dy := float64(my - ey)
		dist := math.Hypot(dx, dy)
		if dist > 0 {
			scale := pupilMoveRadius / dist
			if scale > 1 {
				scale = 1
			}
			dx *= scale
			dy *= scale
		}
		px := ex + int(dx)
		py := ey + int(dy)

		drawCircle(screen, px, py, pupilRadius, color.Black)
	}

	drawMouth(screen, cx, cy+50, 60, 20)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 480
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("eyelook")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}

func drawCircle(screen *ebiten.Image, cx, cy, r int, clr color.Color) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				screen.Set(cx+x, cy+y, clr)
			}
		}
	}
}

func drawMouth(screen *ebiten.Image, cx, cy, w, h int) {
	for i := 0; i <= 180; i += 2 {
		theta := float64(i) * math.Pi / 180
		x := int(float64(w) * math.Cos(theta) / 2)
		y := int(float64(h) * math.Sin(theta) / 2)
		screen.Set(cx+x, cy+y, color.RGBA{0, 0, 0, 255})
	}
}
