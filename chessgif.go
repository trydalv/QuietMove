// Package chessgif converts PGNs to GIFs and exposes Quiet Move's replay API.
package chessgif

import (
	"context"
	_ "embed"
	"image"
	"image/color"
	"image/gif"
	"io"

	"chessgif/analysis"
	"chessgif/replay"
	"github.com/notnil/chess"
)

// SamplePGN is the Opera Game bundled with the local web app.
//
//go:embed examples/sample.pgn
var SamplePGN string

// Keep the original public types and their methods available at the module root.
type (
	Options      = replay.Options
	Timing       = replay.Timing
	Annotations  = replay.Annotations
	GameInfo     = replay.GameInfo
	BadgeStyle   = replay.BadgeStyle
	RecapOptions = replay.RecapOptions
)

func DefaultOptions() Options                               { return replay.DefaultOptions() }
func Convert(dst io.Writer, src io.Reader, o Options) error { return replay.Convert(dst, src, o) }
func ConvertReviewed(dst io.Writer, src io.Reader, o Options, a Annotations, report analysis.Report) error {
	return replay.ConvertReviewed(dst, src, o, a, report)
}
func RenderReviewed(src io.Reader, o Options, a Annotations, report analysis.Report) (*gif.GIF, error) {
	return replay.RenderReviewed(src, o, a, report)
}
func RenderContext(ctx context.Context, src io.Reader, o Options, a Annotations, report analysis.Report) (*gif.GIF, error) {
	return replay.RenderContext(ctx, src, o, a, report)
}
func CheckFrameBudget(pgn string, o Options, a Annotations) error {
	return replay.CheckFrameBudget(pgn, o, a)
}
func WriteRecap(dst io.Writer, game GameInfo, report analysis.Report, grading analysis.Grading, a RecapOptions) error {
	return replay.WriteRecap(dst, game, report, grading, a)
}
func Positions(pgn string) ([]analysis.Position, error) { return replay.Positions(pgn) }
func GamePositions(pgn string) ([]analysis.Position, GameInfo, error) {
	return replay.GamePositions(pgn)
}
func CommentedPositions(pgn string, comment func(int, string)) ([]analysis.Position, GameInfo, error) {
	return replay.CommentedPositions(pgn, comment)
}
func Variation(pgn string, ply int, moves []string) (*chess.Game, error) {
	return replay.Variation(pgn, ply, moves)
}
func LegalEP(pos *chess.Position) string                    { return replay.LegalEP(pos) }
func ReplayArtwork() ([]color.RGBA, map[string]image.Image) { return replay.ReplayArtwork() }
func BadgeStyles() ([]BadgeStyle, error)                    { return replay.BadgeStyles() }
