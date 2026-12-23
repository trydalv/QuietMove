package chessgif

import (
	"github.com/fogleman/gg"
	"github.com/notnil/chess"
	"image"
	"image/draw"
	"image/gif"
)

func oriented(s chess.Square, flip bool) chess.Square {
	if flip {
		return 63 - s
	}
	return s
}

// Generate three in-between frames from the pre-move board. Captures and
// promotions resolve on arrival. The rook travels with the king when castling.
func (r *replay) animate(anim *gif.GIF, target *image.Paletted, i int, o Options, cell, offset int, sprites map[chess.Piece]*image.Paletted, delay int) {
	prev := anim.Image[len(anim.Image)-1]
	m := r.moves[i-1]
	flights := [][2]chess.Square{{m.S1(), m.S2()}}
	rank := m.S1().Rank()
	if m.HasTag(chess.KingSideCastle) {
		flights = append(flights, [2]chess.Square{chess.NewSquare(chess.FileH, rank), chess.NewSquare(chess.FileF, rank)})
	}
	if m.HasTag(chess.QueenSideCastle) {
		flights = append(flights, [2]chess.Square{chess.NewSquare(chess.FileA, rank), chess.NewSquare(chess.FileD, rank)})
	}
	point := func(s chess.Square) image.Point {
		s = oriented(s, o.Flip)
		return image.Pt(offset+int(s.File())*cell, (8-int(s.Rank()))*cell)
	}
	for _, step := range []int{16, 50, 84} {
		img := image.NewPaletted(prev.Bounds(), prev.Palette)
		copy(img.Pix, prev.Pix)
		for _, f := range flights {
			origin := point(f[0])
			shade := (origin.Y/cell - 1 + (origin.X-offset)/cell) % 2
			rect := image.Rect(0, 0, cell, cell).Add(origin)
			draw.Draw(img, rect, image.NewUniform(squares[shade]), image.Point{}, draw.Src)
		}
		for _, f := range flights {
			piece := r.positions[i-1].Board().Piece(f[0])
			sprite := sprites[piece]
			if sprite == nil {
				c := gg.NewContext(cell, cell)
				c.Scale(float64(cell)/100, float64(cell)/100)
				drawPiece(c, piece)
				sprite = image.NewPaletted(image.Rect(0, 0, cell, cell), target.Palette)
				draw.Draw(sprite, sprite.Bounds(), c.Image(), image.Point{}, draw.Src)
				for y := 0; y < cell; y++ {
					for x := 0; x < cell; x++ {
						if _, _, _, a := c.Image().At(x, y).RGBA(); a < 32768 {
							sprite.Pix[y*cell+x] = 255
						}
					}
				}
				sprites[piece] = sprite
			}
			start, end := point(f[0]), point(f[1])
			pos := start.Add(end.Sub(start).Mul(step).Div(100))
			for y := 0; y < cell; y++ {
				at := img.PixOffset(pos.X, pos.Y+y)
				for x, v := range sprite.Pix[y*cell : (y+1)*cell] {
					if v != 255 {
						img.Pix[at+x] = v
					}
				}
			}
		}
		anim.Image = append(anim.Image, img)
		anim.Delay = append(anim.Delay, delay)
	}
}
