package chessgif

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/notnil/chess"
)

type replay struct {
	tags          map[string]string
	positions     []*chess.Position
	moves         []*chess.Move
	labels        []string
	result        string
	automaticDraw bool
}

// Keep unknown tokens so that malformed moves cannot silently disappear.
var token = regexp.MustCompile(`(?s)^([[:space:]]+|\[(\w+)\s+"((?:[^"\\]|\\.)*)"\s*\]|\{[^}]*\}|;[^\n]*|\(|\)|\$\d+|\d+\.+|\.+|[!?]+|[^\s(){}\[\];$]+)`)

var moveNumber = regexp.MustCompile(`^\d+\.(?:\.\.)?$`)

func parse(pgn string) (*replay, error) {
	return parseComments(pgn, nil)
}

func parseComments(pgn string, comment func(int, string)) (*replay, error) {
	r := &replay{tags: make(map[string]string)}
	var san []string
	depth := 0
	for s := strings.TrimPrefix(pgn, "\uFEFF"); len(s) > 0; {
		m := token.FindStringSubmatch(s)
		if m == nil {
			return nil, fmt.Errorf("malformed PGN near %.32q", s)
		}
		t := m[0]
		s = s[len(t):]
		switch t[0] {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return nil, fmt.Errorf("unexpected ')' in PGN")
			}
		case '{':
			if depth == 0 && comment != nil {
				comment(len(san), t)
			}
			continue
		case ';', '$', '!', '?':
			continue
		case '[':
			if len(san) > 0 {
				return nil, fmt.Errorf("expected a single game")
			}
			r.tags[m[2]] = strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(m[3])
		default:
			if depth > 0 || strings.TrimSpace(t) == "" || t == "..." || moveNumber.MatchString(t) {
				continue
			}
			if strings.HasSuffix(t, ".") {
				return nil, fmt.Errorf("invalid PGN token %q", t)
			}
			if r.result != "" {
				return nil, fmt.Errorf("unexpected text after game result: %q", t)
			}
			switch t {
			case "*", "1-0", "0-1", "1/2-1/2":
				r.result = t
			default:
				san = append(san, strings.ReplaceAll(strings.TrimRight(t, "!?"), "0", "O"))
			}
		}
	}
	if depth != 0 {
		return nil, fmt.Errorf("unterminated PGN variation")
	}
	if len(san) == 0 {
		return nil, fmt.Errorf("no moves in PGN")
	}
	game := chess.NewGame()
	if fen, ok := r.tags["FEN"]; ok {
		start, err := chess.FEN(fen)
		if err != nil {
			return nil, err
		}
		game = chess.NewGame(start)
	}
	for _, move := range san {
		pos := game.Position()
		dots := ". "
		if pos.Turn() == chess.Black {
			dots = "... "
		}
		label := strings.Fields(pos.String())[5] + dots + move
		if err := game.MoveStr(move); err != nil {
			return nil, fmt.Errorf("invalid move %s: %w", label, err)
		}
		r.labels = append(r.labels, label)
	}
	r.positions, r.moves = game.Positions(), game.Moves()
	r.automaticDraw = game.Outcome() == chess.Draw
	if r.result == "" {
		r.result = r.tags["Result"]
	}
	if r.result == "" {
		r.result = string(game.Outcome())
	}
	return r, nil
}
