package analysis

import (
	"fmt"
	"slices"
	"strings"

	"github.com/notnil/chess"
)

// maxPV covers a short exchange and the quiet moves that confirm its result.
const maxPV = 10

// narrate explains every reviewed move like a neutral commentator. Reason makes
// one point in at most two short sentences and leaves out what the board and
// the badge already show. Detail holds the scores and lines behind it. Neither
// names the grade, which can change with the player's rating.
func narrate(r *Report) {
	for i := range r.Positions {
		n, ok := r.narrator(i)
		if !ok {
			continue
		}
		if played, best := n.lines(); len(played) > 0 && len(best) > 0 {
			if n.costly() && n.after.Terminal == "" {
				n.review.Cause = n.cause(played, best)
				if n.review.Label == "Missed Chance" && !n.review.Cause.chance() {
					n.review.Label = "Blunder"
				}
			}
			n.review.Reason, n.review.Detail = n.text(played, best), n.detail(played, best)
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
	for _, p := range r.Positions[i:min(i+5, len(r.Positions))] {
		n.game += p.Move + " "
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
	game          string // The played move and the four after it.
}

// costly is the expected-point loss from which a move gets a reason.
const costly = .05

func (n narrator) costly() bool {
	return n.after.Move != n.before.Best && n.review.Loss >= costly && n.review.Label != "Forced"
}

func (n narrator) text(played, best []step) string {
	stronger := ""
	if n.costly() {
		stronger = " " + best[0].san + " was stronger."
	}
	switch n.after.Terminal {
	case "checkmate":
		return "Checkmate."
	case "stalemate":
		return "Stalemate, so the game is drawn." + stronger
	case "draw":
		return "The game is drawn." + stronger
	}
	switch {
	case n.review.Label == "Forced":
		return "The only legal move."
	case n.review.Label == "Brilliant":
		return n.sacrifice(played)
	case n.costly():
		text, complete := n.cost()
		if complete {
			return text
		}
		return text + stronger
	case n.review.Label == "Great" || n.review.Label == "Only Move":
		if text := n.contrast(played[0]); text != "" {
			return text
		}
	}
	if m := n.mate(n.after.Score); m > 0 {
		return fmt.Sprintf("Forces mate in %d.", m)
	}
	// The engine may expect the opponent to decline what the game accepted.
	for _, line := range [][]step{played, follow(n.pos, n.game)} {
		if text := n.offer(line); text != "" {
			return text
		}
	}
	if fact := describe(n.pos, played[0], n.taken); fact != "" {
		return sentence(fact)
	}
	return n.balance()
}

// offer names a sound sacrifice that the opponent takes at once.
func (n narrator) offer(played []step) string {
	if n.standing(n.after.Score) < equal || len(played) < 2 || !played[1].capture() || played[1].move.S2() != played[0].move.S2() {
		return ""
	}
	// The piece must stay lost for a while. Otherwise it is only a trade.
	if len(played) < 5 {
		return ""
	}
	at := func(i int) swing { return material(n.pos.Board(), played[i].next.Board(), n.pos.Turn()) }
	given := at(2)
	if given.net > -1 || at(4).net > -1 || !strings.Contains(given.what, " for ") {
		return ""
	}
	return "Sacrifices " + given.what + "."
}

// cost says what a poor move gives away, from its proven cause if there is one.
// The flag reports that the text is complete without naming the stronger move.
func (n narrator) cost() (string, bool) {
	if n.review.Cause != nil {
		return n.review.Cause.text(n.review.Side)
	}
	return n.shift(), false
}

// Standings run from losing to winning for the player who moved.
const (
	losing = iota - 3
	muchWorse
	bitWorse
	equal
	bitBetter
	muchBetter
	winning
)

func (n narrator) standing(s Score) int {
	value := s.Value
	if n.review.Side == "Black" {
		value = -value
	}
	switch {
	case s.Unit == "mate" && value > 0 || value >= 300:
		return winning
	case s.Unit == "mate" || value <= -300:
		return losing
	case value >= 100:
		return muchBetter
	case value >= 30:
		return bitBetter
	case value > -30:
		return equal
	case value > -100:
		return bitWorse
	}
	return muchWorse
}

// shift puts the change in the score into words.
func (n narrator) shift() string {
	was, now := n.standing(n.before.Score), n.standing(n.after.Score)
	other := opponent(n.review.Side)
	switch {
	case was <= now && now > equal:
		return "Gives up part of the advantage."
	case was <= now && now >= bitWorse:
		return "Loses a little ground."
	case was <= now:
		return "Makes a difficult position worse."
	case now < equal:
		return "Gives " + other + " " + map[int]string{bitWorse: "a small edge", muchWorse: "a clear advantage", losing: "a winning position"}[now] + "."
	case was == winning && now == muchBetter:
		return "Makes the win harder."
	case was == winning:
		return "Lets the win slip."
	case was == muchBetter && now == bitBetter:
		return "Gives up most of the advantage."
	case was == muchBetter:
		return "Gives up the advantage."
	}
	return "Gives up the edge."
}

// contrast explains a strong move by what the next best one would give up.
func (n narrator) contrast(played step) string {
	if n.before.Comparison == nil {
		return ""
	}
	first, second := n.before.Comparison.First.Score, n.before.Comparison.Second
	line := follow(n.pos, second.Move)
	if len(line) == 0 {
		return ""
	}
	side, other := n.review.Side, opponent(n.review.Side)
	was, now := n.standing(first), n.standing(second.Score)
	result := ""
	switch {
	case now == losing:
		result = "loses"
	case now < equal && was > now:
		result = "leaves " + side + " worse"
	case was == winning && now <= bitBetter:
		result = "lets " + other + " back into the game"
	case now == equal && was > now:
		result = "gives up the advantage"
	case now == bitBetter && was > now:
		result = "leaves only a small edge"
	case was > equal:
		result = "gives up part of the advantage"
	}
	// Without a telling difference, what the move does says more.
	if result == "" || n.review.Label == "Great" && was > equal && now >= muchBetter && describe(n.pos, played, n.taken) != "" {
		if n.review.Label == "Great" {
			return ""
		}
		result = ""
	}
	alternative := line[0].san
	kind := n.pos.Board().Piece(line[0].move.S1()).Type()
	if line[0].capture() && played.capture() && line[0].move.S2() == played.move.S2() && kind != n.pos.Board().Piece(played.move.S1()).Type() {
		alternative = "taking with the " + kindName(kind)
	}
	if n.review.Label == "Great" {
		return "Stronger than " + alternative + ", which " + result + "."
	}
	keeps := map[int]string{
		winning: "keeps " + side + " winning", muchBetter: "keeps " + side + " on top", bitBetter: "keeps " + side + "’s edge", equal: "keeps the balance",
	}[was]
	if keeps == "" {
		keeps = "keeps " + side + " in the game"
	}
	text := "The only move that " + keeps + "."
	if result != "" {
		text += " " + sentence(alternative+" "+result)
	}
	return text
}

// sacrifice describes a brilliant move, whose best reply takes the moved piece.
func (n narrator) sacrifice(played []step) string {
	text := "A " + kindName(played[0].next.Board().Piece(played[0].move.S2()).Type()) + " sacrifice that "
	if n.mate(n.after.Score) > 0 {
		text += "forces mate."
		if len(played) > 2 && played[1].capture() && len(played[0].next.ValidMoves()) == 1 && played[2].next.Status() == chess.Checkmate {
			text += fmt.Sprintf(" %s has to take, and %s is checkmate.", opponent(n.review.Side), strings.TrimSuffix(played[2].san, "#"))
		}
		return text
	}
	switch n.standing(n.after.Score) {
	case winning:
		return text + "keeps " + n.review.Side + " winning."
	case muchBetter, bitBetter:
		return text + "keeps " + n.review.Side + " on top."
	}
	return text + "holds the balance."
}

// balance is the fallback for a sound move without a visible purpose.
func (n narrator) balance() string {
	was, now := n.standing(n.before.Score), n.standing(n.after.Score)
	if now == equal {
		return "The position is balanced."
	}
	leader, verb := n.review.Side, "has"
	if now < equal {
		leader, was, now = opponent(leader), -was, -now
	}
	if now == winning {
		return leader + " is winning."
	}
	if was >= now {
		verb = "keeps"
	}
	if now == muchBetter {
		return leader + " " + verb + " the upper hand."
	}
	return leader + " " + verb + " a small edge."
}

// detail lists the evidence, one fact per line.
func (n narrator) detail(played, best []step) string {
	from, to := displayScore(n.before.Score), displayScore(n.after.Score)
	if n.after.Terminal != "" {
		return ""
	}
	lines := []string{"Score " + to + "."}
	if n.after.Move != n.before.Best {
		lines[0] = "Score " + from + " → " + to + "."
	}
	if n.costly() {
		if len(played) > 2 {
			end := 4
			if _, last := exchange(n.pos, played); last > 0 {
				end = max(end, last+1)
			}
			lines = append(lines, "Expected: "+numbered(played[1:min(end, len(played))])+".")
		}
		lines = append(lines, "Stronger: "+numbered(best[:min(5, len(best))])+".")
		if c := n.review.Cause; c != nil && c.Line != "" {
			lines = append(lines, "Material: "+c.Line+".")
		}
	} else if n.after.Move != n.before.Best && n.review.Label != "Forced" {
		lines = append(lines, "The engine slightly prefers "+best[0].san+".")
	}
	if pair := n.before.Comparison; pair != nil && n.after.Move == n.before.Best {
		if other := follow(n.pos, pair.Second.Move); len(other) == 1 {
			lines = append(lines, "Next best: "+other[0].san+", "+displayScore(pair.Second.Score)+".")
		}
	}
	return strings.Join(lines, "\n")
}

// mate returns moves to mate for the player who moved, negative if against.
func (n narrator) mate(s Score) int { return s.mate(n.review.Side == "Black") }

type step struct {
	move  *chess.Move
	san   string
	next  *chess.Position
	black bool
	count int
}

// direct reports a check given by the moved piece itself.
func (s step) direct() bool {
	if !s.move.HasTag(chess.Check) {
		return false
	}
	b := s.next.Board()
	for sq, p := range b.SquareMap() {
		if p.Type() == chess.King && p.Color() != b.Piece(s.move.S2()).Color() {
			return attacks(b, s.move.S2(), sq)
		}
	}
	return false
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
	net   int
	what  string // Such as "a rook for a knight".
	piece string // Most valuable piece that changed hands.
}

// big reports a swing worth at least a minor piece for a pawn.
func (s swing) big() bool { return s.net >= 2 || s.net <= -2 }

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
	if quiet := len(steps) - 1 - last; quiet >= 3 || quiet == 2 && result.big() {
		return result, last // Pawns need longer, as they are often won back.
	}
	// The line stops in a new exchange. A piece won or lost before a pause
	// still counts, but only if the later captures do not undo it.
	for i := last - 3; i >= 0; i-- {
		if !steps[i].capture() || steps[i+1].capture() || steps[i+2].capture() {
			continue
		}
		if early := at(i); early.big() && result.big() && early.net > 0 == (result.net > 0) {
			return early, i
		}
		break
	}
	return lasting(pos, steps)
}

// lasting settles a line that stops in the middle of an exchange. It compares
// material only where the next move is no capture, and trusts what holds at the
// last three of those moments.
func lasting(pos *chess.Position, steps []step) (swing, int) {
	var calm []int
	for i := range steps[:len(steps)-1] {
		if !steps[i+1].capture() {
			calm = append(calm, i)
		}
	}
	if len(calm) < 3 {
		return swing{}, -1
	}
	calm = calm[len(calm)-3:]
	at := func(i int) swing { return material(pos.Board(), steps[i].next.Board(), pos.Turn()) }
	least, end := at(calm[0]), calm[0]
	for _, i := range calm[1:] {
		s := at(i)
		if s.net*least.net < 0 {
			return swing{}, -1
		}
		if max(s.net, -s.net) < max(least.net, -least.net) {
			least, end = s, i
		}
	}
	for end > 0 && !steps[end].capture() {
		end--
	}
	return least, end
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
	changes := map[chess.PieceType]int{}
	for kind := range worth {
		mine, theirs := chess.NewPiece(kind, side), chess.NewPiece(kind, side.Other())
		changes[kind] = was[theirs] - now[theirs] - (was[mine] - now[mine])
	}
	// A bishop for a knight is an even trade and not worth a mention.
	for changes[chess.Bishop]*changes[chess.Knight] < 0 {
		up := 1
		if changes[chess.Bishop] > 0 {
			up = -1
		}
		changes[chess.Bishop] += up
		changes[chess.Knight] -= up
	}
	var net int
	var lost, won []string
	piece := map[bool]string{}
	for _, kind := range []chess.PieceType{chess.Queen, chess.Rook, chess.Bishop, chess.Knight, chess.Pawn} {
		change := changes[kind]
		net += change * worth[kind]
		if change != 0 && piece[change > 0] == "" {
			piece[change > 0] = kindName(kind)
		}
		if change < 0 {
			lost = append(lost, pieces(kind, -change))
		} else if change > 0 {
			won = append(won, pieces(kind, change))
		}
	}
	first, second := lost, won
	if net > 0 {
		first, second = won, lost
	}
	if net == 0 {
		return swing{}
	}
	text := list(first)
	if len(second) > 0 {
		text += " for " + list(second)
	}
	return swing{net, text, piece[net > 0]}
}

func list(items []string) string {
	if last := len(items) - 1; last > 0 {
		return strings.Join(items[:last], ", ") + " and " + items[last]
	}
	return strings.Join(items, "")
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

// describe says what a move visibly does, such as "takes the bishop and attacks
// b2". It returns an empty string when nothing stands out.
func describe(pos *chess.Position, s step, taken string) string {
	m, board := s.move, pos.Board()
	piece, next := board.Piece(m.S1()), s.next.Board()
	if s.next.Status() == chess.Checkmate {
		return "delivers checkmate"
	}
	home := chess.Rank1
	if piece.Color() == chess.Black {
		home = chess.Rank8
	}
	check, main := m.HasTag(chess.Check), ""
	switch {
	case m.Promo() != chess.NoPieceType:
		main = "promotes to a " + kindName(m.Promo())
	case m.HasTag(chess.KingSideCastle):
		main = "castles kingside"
	case m.HasTag(chess.QueenSideCastle):
		main = "castles queenside"
	case m.HasTag(chess.EnPassant):
		main = "takes en passant"
	case m.HasTag(chess.Capture) && m.S2().String() == taken:
		main = "recaptures"
		if !check {
			main += " with the " + kindName(piece.Type())
		}
	case m.HasTag(chess.Capture):
		main = "takes the " + kindName(board.Piece(m.S2()).Type())
	case s.count <= 15 && m.S1().Rank() == home && undeveloped(piece.Type(), m.S1().File()):
		main = "develops the " + kindName(piece.Type())
	case s.count <= 15 && piece.Type() == chess.Pawn && slices.Contains([]string{"d4", "e4", "d5", "e5"}, m.S2().String()):
		main = "takes space in the center"
	case piece.Type() == chess.Rook && openFile(board, m.S2()):
		main = "puts the rook on the open " + m.S2().File().String() + "-file"
	}
	if check && main != "" {
		return main + " with check"
	}
	if target := threat(next, m.S2()); target != chess.NoSquare && piece.Type() != chess.King {
		attack := "attacks " + short(next, target, true)
		if check {
			return "gives check and " + attack
		}
		if main != "" {
			return main + " and " + attack
		}
		return attack
	}
	switch {
	case check:
		return "gives check"
	case main != "":
		return main
	}
	if target := rescue(board, next, m); target != chess.NoSquare {
		return "defends " + short(next, target, true)
	}
	if piece.Type() != chess.King && endangered(board, m.S1()) && !endangered(next, m.S2()) {
		return "moves the " + kindName(piece.Type()) + " to safety"
	}
	return ""
}

// short names a pawn by its square and any other piece by its kind.
func short(b *chess.Board, s chess.Square, article bool) string {
	kind := b.Piece(s).Type()
	switch {
	case kind == chess.Pawn && article:
		return s.String()
	case kind == chess.Pawn:
		return "the pawn on " + s.String()
	case article:
		return "the " + kindName(kind)
	}
	return kindName(kind)
}

func the(b *chess.Board, s chess.Square) string {
	if b.Piece(s).Type() == chess.Pawn {
		return "the pawn on " + s.String()
	}
	return "the " + kindName(b.Piece(s).Type())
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

// rescue finds the most valuable attacked piece that the moved one now defends.
func rescue(was, now *chess.Board, m *chess.Move) chess.Square {
	found := chess.NoSquare
	for sq, p := range now.SquareMap() {
		if p.Color() != now.Piece(m.S2()).Color() || p.Type() == chess.King || sq == m.S2() || !attacks(now, m.S2(), sq) {
			continue
		}
		if endangered(was, sq) && !endangered(now, sq) && prefer(now, sq, found) {
			found = sq
		}
	}
	return found
}

// prefer orders targets by value, then by square so that results repeat.
func prefer(b *chess.Board, s, than chess.Square) bool {
	if than == chess.NoSquare {
		return true
	}
	a, c := worth[b.Piece(s).Type()], worth[b.Piece(than).Type()]
	return a > c || a == c && s < than
}

func openFile(b *chess.Board, s chess.Square) bool {
	for sq, p := range b.SquareMap() {
		if p.Type() == chess.Pawn && sq.File() == s.File() {
			return false
		}
	}
	return true
}

// threat finds the most valuable piece the moved one attacks, provided that it
// is worth more than the attacker or has no defender.
func threat(b *chess.Board, from chess.Square) chess.Square {
	piece, found := b.Piece(from), chess.NoSquare
	for sq, p := range b.SquareMap() {
		if p.Color() == piece.Color() || p.Type() == chess.King || !attacks(b, from, sq) {
			continue
		}
		if worth[p.Type()] <= worth[piece.Type()] && defended(b, sq) {
			continue
		}
		if prefer(b, sq, found) {
			found = sq
		}
	}
	return found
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

func sentence(text string) string {
	if text == "" {
		return ""
	}
	// Moves keep their notation: "exd5" must not become "Exd5".
	if word := strings.Fields(text)[0]; !strings.ContainsAny(word, "12345678") {
		text = strings.ToUpper(text[:1]) + text[1:]
	}
	return text + "."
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
