package analysis

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// reasonVersion tells which reasons a saved review can contain. Bump it when a
// kind of reason is added or found differently, so that older reviews can be
// updated before they are compared with newer ones.
const reasonVersion = 2

// PlayedGame is what the habits of one player need to know about a saved review.
type PlayedGame struct {
	GradingVersion int          `json:"gradingVersion"`
	ReasonVersion  int          `json:"reasonVersion"`
	Moves          []PlayedMove `json:"moves"`
}

// PlayedMove is a move of either player that may have been costly.
type PlayedMove struct {
	Ply      int     `json:"ply"`
	Opponent bool    `json:"opponent"`
	Loss     float64 `json:"loss"`
	Cause    *Cause  `json:"cause"`
}

// Habits tells which mistakes a player repeats. Opponents of the same games
// serve as the comparison, since they are usually about as strong.
type Habits struct {
	Games     int     `json:"games"`     // Games that were counted.
	Outdated  []int   `json:"outdated"`  // Games with an older review than this version makes.
	Costly    int     `json:"costly"`    // Costly moves of the player.
	Explained int     `json:"explained"` // Those with a proven reason.
	Unclear   int     `json:"unclear"`   // Those with a reason that shows no habit.
	Habits    []Habit `json:"habits"`
}

type Habit struct {
	Key      string  `json:"key"`
	Title    string  `json:"title"`
	Detail   string  `json:"detail,omitempty"` // Such as "3 forks, 1 skewer".
	Count    int     `json:"count"`
	Games    int     `json:"games"`
	Opponent int     `json:"opponent"` // How often the opponents did the same.
	Cost     float64 `json:"cost"`     // Expected points lost. A win is worth one.
	Repeated bool    `json:"repeated"`
	Moves    []Place `json:"moves"` // Most expensive first.

	parts map[string]int
	last  int
}

// Place finds a move again. Game is the index in the list that was counted.
type Place struct {
	Game int `json:"game"`
	Ply  int `json:"ply"`

	loss float64
}

// HabitsOf counts every costly move once, under what the player did.
func HabitsOf(games []PlayedGame) Habits {
	h := Habits{Outdated: []int{}, Habits: []Habit{}}
	found := map[string]*Habit{}
	for i, g := range games {
		if g.ReasonVersion < reasonVersion || g.GradingVersion < gradingVersion {
			h.Outdated = append(h.Outdated, i)
		}
		if g.ReasonVersion < reasonVersion {
			continue // Older badges do not matter here, older reasons do.
		}
		h.Games++
		for _, m := range g.Moves {
			if m.Loss < costly {
				continue
			}
			if !m.Opponent {
				h.Costly++
			}
			if m.Cause == nil {
				continue
			}
			key, title, part := m.Cause.habit()
			if !m.Opponent {
				h.Explained++
				if key == "" {
					h.Unclear++
				}
			}
			if key == "" {
				continue
			}
			f := found[key]
			if f == nil {
				f = &Habit{Key: key, Title: title, parts: map[string]int{}, last: -1}
				found[key] = f
			}
			if m.Opponent {
				f.Opponent++
				continue
			}
			f.Count++
			f.Cost += m.Loss
			if f.last != i {
				f.Games, f.last = f.Games+1, i
			}
			if part != "" {
				f.parts[part]++
			}
			f.Moves = append(f.Moves, Place{i, m.Ply, m.Loss})
		}
	}
	for _, f := range found {
		if f.Count == 0 {
			continue // Only opponents did this.
		}
		// Once is an accident. Twice in a hundred games is one too.
		f.Repeated = f.Games > 1 && 10*f.Games >= h.Games
		f.Detail = breakdown(f.parts)
		slices.SortStableFunc(f.Moves, func(a, b Place) int { return cmp.Compare(b.loss, a.loss) })
		h.Habits = append(h.Habits, *f)
	}
	slices.SortFunc(h.Habits, func(a, b Habit) int {
		if a.Repeated != b.Repeated {
			return map[bool]int{true: -1, false: 1}[a.Repeated]
		}
		return cmp.Or(cmp.Compare(b.Cost, a.Cost), cmp.Compare(a.Key, b.Key))
	})
	return h
}

// habit groups reasons by what the player did rather than by what it lost. It
// follows the wording of Cause.text, so that a move and its habit agree. The
// part tells moves of the same habit apart. Without a key there is no pattern
// that could be practiced.
func (c Cause) habit() (key, title, part string) {
	tactic := strings.ToLower(c.Theme)
	if c.squeezes() {
		if c.Kind == AllowedZugzwang || c.lost() {
			key, title, part = "runs-out-of-moves", "Runs out of good moves", "lost "
		} else {
			key, title, part = "misses-zugzwang", "Misses moves that leave no good reply", "missed "
		}
		if c.Theme != Opposition {
			return key, title, ""
		}
		return key, title, part + tactic
	}
	switch c.Kind {
	case AllowedTrade:
		return "trades-wrongly", "Trades into a worse pawn ending", ""
	case MissedTrade:
		return "misses-trades", "Misses a trade into a better pawn ending", ""
	case AllowedMate:
		return "allows-mate", "Allows checkmate", ""
	case MissedMate:
		return "misses-mate", "Misses checkmate", ""
	case AllowedPromotion:
		return "allows-promotion", "Lets a pawn promote", ""
	case MissedPromotion:
		return "misses-promotion", "Misses a promotion", ""
	case NeededCastling:
		return "castles-late", "Castles too late", ""
	case NeededDevelopment:
		return "develops-late", "Develops too late", ""
	case MissedMaterial, MissedCheck, WonLess, RecapturedLess:
		return "misses-material", "Misses chances to win material", tactic
	case LostMaterial, LostToCheck:
		switch {
		case c.Slip == Overlooked:
			return "overlooks-threats", "Overlooks threats", tactic
		case c.Theme != "" && c.Theme != Hanging:
			return "allows-tactics", "Allows tactics", tactic
		case c.Slip == Abandoned || c.Slip == Opened:
			return "unguards", "Leaves a piece without protection", c.Piece
		case c.Slip == Exposed || c.Theme == Hanging:
			return "exposes", "Leaves pieces where they can be taken", c.Piece
		}
	}
	return "", "", ""
}

// breakdown lists the parts, most common first.
func breakdown(parts map[string]int) string {
	names := make([]string, 0, len(parts))
	for name := range parts {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int { return cmp.Or(parts[b]-parts[a], cmp.Compare(a, b)) })
	for i, name := range names {
		plural := ""
		if parts[name] > 1 {
			plural = "s"
		}
		names[i] = fmt.Sprintf("%d %s%s", parts[name], name, plural)
	}
	return strings.Join(names, ", ")
}
