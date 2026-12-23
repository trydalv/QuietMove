package chessgif

import (
	"chessgif/analysis"
	"github.com/notnil/chess"
	"strconv"
	"strings"
)

// Positions validates the PGN and includes the starting position so that
// every move can be compared against its alternatives in the prior position.
func Positions(pgn string) ([]analysis.Position, error) {
	list, _, err := GamePositions(pgn)
	return list, err
}

type GameInfo struct {
	White    string `json:"white"`
	Black    string `json:"black"`
	Result   string `json:"result"`
	WhiteElo int    `json:"whiteElo,omitempty"`
	BlackElo int    `json:"blackElo,omitempty"`
}

func pgnRating(tag string) int {
	n, err := strconv.Atoi(strings.TrimSpace(tag))
	if err != nil || n < 1 || n > 4000 {
		return 0
	}
	return n
}

func GamePositions(pgn string) ([]analysis.Position, GameInfo, error) {
	return CommentedPositions(pgn, nil)
}

// CommentedPositions reports only mainline PGN comments, indexed by ply.
func CommentedPositions(pgn string, comment func(int, string)) ([]analysis.Position, GameInfo, error) {
	r, err := parseComments(pgn, comment)
	if err != nil {
		return nil, GameInfo{}, err
	}
	list := make([]analysis.Position, len(r.positions))
	for i, pos := range r.positions {
		p := analysis.Position{FEN: pos.String(), Label: "Start", EP: LegalEP(pos)}
		if i > 0 {
			p.Label = r.labels[i-1]
			p.Move = r.moves[i-1].String()
		}
		switch pos.Status() {
		case chess.Checkmate:
			p.Terminal = "checkmate"
		case chess.Stalemate:
			p.Terminal = "stalemate"
		default:
			if i == len(r.positions)-1 && r.automaticDraw {
				p.Terminal = "draw"
			}
		}
		list[i] = p
	}
	return list, GameInfo{White: r.tags["White"], Black: r.tags["Black"], Result: r.result,
		WhiteElo: pgnRating(r.tags["WhiteElo"]), BlackElo: pgnRating(r.tags["BlackElo"])}, nil
}

// LegalEP omits nominal targets when no legal capture exists, including pins.
func LegalEP(pos *chess.Position) string {
	if pos.EnPassantSquare() != chess.NoSquare {
		for _, m := range pos.ValidMoves() {
			if m.HasTag(chess.EnPassant) {
				return m.S2().String()
			}
		}
	}
	return ""
}
