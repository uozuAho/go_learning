// Ways to draw a square. From ChatGPT:
//
// - Image.Fill: Fast, simple, good for solid rectangles
//
// - ebitenutil.DrawRect / DrawRectI
//   - Convenience helpers for quick drawing / debugging
//
// - Sub-image sprites / sprite sheets
//
// - DrawTriangles (mesh)
//   - flexible and fast for batching
//   - TODO what does batching mean?
//
// - vector (ebiten/v2/vector)
//
// - CPU-side vector drawing, supports stroked/fill shapes with path
// operations and anti-aliasing
//
// - Shaders (GPU)
// - Composite primitives: lines, triangles, scaled images (useful for
// borders/corners)
package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

type MySquare struct {
	Size int
	X    float64
	Y    float64
}

type Game struct {
	squareImg *ebiten.Image
	square    *MySquare
}

func (g *Game) Update() error {
	if g.square == nil {
		g.square = &MySquare{Size: 64, X: 300, Y: 300}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	g.drawImageFill(g.square, screen)
}

// Image.Fill
func (g *Game) drawImageFill(square *MySquare, screen *ebiten.Image) {
	if g.squareImg == nil {
		img := ebiten.NewImage(square.Size, square.Size)
		img.Fill(color.White)
		g.squareImg = img
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(square.X, square.Y)
	screen.DrawImage(g.squareImg, op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 480
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Squarebounce")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
