package replay

import (
	"chessgif/analysis"
	"fmt"
	"github.com/go-fonts/dejavu/dejavusans"
	"image/color"
	"image/png"
	"io"
	"strings"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

type RecapOptions struct {
	Summary bool
	Graph   bool
}

// WriteRecap produces a separate, shareable PNG without changing the replay.
func WriteRecap(dst io.Writer, game GameInfo, report analysis.Report, grading analysis.Grading, a RecapOptions) error {
	if !a.Summary && !a.Graph || len(report.Positions) < 2 {
		return fmt.Errorf("select a recap and provide a game")
	}
	f, err := opentype.Parse(dejavusans.TTF)
	if err != nil {
		return err
	}
	s := report.Summary()
	w, h := 1200, 1350
	d := gg.NewContext(w, h)
	scale := float64(h) / 900
	width := float64(w) / scale
	d.SetColor(ink)
	d.Clear()
	faces := map[int]font.Face{}
	defer func() {
		for _, face := range faces {
			face.Close()
		}
	}()
	for _, size := range []int{21, 24, 31, 54} {
		face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(size) * scale, DPI: 72})
		if err != nil {
			return err
		}
		faces[size] = face
	}
	text := func(str string, x, y, align, limit float64, size int, c color.Color) {
		d.SetColor(c)
		d.SetFontFace(faces[size])
		if length, _ := d.MeasureString(str); length > limit*scale {
			chars := []rune(str)
			chars = chars[:min(len(chars), 60)]
			for len(chars) > 0 {
				str = string(chars) + "…"
				if length, _ := d.MeasureString(str); length <= limit*scale {
					break
				}
				chars = chars[:len(chars)-1]
			}
		}
		d.DrawStringAnchored(str, x*scale, y*scale, align, 0)
	}
	line := func(y float64) {
		d.SetRGB255(82, 76, 70)
		d.SetLineWidth(max(1, scale))
		d.DrawLine(40*scale, y*scale, (width-40)*scale, y*scale)
		d.Stroke()
	}
	title := "Game summary"
	if !a.Summary {
		title = "Evaluation history"
	}
	text(title, 40, 58, 0, 510, 31, ivory)
	if grading.Mode == "rating" && a.Summary {
		text("Rating-aware", width*.56, 58, .5, 190, 21, ivory)
	}
	if game.Result != "*" {
		text(game.Result, width-40, 58, 1, 190, 31, gold)
	}
	line(86)
	for i, side := range []string{"White", "Black"} {
		x := width * (.25 + float64(i)*.5)
		name := side
		if v := []string{game.White, game.Black}[i]; v != "" && v != "?" {
			name += " · " + v
		}
		text(name, x, 132, .5, width/2-32, 21, ivory)
		if !a.Summary {
			continue
		}
		player := s.White
		if i == 1 {
			player = s.Black
		}
		accuracy := "—"
		if player.Accuracy != nil {
			accuracy = fmt.Sprintf("%.1f%%", *player.Accuracy)
		}
		text(accuracy, x, 200, .5, 300, 54, gold)
		unit := "moves"
		if player.Moves == 1 {
			unit = "move"
		}
		detail := fmt.Sprintf("Accuracy  ·  %d %s", player.Moves, unit)
		if rating := []int{grading.White, grading.Black}[i]; rating > 0 {
			detail += fmt.Sprintf("  ·  %d Elo", rating)
		}
		text(detail, x, 237, .5, 370, 21, ivory)
	}
	if a.Summary {
		line(266)
		var rows []badge
		for _, label := range []string{"Brilliant", "Great", "Only Move", "Best", "Excellent", "Good", "Inaccuracy", "Mistake", "Blunder", "Missed Chance", "Missed Win", "Forced"} {
			for _, b := range badges {
				if b.label == label && s.White.Counts[label]+s.Black.Counts[label] > 0 {
					rows = append(rows, b)
				}
			}
		}
		end := 850.0
		if a.Graph {
			end = 624
		}
		step := min(60.0, (end-276)/float64(max(1, len(rows))))
		for i, b := range rows {
			y := 276 + step*(float64(i)+.5)
			d.SetColor(b.fill)
			d.DrawRoundedRectangle((width/2-100)*scale, (y-14)*scale, 200*scale, 28*scale, 10*scale)
			d.Fill()
			text(b.label, width/2, y+7, .5, 192, 21, b.foreground())
			text(fmt.Sprint(s.White.Counts[b.label]), width*.25, y+8, .5, 100, 24, ivory)
			text(fmt.Sprint(s.Black.Counts[b.label]), width*.75, y+8, .5, 100, 24, ivory)
		}
	}
	if a.Graph {
		top := 680.0
		if !a.Summary {
			top = 220
		}
		if a.Summary {
			text("Evaluation history", 40, top-18, 0, 440, 21, ivory)
		}
		bottom := 830.0
		mid := (top + bottom) / 2
		d.SetRGB255(54, 50, 46)
		d.DrawRectangle(40*scale, top*scale, (width-80)*scale, (bottom-top)*scale)
		d.Fill()
		line(mid)
		d.SetColor(gold)
		d.SetLineWidth(max(1.5, 4*scale))
		for i, v := range s.Advantage {
			x := 40 + (width-80)*float64(i)/float64(len(s.Advantage)-1)
			y := mid - v*((bottom-top)/2-6)
			d.LineTo(x*scale, y*scale)
		}
		d.Stroke()
		text("Start", 40, 868, 0, 100, 21, ivory)
		text("White above  ·  Black below", width/2, 868, .5, 405, 21, ivory)
		text(strings.TrimSpace(report.Positions[len(report.Positions)-1].Label), width-40, 868, 1, 158, 21, ivory)
	}
	return png.Encode(dst, d.Image())
}
