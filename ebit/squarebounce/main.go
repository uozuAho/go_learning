// Other ways to draw a square, not implemented here
//
// - ebitenutil.DrawRect / DrawRectI
//   - Convenience helpers for quick drawing / debugging
//
// - Sub-image sprites / sprite sheets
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
	imgFillImg       *ebiten.Image // image storage for Image.Fill-based drawing
	trianglesTexture *ebiten.Image // 'texture' for triangle-based drawing
	square           *MySquare
}

func (g *Game) Update() error {
	if g.square == nil {
		g.square = &MySquare{Size: 64, X: 300, Y: 300}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	g.drawUsingImageFill(&MySquare{Size: 64, X: 10, Y: 10}, screen)
	g.drawUsingTriangles(&MySquare{Size: 40, X: 100, Y: 10}, screen)
}

// Image.Fill: Fast, simple, good for solid rectangles
func (g *Game) drawUsingImageFill(square *MySquare, screen *ebiten.Image) {
	if g.imgFillImg == nil {
		img := ebiten.NewImage(square.Size, square.Size)
		img.Fill(color.White)
		g.imgFillImg = img
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(square.X, square.Y)
	screen.DrawImage(g.imgFillImg, op)
}

// DrawTriangles (mesh)
// - flexible and fast for batching
//   - batching: drawing many triangles/textures in one go. efficient
//   - quad: two triangles, forming a quadrilateral
func (g *Game) drawUsingTriangles(square *MySquare, screen *ebiten.Image) {
	if square == nil {
		return
	}

	// create the texture needed for filling the triangles (texture mapping?)
	if g.trianglesTexture == nil {
		img := ebiten.NewImage(1, 1)
		img.Fill(color.White)
		g.trianglesTexture = img
	}

	x := float32(square.X)
	y := float32(square.Y)
	s := float32(square.Size)

	// quad: 4 vertices
	verts := []ebiten.Vertex{
		{DstX: x, DstY: y, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x + s, DstY: y, SrcX: 1, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x, DstY: y + s, SrcX: 0, SrcY: 1, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: x + s, DstY: y + s, SrcX: 1, SrcY: 1, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}

	// quad: two triangles: (0,1,2) and (1,3,2)
	idx := []uint16{0, 1, 2, 1, 3, 2}

	opts := &ebiten.DrawTrianglesOptions{}
	screen.DrawTriangles(verts, idx, g.trianglesTexture, opts)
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
