package analysis

import "math"

type PlayerStats struct {
	Moves     int            `json:"moves"`
	Decisions int            `json:"decisions"`
	Accuracy  *float64       `json:"accuracy"`
	Counts    map[string]int `json:"counts"`
}

type Summary struct {
	White     PlayerStats `json:"white"`
	Black     PlayerStats `json:"black"`
	Advantage []float64   `json:"advantage"`
}

// Advantage is a display scale from -1 (Black) to +1 (White), not a probability.
func (e Evaluation) Advantage() float64 {
	if e.Unit == "mate" {
		return float64(e.WDL[0]-e.WDL[2]) / 1000
	}
	return math.Tanh(float64(e.Value) / 400)
}

// Summary estimates accuracy by averaging 100*exp(-5*loss) over the
// player's decisions. Forced replies count as moves but carry no weight.
func (r Report) Summary() Summary {
	var s Summary
	s.White.Counts = make(map[string]int)
	s.Black.Counts = make(map[string]int)
	for _, e := range r.Positions {
		s.Advantage = append(s.Advantage, e.Advantage())
		v := e.Review
		if v == nil {
			continue
		}
		p := &s.White
		if v.Side == "Black" {
			p = &s.Black
		}
		p.Moves++
		p.Counts[v.Label]++
		if v.Label == "Forced" {
			continue
		}
		if p.Accuracy == nil {
			p.Accuracy = new(float64)
		}
		*p.Accuracy += 100 * math.Exp(-5*v.Loss)
		p.Decisions++
	}
	for _, p := range []*PlayerStats{&s.White, &s.Black} {
		if p.Decisions > 0 {
			*p.Accuracy = math.Round(*p.Accuracy*10/float64(p.Decisions)) / 10
		}
	}
	return s
}
