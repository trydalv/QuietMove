package replay

import (
	"chessgif/analysis"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/fogleman/gg"
	"github.com/go-fonts/dejavu/dejavusans"
	"github.com/notnil/chess"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

type Annotations struct {
	Badges bool `json:"badges"`
	Bar    bool `json:"bar"`
	Score  bool `json:"score"`
	Arrows bool `json:"arrows"`
}

func (a Annotations) Enabled() bool {
	return a.Badges || a.Bar || a.Score || a.Arrows
}

type badge struct {
	label, symbol string
	fill          color.RGBA
}

var badges = []badge{
	{"Best", "★", color.RGBA{10, 106, 63, 255}},
	{"Excellent", "✓", color.RGBA{180, 224, 88, 255}},
	{"Good", "+", color.RGBA{49, 104, 182, 255}},
	{"Inaccuracy", "?!", color.RGBA{177, 119, 4, 255}},
	{"Mistake", "?", color.RGBA{214, 91, 12, 255}},
	{"Blunder", "??", color.RGBA{202, 44, 59, 255}},
	{"Forced", "→", color.RGBA{83, 91, 105, 255}},
	{"Brilliant", "!!", color.RGBA{42, 211, 240, 255}},
	{"Great", "!", color.RGBA{88, 73, 184, 255}},
	{"Only Move", "", color.RGBA{28, 48, 79, 255}},
	{"Missed Chance", "×", color.RGBA{166, 48, 101, 255}},
	{"Missed Win", "#", color.RGBA{112, 20, 66, 255}},
}

func (b badge) foreground() color.RGBA {
	if b.label == "Excellent" || b.label == "Brilliant" {
		return ink
	}
	return ivory
}

func annotationPalette(p color.Palette) color.Palette {
	// Share the remaining GIF palette entries across all grade colors.
	shades := (256 - len(p)) / len(badges)
	for _, b := range badges {
		for i := 0; i < shades; i++ {
			end := 255
			if b.foreground() == ink {
				end = 32
			}
			mix := func(v uint8) uint8 { return uint8((int(v)*(shades-i) + end*i) / shades) }
			p = append(p, color.RGBA{mix(b.fill.R), mix(b.fill.G), mix(b.fill.B), 255})
		}
	}
	return p
}

func (a Annotations) validate(r *replay, report analysis.Report) error {
	if len(report.Positions) != len(r.positions) {
		return fmt.Errorf("analysis length does not match game")
	}
	for i, e := range report.Positions {
		if e.FEN != r.positions[i].String() || (i > 0 && e.Move != r.moves[i-1].String()) {
			return fmt.Errorf("analysis mismatch at frame %d", i)
		}
		if i > 0 && (a.Badges || a.Arrows) && e.Review == nil {
			return fmt.Errorf("missing move grade at frame %d", i)
		}
	}
	return nil
}

func scoreText(e analysis.Evaluation) string {
	switch e.Terminal {
	case "checkmate":
		return "Mate"
	case "stalemate":
		return "Stalemate"
	}
	if e.Unit == "mate" {
		if e.Value < 0 {
			return fmt.Sprintf("−M%d", -e.Value)
		}
		return fmt.Sprintf("M%d", e.Value)
	}
	if e.Value == 0 {
		return "0.00"
	}
	return fmt.Sprintf("%+.2f", float64(e.Value)/100)
}

func drawBar(img *image.Paletted, e analysis.Evaluation, cell, width int) {
	// A smooth pawn scale keeps modest changes visible without letting a
	// material lead fill the bar as abruptly as self-play win probabilities.
	advantage := e.Advantage()
	split := cell + int(math.Round(4*float64(cell)*(1-advantage)))
	bottom := 9 * cell
	draw.Draw(img, image.Rect(0, split, width-1, bottom), image.NewUniform(ivory), image.Point{}, draw.Src)
	mid := 5 * cell
	draw.Draw(img, image.Rect(0, mid, width/2, mid+max(1, cell/50)), image.NewUniform(gold), image.Point{}, draw.Src)
}

func (a Annotations) draw(img *image.Paletted, r *replay, report analysis.Report, i, cell, offset int, face font.Face, flip bool) []string {
	e := report.Positions[i]
	if a.Bar {
		drawBar(img, e, cell, offset)
		if flip {
			for y := cell; y < 5*cell; y++ {
				for x := 0; x < offset; x++ {
					j, k := img.PixOffset(x, y), img.PixOffset(x, 10*cell-1-y)
					img.Pix[j], img.Pix[k] = img.Pix[k], img.Pix[j]
				}
			}
		}
	}
	var notes []string
	if i > 0 && a.Arrows && (e.Review.Label == "Mistake" || e.Review.Label == "Blunder" || e.Review.Label == "Missed Chance" || e.Review.Label == "Missed Win") {
		for _, m := range r.positions[i-1].ValidMoves() {
			if m.String() == report.Positions[i-1].Best {
				drawArrow(img, m, cell, offset, flip)
				notes = append(notes, "Try "+e.Review.Recommended)
				break
			}
		}
	}
	if i > 0 && a.Badges {
		for _, b := range badges {
			if b.label == e.Review.Label {
				drawBadge(img, b, oriented(r.moves[i-1].S2(), flip), cell, offset, face)
				notes = append(notes, b.label)
				break
			}
		}
	}
	if a.Score {
		notes = append(notes, scoreText(e))
	}
	return notes
}

func drawBadge(img *image.Paletted, b badge, sq chess.Square, cell, offset int, face font.Face) {
	size := int(math.Round(float64(cell) * .41))
	d := gg.NewContext(size, size)
	half := float64(size) / 2
	d.DrawCircle(half, half, half)
	d.SetColor(ivory)
	d.Fill()
	d.DrawCircle(half, half, half*.89)
	d.SetColor(b.fill)
	d.Fill()
	b.drawSymbol(d, cell, face)
	left := offset + (int(sq.File())+1)*cell - size - 1
	top := (8-int(sq.Rank()))*cell + 1
	draw.Draw(img, image.Rect(left, top, left+size, top+size), d.Image(), image.Point{}, draw.Over)
}

func (b badge) drawSymbol(d *gg.Context, cell int, face font.Face) {
	half := float64(d.Width()) / 2
	d.SetColor(b.foreground())
	if b.label == "Only Move" {
		// A diagonal key with an open bow stays legible on small boards.
		d.Translate(half, half)
		d.Rotate(-math.Pi / 4)
		d.SetLineWidth(.16 * half)
		d.DrawCircle(.31*half, 0, .24*half)
		d.DrawLine(.07*half, 0, -.57*half, 0)
		d.DrawLine(-.55*half, 0, -.55*half, .20*half)
		d.DrawLine(-.28*half, 0, -.28*half, .15*half)
		d.Stroke()
	} else {
		d.SetFontFace(face)
		bounds, _ := font.BoundString(face, b.symbol)
		x := half - float64(bounds.Min.X+bounds.Max.X)/128
		y := half - float64(bounds.Min.Y+bounds.Max.Y)/128
		d.DrawString(b.symbol, x, y)
		d.DrawString(b.symbol, x+float64(cell)/125, y)
	}
}

type BadgeStyle struct {
	Label      string
	Fill, Text color.RGBA
	Icon       image.Image
}

// BadgeStyles gives the analysis UI the same colors and artwork as the GIF.
func BadgeStyles() ([]BadgeStyle, error) { return BadgeStylesAt(1) }

// BadgeStylesAt draws the symbols larger, for screens with a high density.
func BadgeStylesAt(scale int) ([]BadgeStyle, error) {
	f, err := opentype.Parse(dejavusans.TTF)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(26 * scale), DPI: 72})
	if err != nil {
		return nil, err
	}
	defer face.Close()
	styles := make([]BadgeStyle, 0, len(badges))
	for _, b := range badges {
		d := gg.NewContext(41*scale, 41*scale)
		b.drawSymbol(d, 100*scale, face)
		styles = append(styles, BadgeStyle{b.label, b.fill, b.foreground(), d.Image()})
	}
	return styles, nil
}

func drawArrow(img *image.Paletted, m *chess.Move, cell, offset int, flip ...bool) {
	center := func(s chess.Square) image.Point {
		s = oriented(s, len(flip) > 0 && flip[0])
		return image.Pt(offset+int(s.File())*cell+cell/2, (8-int(s.Rank()))*cell+cell/2)
	}
	start, end := center(m.S1()), center(m.S2())
	delta := end.Sub(start)
	bounds := image.Rectangle{Min: start, Max: end}.Canon().Inset(-cell / 3)
	d := gg.NewContext(bounds.Dx(), bounds.Dy())
	u := float64(cell)
	bend := start
	if math.Abs(float64(delta.X)*float64(delta.Y)) == 2*u*u {
		if math.Abs(float64(delta.X)) == 2*u {
			bend.X = end.X
		} else {
			bend.Y = end.Y
		}
	}
	origin := bend.Sub(bounds.Min)
	dx, dy := float64(end.X-bend.X), float64(end.Y-bend.Y)
	d.Translate(float64(origin.X), float64(origin.Y))
	d.Rotate(math.Atan2(dy, dx))
	length := math.Hypot(dx, dy)
	if bend != start {
		side := dx*float64(start.Y-bend.Y) - dy*float64(start.X-bend.X)
		d.Scale(1, math.Copysign(1, side))
		d.MoveTo(-.06*u, 1.90*u)
		d.LineTo(-.06*u, -.06*u)
	} else {
		d.MoveTo(.10*u, -.06*u)
	}
	d.LineTo(length-.32*u, -.06*u)
	d.LineTo(length-.32*u, -.18*u)
	d.LineTo(length, 0)
	d.LineTo(length-.32*u, .18*u)
	d.LineTo(length-.32*u, .06*u)
	if bend != start {
		d.LineTo(.06*u, .06*u)
		d.LineTo(.06*u, 1.90*u)
	} else {
		d.LineTo(.10*u, .06*u)
	}
	d.ClosePath()
	d.SetRGBA(0, .50, .45, .86)
	d.FillPreserve()
	d.SetColor(ivory)
	d.SetLineWidth(u * .018)
	d.Stroke()
	draw.Draw(img, bounds, d.Image(), image.Point{}, draw.Over)
}
