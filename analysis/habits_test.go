package analysis

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestHabits(t *testing.T) {
	move := func(ply int, loss float64, c *Cause) PlayedMove { return PlayedMove{Ply: ply, Loss: loss, Cause: c} }
	theirs := func(m PlayedMove) PlayedMove { m.Opponent = true; return m }
	exposed := func(piece string) *Cause { return &Cause{Kind: LostMaterial, Slip: Exposed, Piece: piece} }
	fork := &Cause{Kind: LostToCheck, Slip: Exposed, Theme: Fork, Piece: "rook"}
	h := HabitsOf([]PlayedGame{
		{gradingVersion, reasonVersion, []PlayedMove{
			move(3, .10, exposed("knight")), move(9, .30, exposed("bishop")), move(11, .04, exposed("queen")),
			theirs(move(4, .20, exposed("knight"))), theirs(move(6, .50, &Cause{Kind: AllowedMate})), move(15, .90, nil),
		}},
		{0, 0, []PlayedMove{move(5, .80, fork)}},
		{gradingVersion - 1, reasonVersion, []PlayedMove{
			move(7, .20, exposed("knight")), move(21, .70, fork), move(23, .15, &Cause{Kind: LostMaterial, Piece: "pawn"}),
		}},
	})
	if h.Games != 2 || h.Costly != 6 || h.Explained != 5 || h.Unclear != 1 || !reflect.DeepEqual(h.Outdated, []int{1, 2}) {
		t.Errorf("%+v", h)
	}
	if len(h.Habits) != 2 {
		t.Fatalf("%+v", h.Habits)
	}
	// A repeated mistake comes before a single one that cost more.
	a, b := h.Habits[0], h.Habits[1]
	if a.Key != "exposes" || !a.Repeated || a.Count != 3 || a.Games != 2 || a.Opponent != 1 || a.Detail != "2 knights, 1 bishop" {
		t.Errorf("%+v", a)
	}
	if a.Moves[0].Ply != 9 || a.Moves[0].Game != 0 || a.Moves[1].Ply != 7 || a.Moves[1].Game != 2 {
		t.Errorf("not the most expensive first: %+v", a.Moves)
	}
	if b.Key != "allows-tactics" || b.Repeated || b.Detail != "1 fork" {
		t.Errorf("%+v", b)
	}
	// Two games of thirty are no habit.
	games := make([]PlayedGame, 30)
	for i := range games {
		games[i].ReasonVersion = reasonVersion
		if i < 2 {
			games[i].Moves = []PlayedMove{move(1, .3, fork)}
		}
	}
	if h := HabitsOf(games); len(h.Habits) != 1 || h.Habits[0].Repeated || h.Habits[0].Games != 2 {
		t.Errorf("%+v", h.Habits)
	}
	// Pages expect lists, never null.
	data, _ := json.Marshal(HabitsOf(nil))
	if strings.Contains(string(data), "null") {
		t.Errorf("%s", data)
	}
}

// Every kind belongs to a habit, except a loss that shows no pattern.
func TestHabitOfEveryKind(t *testing.T) {
	seen := map[string]string{}
	for _, c := range []Cause{
		{Kind: AllowedMate}, {Kind: MissedMate}, {Kind: LostToCheck, Theme: Fork}, {Kind: MissedCheck, Theme: Fork}, {Kind: MissedMaterial},
		{Kind: WonLess}, {Kind: RecapturedLess}, {Kind: AllowedPromotion}, {Kind: MissedPromotion}, {Kind: NeededCastling}, {Kind: NeededDevelopment},
		{Kind: LostMaterial, Slip: Exposed}, {Kind: LostMaterial, Slip: Abandoned}, {Kind: LostMaterial, Slip: Opened}, {Kind: LostMaterial, Slip: Overlooked},
		{Kind: AllowedTrade}, {Kind: MissedTrade}, {Kind: AllowedZugzwang, Theme: Zugzwang}, {Kind: LostMaterial, Theme: Opposition}, {Kind: MissedZugzwang, Theme: Opposition}, {Kind: MissedMaterial, Theme: Zugzwang},
		{Kind: LostMaterial, Theme: Hanging}, {Kind: LostMaterial, Theme: Pin}, {Kind: LostMaterial, Theme: Fork, Slip: Overlooked},
	} {
		key, title, _ := c.habit()
		if key == "" || title == "" || seen[key] != "" && seen[key] != title {
			t.Errorf("%+v: %q %q", c, key, title)
		}
		seen[key] = title
	}
	if key, _, _ := (Cause{Kind: LostMaterial, Piece: "knight"}).habit(); key != "" {
		t.Error("a loss without a pattern became a habit:", key)
	}
}
