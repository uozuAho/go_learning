package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

type Square struct {
	Size int
	X    float64
	Y    float64
}

func (s Square) right() int {
	return int(s.X) + s.Size
}

func (s Square) bottom() int {
	return int(s.Y) + s.Size
}

type Velocity struct {
	X float64
	Y float64
}

type Game struct {
	trianglesTexture *ebiten.Image
	square           *Square
	squareVel        *Velocity
}

func buildGame() Game {
	img := ebiten.NewImage(1, 1)
	img.Fill(color.White)

	return Game{
		trianglesTexture: img,
		square:           &Square{Size: 64, X: 300, Y: 300},
		squareVel:        &Velocity{X: 5, Y: 5},
	}
}

func (g *Game) Update() error {
	g.square.X += g.squareVel.X
	g.square.Y += g.squareVel.Y
	if g.square.X < 0 {
		g.square.X = 0
		g.squareVel.X *= -1
	}
	if g.square.right() > 640 {
		g.square.X = float64(640 - g.square.Size)
		g.squareVel.X *= -1
	}
	if g.square.Y < 0 {
		g.square.Y = 0
		g.squareVel.Y *= -1
	}
	if g.square.bottom() > 480 {
		g.square.Y = float64(480 - g.square.Size)
		g.squareVel.Y *= -1
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	g.drawSquare(g.square, screen)
}

func (g *Game) drawSquare(square *Square, screen *ebiten.Image) {
	if square == nil {
		return
	}

	x := float32(square.X)
	y := float32(square.Y)
	s := float32(square.Size)

	verts := []ebiten.Vertex{
		{DstX: x, DstY: y, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x + s, DstY: y, SrcX: 1, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x, DstY: y + s, SrcX: 0, SrcY: 1, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x + s, DstY: y + s, SrcX: 1, SrcY: 1, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}

	idx := []uint16{0, 1, 2, 1, 3, 2}

	opts := &ebiten.DrawTrianglesOptions{}
	screen.DrawTriangles(verts, idx, g.trianglesTexture, opts)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 480
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("squaredraw")
	game := buildGame()
	if err := ebiten.RunGame(&game); err != nil {
		log.Fatal(err)
	}
}
