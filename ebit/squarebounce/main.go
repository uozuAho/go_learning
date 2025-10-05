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
//   - batching: drawing many trongles/textures in one go. efficient
//   - quad: two triangles, forming a quadrilateral
//
// - vector (ebiten/v2/vector)
//   - CPU-side vector drawing, supports stroked/fill shapes with path
//     operations and anti-aliasing
//
// - Shaders (GPU)
//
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
	whiteImg  *ebiten.Image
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
	g.drawTrianglesSquare(g.square, screen)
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

// drawTrianglesSquare draws a solid white square using vertices and DrawTriangles.
// It uses a 1x1 white image as the texture and per-vertex colors to produce a
// solid-colored quad (two triangles).
func (g *Game) drawTrianglesSquare(square *MySquare, screen *ebiten.Image) {
	if square == nil {
		return
	}

	if g.whiteImg == nil {
		// tiny white texture used for vertex-colored triangles
		img := ebiten.NewImage(1, 1)
		img.Fill(color.White)
		g.whiteImg = img
	}

	x := float32(square.X)
	y := float32(square.Y)
	s := float32(square.Size)

	// 4 vertices: top-left, top-right, bottom-left, bottom-right
	verts := []ebiten.Vertex{
		{DstX: x, DstY: y, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x + s, DstY: y, SrcX: 1, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x, DstY: y + s, SrcX: 0, SrcY: 1, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x + s, DstY: y + s, SrcX: 1, SrcY: 1, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}

	// two triangles: (0,1,2) and (1,3,2)
	idx := []uint16{0, 1, 2, 1, 3, 2}

	opts := &ebiten.DrawTrianglesOptions{}
	screen.DrawTriangles(verts, idx, g.whiteImg, opts)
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
