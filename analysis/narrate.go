package analysis

import (
	"fmt"
	"slices"
	"strings"

	"github.com/notnil/chess"
)

// maxPV covers a short exchange and the quiet moves that confirm its result.
const maxPV = 10

// narrate explains every reviewed move. It states only board facts, scores and
// the engine's own continuation, and never names the grade, which can change
// with the player's rating.
func narrate(r *Report) {
	for i := range r.Positions {
		if n, ok := r.narrator(i); ok {
			if text := n.text(); text != "" {
				n.review.Reason = text
			}
		}
	}
}

func (r Report) narrator(i int) (narrator, bool) {
	if i < 1 || r.Positions[i].Review == nil {
		return narrator{}, false
	}
	before, after := r.Positions[i-1], r.Positions[i]
	start, err := chess.FEN(before.FEN)
	if err != nil {
		return narrator{}, false
	}
	n := narrator{before: before, after: after, review: after.Review, pos: chess.NewGame(start).Position()}
	if i > 1 && len(before.Move) >= 4 && captured(r.Positions[i-2].FEN, before.Move) {
		n.taken = before.Move[2:4]
	}
	return n, true
}

// lines returns the played and the recommended continuation, both starting
// with the move itself.
func (n narrator) lines() (played, best []step) {
	return follow(n.pos, n.after.Move+" "+fallback(n.after.PV, n.after.Best)), follow(n.pos, fallback(n.before.PV, n.before.Best))
}

func captured(fen, move string) bool {
	start, err := chess.FEN(fen)
	if err != nil {
		return false
	}
	steps := follow(chess.NewGame(start).Position(), move)
	return len(steps) == 1 && steps[0].capture()
}

type narrator struct {
	before, after Evaluation
	review        *Review
	pos           *chess.Position
	taken         string // Square of a capture made on the previous move.
}

func (n narrator) text() string {
	played, best := n.lines()
	if len(played) == 0 || len(best) == 0 {
		return ""
	}
	fact := describe(n.pos, played[0], n.taken)
	switch n.after.Terminal {
	case "checkmate":
		return n.review.Side + " delivers checkmate."
	case "stalemate":
		return "This is stalemate, so the game ends in a draw." + n.better(best)
	case "draw":
		return "The game ends in an automatic draw." + n.better(best)
	}
	own := sentence(played[0].san, fact)
	switch {
	case n.review.Label == "Forced":
		return "This was the only legal move. " + n.state()
	case n.review.Label == "Brilliant":
		return n.review.Reason + n.forcedMate()
	case n.after.Move != n.before.Best && n.review.Loss >= .05:
		text, cited := n.problem(played, best)
		if cited {
			best = best[:1] // The line is already in the text.
		}
		return strings.TrimSpace(text+" "+n.change()) + n.better(best)
	case n.after.Move != n.before.Best && n.review.Loss >= .01:
		alternative := "The engine slightly prefers " + best[0].san
		if why := describe(n.pos, best[0], n.taken); why != "" {
			alternative += ", which " + why
		}
		return strings.TrimSpace(own + " " + alternative + ".")
	case n.before.Comparison != nil && (n.review.Label == "Great" || n.review.Label == "Only Move"):
		second := n.before.Comparison.Second
		if other := follow(n.pos, second.Move); len(other) == 1 {
			lead := " The next best move, "
			if n.review.Label == "Only Move" {
				lead = " Nothing else comes close. The next best move, "
			}
			if own == "" {
				own = n.firstChoice()
			}
			return own + lead + other[0].san + ", scores " + displayScore(second.Score) + " instead of " + displayScore(n.before.Comparison.First.Score) + "."
		}
	}
	if mate := n.forcedMate(); mate != "" {
		return strings.TrimSpace(own + mate)
	}
	if own == "" && n.after.Move == n.before.Best {
		own = n.firstChoice()
	}
	return strings.TrimSpace(own + " " + n.state())
}

// problem says what the played move allows or misses, and whether the text
// already contains the better line.
func (n narrator) problem(played, best []step) (string, bool) {
	side, other := n.review.Side, opponent(n.review.Side)
	was, now := n.mate(n.before.Score), n.mate(n.after.Score)
	switch {
	case now < 0 && was >= 0:
		text := fmt.Sprintf("This allows a forced mate in %d", -now)
		if len(played) > 1 {
			text += ", starting with " + numbered(played[1:2])
		}
		return text + ".", false
	case was > 0 && now <= 0:
		return fmt.Sprintf("This lets a forced mate slip. %s mates in %d.", best[0].san, was), false
	}
	lost, lostEnd := exchange(n.pos, played)
	won, wonEnd := exchange(n.pos, best)
	// The score must agree before blaming a lost piece on this move alone.
	if lostEnd > 0 && wonEnd < 0 && lost.net <= -2 && n.dropped() >= 200 {
		return fmt.Sprintf("This loses %s after %s.", lost.what, numbered(played[1:lostEnd+1])), false
	}
	if lostEnd >= 0 && wonEnd >= 0 && lost.net < won.net {
		switch {
		case lost.net < 0 && lostEnd > 0 && won.net >= 0:
			return fmt.Sprintf("This loses %s after %s.", lost.what, numbered(played[1:lostEnd+1])), false
		case lost.net > 0:
			return fmt.Sprintf("This wins %s, but %s wins %s.", lost.what, numbered(best[:wonEnd+1]), won.what), true
		case won.net > 0:
			return fmt.Sprintf("This misses a line where %s wins %s: %s.", side, won.what, numbered(best[:wonEnd+1])), true
		}
	}
	if len(played) < 2 {
		return sentence(played[0].san, describe(n.pos, played[0], n.taken)), false
	}
	target := ""
	if played[0].capture() {
		target = played[0].move.S2().String()
	}
	if why := describe(played[0].next, played[1], target); why != "" {
		return other + "’s best reply is " + played[1].san + ", which " + why + ".", false
	}
	return "", false
}

func (n narrator) better(best []step) string {
	if n.after.Move == n.before.Best {
		return ""
	}
	line := ""
	if len(best) >= 3 {
		line = numbered(best[:3])
	}
	why := describe(n.pos, best[0], n.taken)
	switch {
	case why == "" && line != "":
		return " The engine prefers " + line + "."
	case why == "":
		return " " + best[0].san + " was better."
	}
	text := " " + best[0].san + " was better. It " + why + "."
	if line != "" {
		text += " The engine expects " + line + "."
	}
	return text
}

// dropped is the fall in centipawns for the player who moved.
func (n narrator) dropped() int {
	if n.before.Unit != "cp" || n.after.Unit != "cp" {
		return 0
	}
	if n.review.Side == "Black" {
		return n.after.Value - n.before.Value
	}
	return n.before.Value - n.after.Value
}

// mate returns moves to mate for the player who moved, negative if against.
func (n narrator) mate(s Score) int {
	if s.Unit != "mate" {
		return 0
	}
	if n.review.Side == "Black" {
		return -s.Value
	}
	return s.Value
}

func (n narrator) forcedMate() string {
	if m := n.mate(n.after.Score); m > 0 {
		return fmt.Sprintf(" It forces mate in %d.", m)
	}
	return ""
}

func (n narrator) standing(s Score) string {
	value := s.Value
	if n.review.Side == "Black" {
		value = -value
	}
	switch {
	case s.Unit == "mate" && value > 0 || value >= 300:
		return "winning"
	case s.Unit == "mate" || value <= -300:
		return "losing"
	case value >= 100:
		return "clearly better"
	case value >= 30:
		return "slightly better"
	case value > -30:
		return "about equal"
	case value > -100:
		return "slightly worse"
	}
	return "clearly worse"
}

func (n narrator) firstChoice() string {
	return n.review.Recommended + " is the engine’s first choice."
}

func (n narrator) state() string {
	if n.standing(n.after.Score) == "about equal" {
		return fmt.Sprintf("The position is about equal (%s).", displayScore(n.after.Score))
	}
	return fmt.Sprintf("%s is %s (%s).", n.review.Side, n.standing(n.after.Score), displayScore(n.after.Score))
}

func (n narrator) change() string {
	was, now := n.standing(n.before.Score), n.standing(n.after.Score)
	from, to := displayScore(n.before.Score), displayScore(n.after.Score)
	if was == now {
		return fmt.Sprintf("%s is still %s, but the score slips from %s to %s.", n.review.Side, now, from, to)
	}
	return fmt.Sprintf("%s goes from %s to %s (%s to %s).", n.review.Side, was, now, from, to)
}

type step struct {
	move  *chess.Move
	san   string
	next  *chess.Position
	black bool
	count int
}

func (s step) capture() bool {
	return s.move.HasTag(chess.Capture) || s.move.HasTag(chess.EnPassant)
}

// follow plays UCI moves and stops at the first illegal one.
func follow(pos *chess.Position, line string) []step {
	var steps []step
	fields := strings.Fields(pos.String())
	count, black := 1, fields[1] == "b"
	if len(fields) > 5 {
		fmt.Sscan(fields[5], &count)
	}
	for _, uci := range strings.Fields(line) {
		moves := pos.ValidMoves()
		i := slices.IndexFunc(moves, func(m *chess.Move) bool { return m.String() == uci })
		if i < 0 {
			break
		}
		next := pos.Update(moves[i])
		steps = append(steps, step{moves[i], chess.AlgebraicNotation{}.Encode(pos, moves[i]), next, black, count})
		if black {
			count++
		}
		pos, black = next, !black
	}
	return steps
}

func numbered(steps []step) string {
	var out []string
	for i, s := range steps {
		switch {
		case !s.black:
			out = append(out, fmt.Sprintf("%d. %s", s.count, s.san))
		case i == 0:
			out = append(out, fmt.Sprintf("%d... %s", s.count, s.san))
		default:
			out = append(out, s.san)
		}
	}
	return strings.Join(out, " ")
}

type swing struct {
	net  int
	verb string // Such as "loses".
	what string // Such as "a rook for a knight".
}

// piece reports a swing worth at least a minor piece for a pawn.
func (s swing) piece() bool { return s.net >= 2 || s.net <= -2 }

// exchange compares material after a line with the start, for the side that
// moves first. It returns the index of the deciding capture, or -1 when too few
// quiet moves follow to trust the result.
func exchange(pos *chess.Position, steps []step) (swing, int) {
	last := 0
	for i, s := range steps {
		if s.move.Promo() != chess.NoPieceType {
			return swing{}, -1
		}
		if s.capture() {
			last = i
		}
	}
	at := func(i int) swing { return material(pos.Board(), steps[i].next.Board(), pos.Turn()) }
	result := at(len(steps) - 1)
	if quiet := len(steps) - 1 - last; quiet >= 3 || quiet == 2 && result.piece() {
		return result, last // Pawns need longer, as they are often won back.
	}
	// The line stops in a new exchange. A piece won or lost before a pause
	// still counts, but only if the later captures do not undo it.
	for i := last - 3; i >= 0; i-- {
		if !steps[i].capture() || steps[i+1].capture() || steps[i+2].capture() {
			continue
		}
		if early := at(i); early.piece() && result.piece() && early.net > 0 == (result.net > 0) {
			return early, i
		}
		break
	}
	return swing{}, -1
}

var worth = map[chess.PieceType]int{chess.Queen: 9, chess.Rook: 5, chess.Bishop: 3, chess.Knight: 3, chess.Pawn: 1}

func material(from, to *chess.Board, side chess.Color) swing {
	count := func(b *chess.Board) map[chess.Piece]int {
		pieces := map[chess.Piece]int{}
		for _, p := range b.SquareMap() {
			pieces[p]++
		}
		return pieces
	}
	was, now := count(from), count(to)
	var net int
	var lost, won []string
	for _, kind := range []chess.PieceType{chess.Queen, chess.Rook, chess.Bishop, chess.Knight, chess.Pawn} {
		mine, theirs := chess.NewPiece(kind, side), chess.NewPiece(kind, side.Other())
		change := was[theirs] - now[theirs] - (was[mine] - now[mine])
		net += change * worth[kind]
		if change < 0 {
			lost = append(lost, pieces(kind, -change))
		} else if change > 0 {
			won = append(won, pieces(kind, change))
		}
	}
	verb, first, second := "loses", lost, won
	if net > 0 {
		verb, first, second = "wins", won, lost
	}
	if net == 0 {
		return swing{}
	}
	text := strings.Join(first, " and ")
	if len(second) > 0 {
		text += " for " + strings.Join(second, " and ")
	}
	return swing{net, verb, text}
}

func pieces(kind chess.PieceType, n int) string {
	if n == 1 {
		return "a " + kindName(kind)
	}
	words := []string{2: "two", 3: "three"}
	if n < len(words) {
		return words[n] + " " + kindName(kind) + "s"
	}
	return fmt.Sprintf("%d %ss", n, kindName(kind))
}

func kindName(kind chess.PieceType) string {
	return map[chess.PieceType]string{chess.King: "king", chess.Queen: "queen", chess.Rook: "rook", chess.Bishop: "bishop", chess.Knight: "knight", chess.Pawn: "pawn"}[kind]
}

// describe lists what a move visibly does, such as "takes the pawn on e5 and
// gives check". It returns an empty string when nothing stands out.
func describe(pos *chess.Position, s step, taken string) string {
	m, board := s.move, pos.Board()
	piece := board.Piece(m.S1())
	var facts []string
	home := chess.Rank1
	if piece.Color() == chess.Black {
		home = chess.Rank8
	}
	switch {
	case m.HasTag(chess.KingSideCastle):
		facts = append(facts, "castles kingside")
	case m.HasTag(chess.QueenSideCastle):
		facts = append(facts, "castles queenside")
	case m.HasTag(chess.EnPassant):
		facts = append(facts, "takes a pawn en passant")
	case m.HasTag(chess.Capture) && m.S2().String() == taken:
		facts = append(facts, "recaptures on "+taken)
	case m.HasTag(chess.Capture):
		facts = append(facts, "takes the "+pieceAt(board, m.S2()))
	case s.count <= 15 && m.S1().Rank() == home && undeveloped(piece.Type(), m.S1().File()):
		facts = append(facts, "develops the "+kindName(piece.Type()))
	case piece.Type() == chess.Pawn && slices.Contains([]string{"d4", "e4", "d5", "e5"}, m.S2().String()):
		facts = append(facts, "takes space in the center")
	case piece.Type() == chess.Rook && openFile(board, m.S2()):
		facts = append(facts, "puts the rook on the open "+m.S2().File().String()+"-file")
	}
	if m.Promo() != chess.NoPieceType {
		facts = append(facts, "promotes to a "+kindName(m.Promo()))
	}
	if s.next.Status() == chess.Checkmate {
		facts = append(facts, "delivers checkmate")
	} else if m.HasTag(chess.Check) {
		facts = append(facts, "gives check")
	}
	if len(facts) < 2 {
		if target := threat(s.next.Board(), m.S2()); target != "" {
			facts = append(facts, "attacks the "+target)
		}
	}
	if len(facts) == 0 {
		if target := rescue(board, s.next.Board(), m); target != "" {
			facts = append(facts, "defends the "+target)
		} else if piece.Type() != chess.King && endangered(board, m.S1()) && !endangered(s.next.Board(), m.S2()) {
			facts = append(facts, "moves the "+kindName(piece.Type())+" out of danger")
		}
	}
	return strings.Join(facts, " and ")
}

func undeveloped(kind chess.PieceType, f chess.File) bool {
	return kind == chess.Knight && (f == chess.FileB || f == chess.FileG) || kind == chess.Bishop && (f == chess.FileC || f == chess.FileF)
}

// endangered reports an attack by a cheaper piece, or any attack on a piece
// without a defender.
func endangered(b *chess.Board, target chess.Square) bool {
	p := b.Piece(target)
	for sq, q := range b.SquareMap() {
		if q.Color() != p.Color() && attacks(b, sq, target) && (worth[q.Type()] < worth[p.Type()] && q.Type() != chess.King || !defended(b, target)) {
			return true
		}
	}
	return false
}

// rescue names an attacked piece that only the moved one now defends.
func rescue(was, now *chess.Board, m *chess.Move) string {
	best, name := 0, ""
	for sq, p := range now.SquareMap() {
		if p.Color() != now.Piece(m.S2()).Color() || p.Type() == chess.King || sq == m.S2() || !attacks(now, m.S2(), sq) {
			continue
		}
		if !endangered(was, sq) || endangered(now, sq) {
			continue
		}
		if v := worth[p.Type()]; v > best || v == best && pieceAt(now, sq) < name {
			best, name = v, pieceAt(now, sq)
		}
	}
	return name
}

func openFile(b *chess.Board, s chess.Square) bool {
	for sq, p := range b.SquareMap() {
		if p.Type() == chess.Pawn && sq.File() == s.File() {
			return false
		}
	}
	return true
}

// threat names the most valuable piece the moved one attacks, provided that it
// is worth more than the attacker or has no defender.
func threat(b *chess.Board, from chess.Square) string {
	piece, best, name := b.Piece(from), 0, ""
	for sq, p := range b.SquareMap() {
		value := worth[p.Type()]
		if p.Color() == piece.Color() || value == 0 || value < best || !attacks(b, from, sq) {
			continue
		}
		if value <= worth[piece.Type()] && defended(b, sq) {
			continue
		}
		if value == best && name < pieceAt(b, sq) {
			continue
		}
		best, name = value, pieceAt(b, sq)
	}
	return name
}

func defended(b *chess.Board, target chess.Square) bool {
	for sq, p := range b.SquareMap() {
		if sq != target && p.Color() == b.Piece(target).Color() && attacks(b, sq, target) {
			return true
		}
	}
	return false
}

// attacks ignores pins, like a player counting attackers.
func attacks(b *chess.Board, from, to chess.Square) bool {
	dx, dy := int(to.File())-int(from.File()), int(to.Rank())-int(from.Rank())
	ax, ay := max(dx, -dx), max(dy, -dy)
	if ax == 0 && ay == 0 {
		return false
	}
	p := b.Piece(from)
	switch p.Type() {
	case chess.Knight:
		return ax*ay == 2
	case chess.King:
		return max(ax, ay) == 1
	case chess.Pawn:
		return ax == 1 && (p.Color() == chess.White && dy == 1 || p.Color() == chess.Black && dy == -1)
	case chess.Bishop:
		if ax != ay {
			return false
		}
	case chess.Rook:
		if ax != 0 && ay != 0 {
			return false
		}
	case chess.Queen:
		if ax != ay && ax != 0 && ay != 0 {
			return false
		}
	default:
		return false
	}
	n := max(ax, ay)
	for i := 1; i < n; i++ {
		if b.Piece(chess.NewSquare(chess.File(int(from.File())+dx/n*i), chess.Rank(int(from.Rank())+dy/n*i))) != chess.NoPiece {
			return false
		}
	}
	return true
}

func sentence(san, fact string) string {
	if fact == "" {
		return ""
	}
	return san + " " + fact + "."
}

func opponent(side string) string {
	if side == "White" {
		return "Black"
	}
	return "White"
}

func fallback(line, move string) string {
	if line == "" {
		return move
	}
	return line
}
