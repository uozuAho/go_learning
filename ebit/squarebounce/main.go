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
	g.drawSquareUsingImage(g.square, screen)
}

func (g *Game) drawSquareUsingImage(square *MySquare, screen *ebiten.Image) {
	// Lazy-create the square image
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
