// Package chessgif renders a single PGN game as a looping GIF.
package chessgif

import (
	"chessgif/analysis"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"io"
	"strings"

	"github.com/go-fonts/dejavu/dejavusans"
	"github.com/notnil/chess"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Options struct {
	From            int    `json:"from,omitempty"`
	To              int    `json:"to,omitempty"`
	Flip            bool   `json:"flip,omitempty"`
	Smooth          bool   `json:"smooth,omitempty"`
	Theme           string `json:"theme,omitempty"`
	Timing          Timing `json:"timing,omitempty"`
	BoardSize       int    `json:"boardSize"`
	FrameDuration   int    `json:"frameDuration"` // milliseconds per position
	ShowMoveNumbers bool   `json:"showMoveNumbers"`
	ShowPlayerNames bool   `json:"showPlayerNames"`
}

func DefaultOptions() Options {
	return Options{BoardSize: 800, FrameDuration: 1000, ShowMoveNumbers: true, ShowPlayerNames: true}
}

var (
	ink     = color.RGBA{33, 30, 29, 255}
	ivory   = color.RGBA{255, 251, 239, 255}
	gold    = color.RGBA{255, 211, 119, 255}
	squares = []color.RGBA{{242, 218, 182, 255}, {177, 124, 86, 255}, {255, 230, 123, 255}, {222, 170, 64, 255}}
)

// Include intermediate shades for antialiased glyph edges.
func palette() color.Palette {
	p := color.Palette{ink, ivory, gold}
	for _, base := range append(squares, ivory, gold) {
		for i := 1; i <= 24; i++ {
			mix := func(a, b uint8) uint8 { return uint8((int(a)*i + int(b)*(24-i)) / 24) }
			p = append(p, color.RGBA{mix(base.R, ink.R), mix(base.G, ink.G), mix(base.B, ink.B), 255})
		}
	}
	for i := 0; i <= 255; i += 4 {
		v := uint8(i)
		p = append(p, color.RGBA{v, v, uint8(min(i+7, 255)), 255})
	}
	return p
}

// Convert writes the starting position followed by one frame per half-move.
func Convert(dst io.Writer, src io.Reader, o Options) error {
	return ConvertReviewed(dst, src, o, Annotations{}, analysis.Report{})
}

// ConvertReviewed renders optional overlays using the same PGN as the report.
func ConvertReviewed(dst io.Writer, src io.Reader, o Options, a Annotations, report analysis.Report) error {
	anim, err := RenderReviewed(src, o, a, report)
	if err != nil {
		return err
	}
	return gif.EncodeAll(dst, anim)
}

// RenderReviewed builds the animation, including the encoded frame delays.
func RenderReviewed(src io.Reader, o Options, a Annotations, report analysis.Report) (*gif.GIF, error) {
	return RenderContext(context.Background(), src, o, a, report)
}

// CheckFrameBudget rejects oversized exports before starting Stockfish.
func CheckFrameBudget(pgn string, o Options, a Annotations) error {
	if err := o.Validate(); err != nil {
		return err
	}
	r, err := parse(pgn)
	if err != nil {
		return err
	}
	_, _, err = r.dimensions(o, a)
	return err
}

func RenderContext(ctx context.Context, src io.Reader, o Options, a Annotations, report analysis.Report) (*gif.GIF, error) {
	if err := o.Validate(); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}
	r, err := parse(string(data))
	if err != nil {
		return nil, err
	}
	width, height, err := r.dimensions(o, a)
	if err != nil {
		return nil, err
	}
	cell, offset := o.BoardSize/8, width-o.BoardSize
	return r.renderFrames(ctx, o, a, report, width, height, cell, offset)
}

func (r *replay) dimensions(o Options, a Annotations) (int, int, error) {
	n := o.BoardSize
	cell := n / 8
	offset := 0
	if a.Bar {
		offset = cell / 4
	}
	width := n + offset
	height := n + cell
	if o.ShowPlayerNames && (r.tags["White"] != "" || r.tags["Black"] != "") {
		height += cell
	}
	end := o.To
	if end == 0 {
		end = len(r.moves)
	}
	if o.From < 0 || end < o.From || end > len(r.moves) {
		return 0, 0, fmt.Errorf("choose a range from 0 to %d half-moves", len(r.moves))
	}
	frames := end - o.From + 1
	if o.Smooth {
		frames += 3 * (frames - 1)
	}
	if frames > (512<<20)/(width*height) {
		return 0, 0, fmt.Errorf("game exceeds 512 MiB frame budget, reduce boardSize")
	}
	return width, height, nil
}

func (r *replay) renderFrames(ctx context.Context, o Options, a Annotations, report analysis.Report, width, height, cell, offset int) (*gif.GIF, error) {
	if a.Enabled() || o.Timing.NeedsAnalysis() {
		if err := a.validate(r, report); err != nil {
			return nil, err
		}
	}
	delays, err := r.delays(o, report)
	if err != nil {
		return nil, err
	}
	f, err := opentype.Parse(dejavusans.TTF)
	if err != nil {
		return nil, err
	}
	face := func(size int) (font.Face, error) {
		return opentype.NewFace(f, &opentype.FaceOptions{Size: float64(size), DPI: 72})
	}
	title, err := face(max(8, cell*26/100))
	if err != nil {
		return nil, err
	}
	defer title.Close()
	detail, err := face(max(7, cell*21/100))
	if err != nil {
		return nil, err
	}
	defer detail.Close()

	base := palette()
	p := base
	if a.Badges || a.Arrows {
		p = annotationPalette(p)
	}
	anim := &gif.GIF{Config: image.Config{ColorModel: p, Width: width, Height: height}}
	type tile struct {
		piece chess.Piece
		shade int
	}
	cache := map[tile]*image.Paletted{}
	last := make(map[chess.Color]moveCaption, 2)
	sprites := map[chess.Piece]*image.Paletted{}
	for i, pos := range r.positions {
		if i < o.From || o.To > 0 && i > o.To {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		frame := image.NewPaletted(image.Rect(0, 0, width, height), p)
		for row := 0; row < 8; row++ {
			for col := 0; col < 8; col++ {
				sq := oriented(chess.NewSquare(chess.File(col), chess.Rank(7-row)), o.Flip)
				key := tile{pos.Board().Piece(sq), (row + col) % 2}
				if i > 0 && (sq == r.moves[i-1].S1() || sq == r.moves[i-1].S2()) {
					key.shade += 2
				}
				if cache[key] == nil {
					cache[key] = makeTile(cell, base, key.piece, squares[key.shade])
				}
				img := cache[key]
				for y := 0; y < cell; y++ {
					start := frame.PixOffset(offset+col*cell, (row+1)*cell+y)
					copy(frame.Pix[start:start+cell], img.Pix[y*cell:(y+1)*cell])
				}
			}
		}
		var notes []string
		if a.Enabled() {
			notes = a.draw(frame, r, report, i, cell, offset, title, o.Flip)
		}
		// Keep the annotation colors out of the text and piece antialiasing.
		header := *frame
		header.Palette = base
		r.header(&header, i, o, title, detail, notes, last)
		if o.Smooth && i > o.From && delays[i] >= 10 {
			d := min(5, delays[i]/5)
			r.animate(anim, frame, i, o, cell, offset, sprites, d)
			delays[i] -= 3 * d
		}
		anim.Delay = append(anim.Delay, delays[i])
		anim.Image = append(anim.Image, frame)
	}
	// Change only the gray ramp used for pieces, after quantization.
	if o.Theme == "walnut" || o.Theme == "jade" {
		for i := len(base) - 64; i < len(base); i++ {
			v := int(base[i].(color.RGBA).R)
			if o.Theme == "walnut" {
				p[i] = color.RGBA{uint8(min(255, v+23)), uint8(v * 9 / 10), uint8(v * 3 / 4), 255}
			} else {
				p[i] = color.RGBA{uint8(v * 4 / 5), uint8(min(255, v+19)), uint8(v), 255}
			}
		}
	}
	return anim, nil
}

type moveCaption struct{ move, info string }

func (r *replay) header(img *image.Paletted, i int, o Options, title, detail font.Face, notes []string, last map[chess.Color]moveCaption) {
	n := img.Bounds().Dx()
	h := o.BoardSize / 8
	event := strings.Trim(strings.Join([]string{r.tags["Event"], strings.TrimRight(r.tags["Date"], ".?")}, "  ·  "), " ·")
	move := ""
	if i > 0 && o.ShowMoveNumbers {
		move = r.labels[i-1]
	}
	if i == len(r.moves) && r.result != "*" {
		notes = append(notes, r.result)
	}
	line := func(face font.Face, y int, left, right string, reserve int) {
		d := font.Drawer{Dst: img, Face: face, Src: image.NewUniform(gold)}
		x := n - h/5 - d.MeasureString(right).Ceil()
		d.Dot = fixed.P(max(h/5, x), y)
		d.DrawString(right)
		width := min(x, n-h/5-reserve) - 2*h/5
		if width < d.MeasureString("…").Ceil() {
			return
		}
		if d.MeasureString(left).Ceil() > width {
			runes := []rune(left)
			runes = runes[:min(len(runes), 100)]
			for len(runes) > 0 && d.MeasureString(string(runes)+"…").Ceil() > width {
				runes = runes[:len(runes)-1]
			}
			left = string(runes) + "…"
		}
		d.Src = image.NewUniform(ivory)
		d.Dot = fixed.P(h/5, y)
		d.DrawString(left)
	}
	info := strings.Join(notes, "  ·  ")
	if img.Bounds().Dy() == o.BoardSize+h {
		line(title, h*46/100, event, move, 0)
		line(detail, h*82/100, "", info, 0)
		return
	}
	// Each side keeps its own most recent move, including its score at that time.
	if i > 0 {
		last[r.positions[i-1].Turn()] = moveCaption{move, info}
	}
	for _, side := range []string{"Black", "White"} {
		y, player := 0, chess.Black
		if side == "White" {
			y, player = 9*h, chess.White
		}
		if o.Flip {
			y = 9*h - y
		}
		name := r.tags[side]
		if name == "" || name == "?" {
			name = "—"
		}
		if rating := pgnRating(r.tags[side+"Elo"]); rating != 0 {
			name += fmt.Sprintf("  (%d)", rating)
		}
		caption := last[player]
		if i == 0 {
			if player == chess.Black {
				caption.info = event
			} else {
				caption.info = info
			}
		}
		reserve := max(font.MeasureString(title, caption.move).Ceil(), font.MeasureString(detail, caption.info).Ceil())
		line(title, y+h*59/100, name, "", reserve)
		line(title, y+h*46/100, "", caption.move, 0)
		line(detail, y+h*82/100, "", caption.info, 0)
	}
}
