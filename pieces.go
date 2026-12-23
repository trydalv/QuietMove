package chessgif

import (
	"image"
	"image/color"
	"image/draw"
	"strings"

	"github.com/fogleman/gg"
	"github.com/notnil/chess"
)

// ReplayArtwork shares the renderer's square colors and transparent pieces
// with the interactive board. Piece keys use FEN notation.
func ReplayArtwork() ([]color.RGBA, map[string]image.Image) {
	images := make(map[string]image.Image)
	for _, side := range []chess.Color{chess.White, chess.Black} {
		for _, kind := range chess.PieceTypes() {
			c := gg.NewContext(200, 200)
			c.Scale(2, 2)
			drawPiece(c, chess.NewPiece(kind, side))
			key := kind.String()
			if side == chess.White {
				key = strings.ToUpper(key)
			}
			images[key] = c.Image()
		}
	}
	return append([]color.RGBA(nil), squares...), images
}

// Pieces are drawn in a 100-unit square. Share the materials and base
// across the set so silhouettes remain consistent at small sizes.
func makeTile(size int, p color.Palette, piece chess.Piece, bg color.Color) *image.Paletted {
	c := gg.NewContext(size, size)
	c.SetColor(bg)
	c.Clear()
	if piece != chess.NoPiece {
		c.Scale(float64(size)/100, float64(size)/100)
		drawPiece(c, piece)
	}
	img := image.NewPaletted(image.Rect(0, 0, size, size), p)
	draw.Draw(img, img.Bounds(), c.Image(), image.Point{}, draw.Src)
	return img
}

func drawPiece(c *gg.Context, piece chess.Piece) {
	edge := color.RGBA{24, 24, 29, 255}
	light := color.RGBA{255, 255, 252, 255}
	mid := color.RGBA{246, 246, 240, 255}
	dark := color.RGBA{184, 189, 198, 255}
	detail := edge
	shine := color.RGBA{255, 255, 255, 255}
	if piece.Color() == chess.Black {
		light = color.RGBA{88, 89, 98, 255}
		mid = color.RGBA{55, 56, 64, 255}
		dark = color.RGBA{33, 33, 40, 255}
		detail = color.RGBA{214, 215, 218, 255}
		shine = color.RGBA{131, 132, 142, 255}
	}
	// gg transforms paths, but stroke widths and gradients use pixel coordinates.
	scale := float64(c.Width()) / 100
	material := gg.NewLinearGradient(18*scale, 32*scale, 82*scale, 57*scale)
	material.AddColorStop(0, light)
	material.AddColorStop(.47, mid)
	material.AddColorStop(1, dark)
	m, l, q, b := c.MoveTo, c.LineTo, c.QuadraticTo, c.CubicTo
	stroke := func(col color.Color, w float64) {
		c.SetColor(col)
		c.SetLineWidth(w * scale)
		c.Stroke()
	}
	body := func() {
		c.ClosePath()
		c.SetFillStyle(material)
		c.FillPreserve()
		stroke(edge, 3.5)
	}
	orb := func(x, y, r float64) {
		c.DrawCircle(x, y, r)
		body()
	}
	band := func(x, y, w, h float64) {
		c.DrawRoundedRectangle(x, y, w, h, h/2)
		body()
	}
	foot := func(x float64) {
		m(x+9, 75)
		l(91-x, 75)
		q(100-x, 77, 100-x, 87)
		q(100-x, 90, 97-x, 90)
		l(x+3, 90)
		q(x, 90, x, 87)
		q(x, 77, x+9, 75)
		body()
		m(x+6, 81)
		q(x+8, 79, x+12, 79)
		l(52, 79)
		stroke(shine, 2)
	}
	stem := func(top, width float64) {
		m(50-width, top)
		l(50+width, top)
		q(62, 64, 77, 76)
		l(23, 76)
		q(38, 64, 50-width, top)
		body()
	}
	c.SetRGBA(0, 0, 0, .16)
	c.DrawEllipse(51, 89, 37, 4)
	c.Fill()
	switch piece.Type() {
	case chess.Pawn:
		m(40, 46)
		l(60, 46)
		q(59, 64, 72, 74)
		l(28, 74)
		q(41, 64, 40, 46)
		body()
		orb(50, 34, 16)
		m(39, 32)
		q(40, 25, 47, 24)
		stroke(shine, 2.8)
		band(34, 47, 32, 7)
		band(26, 71, 48, 8)
		foot(20)
	case chess.Rook:
		m(31, 39)
		l(69, 39)
		q(68, 62, 75, 76)
		l(25, 76)
		q(32, 62, 31, 39)
		body()
		m(19, 18)
		l(32, 18)
		l(32, 28)
		l(43, 28)
		l(43, 18)
		l(57, 18)
		l(57, 28)
		l(68, 28)
		l(68, 18)
		l(81, 18)
		l(81, 35)
		l(71, 44)
		l(29, 44)
		l(19, 35)
		body()
		band(26, 40, 48, 8)
		m(36, 53)
		l(34, 65)
		stroke(shine, 3)
		band(22, 70, 56, 8)
		foot(15)
	case chess.Bishop:
		stem(48, 12)
		orb(50, 14, 6)
		m(50, 18)
		b(41, 23, 28, 34, 28, 44)
		q(28, 52, 38, 58)
		l(62, 58)
		q(72, 52, 72, 44)
		b(72, 34, 59, 23, 50, 18)
		body()
		m(62, 29)
		l(49, 43)
		stroke(detail, 4)
		m(35, 43)
		q(36, 37, 43, 31)
		stroke(shine, 2.5)
		band(31, 54, 38, 8)
		band(22, 71, 56, 8)
		foot(14)
	case chess.Knight:
		// Mane behind the arched neck.
		m(42, 20)
		b(72, 11, 87, 42, 84, 75)
		l(50, 75)
		l(58, 42)
		body()
		m(26, 76)
		b(27, 61, 50, 55, 47, 42)
		l(36, 49)
		q(29, 49, 24, 57)
		q(21, 60, 17, 57)
		l(12, 52)
		q(10, 49, 14, 44)
		l(28, 27)
		q(28, 22, 35, 20)
		l(34, 10)
		q(42, 11, 47, 19)
		b(63, 22, 74, 43, 71, 76)
		body()
		m(48, 42)
		q(51, 39, 51, 36)
		stroke(edge, 3)
		m(31, 32)
		l(37, 29)
		stroke(detail, 3.8)
		m(19, 48)
		l(20, 47)
		stroke(detail, 2.8)
		m(50, 25)
		q(63, 33, 64, 53)
		stroke(shine, 3)
		band(22, 71, 56, 8)
		foot(15)
	case chess.Queen:
		stem(51, 15)
		m(15, 30)
		l(35, 46)
		l(31, 21)
		l(45, 40)
		l(50, 15)
		l(55, 40)
		l(69, 21)
		l(65, 46)
		l(85, 30)
		l(70, 59)
		l(30, 59)
		body()
		orb(15, 29, 5)
		orb(31, 20, 5)
		orb(50, 13, 5)
		orb(69, 20, 5)
		orb(85, 29, 5)
		band(27, 54, 46, 8)
		band(21, 71, 58, 8)
		foot(13)
	case chess.King:
		m(46, 29)
		l(46, 20)
		l(39, 20)
		l(39, 13)
		l(46, 13)
		l(46, 6)
		l(54, 6)
		l(54, 13)
		l(61, 13)
		l(61, 20)
		l(54, 20)
		l(54, 29)
		body()
		stem(50, 17)
		m(32, 59)
		b(9, 39, 20, 21, 39, 33)
		q(50, 17, 61, 33)
		b(80, 21, 91, 39, 68, 59)
		body()
		m(39, 33)
		q(45, 39, 46, 49)
		m(61, 33)
		q(55, 39, 54, 49)
		stroke(detail, 3)
		m(26, 41)
		q(25, 34, 32, 35)
		stroke(shine, 2.6)
		band(27, 54, 46, 8)
		band(21, 71, 58, 8)
		foot(13)
	}
}
