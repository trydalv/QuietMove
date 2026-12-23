package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type preview struct {
	Tour struct {
		Name string
		Tier int
		Info struct{ TC, FideTC string }
	}
	Round struct {
		ID, Name             string
		StartsAt, FinishedAt int64
		Ongoing, Finished    bool
	}
}
type tournament struct {
	ID, Name, Round, TimeControl, Status string
	StartsAt, FinishedAt                 int64
	Tier                                 int
}

var excludedFormat = regexp.MustCompile(`(?i)\b(rapid\w*|blitz|bullet|armageddon|play[ -]?offs?|tie[ -]?breaks?|tcec|computers?|engines?|bots?|chess960|freestyle|bughouse)\b`)
var startMinutes = regexp.MustCompile(`(?i)^\s*(?:g\s*/\s*|40\s*/\s*)?(\d{1,3})\s*(min(?:ute)?s?\b|m\b|hours?\b|h\b|[+;/']|$)`)

func classical(p preview) bool {
	tc := p.Tour.Info.TC
	if p.Tour.Tier < 3 || excludedFormat.MatchString(strings.Join([]string{p.Tour.Name, p.Round.Name, p.Tour.Info.FideTC, tc}, " ")) {
		return false
	}
	m := startMinutes.FindStringSubmatch(tc)
	if m == nil {
		return false
	}
	n, _ := strconv.Atoi(m[1])
	if strings.HasPrefix(strings.ToLower(m[2]), "h") {
		n *= 60
	}
	return n >= 60 && n <= 360
}
func tournaments(raw []byte) ([]tournament, error) {
	var feed struct {
		Active, Upcoming []preview
		Past             struct{ CurrentPageResults []preview }
	}
	if err := json.Unmarshal(raw, &feed); err != nil {
		return nil, errors.New("Could not read the broadcast schedule.")
	}
	result := []tournament{}
	seen := map[string]bool{}
	for _, group := range [][]preview{feed.Active, feed.Upcoming, feed.Past.CurrentPageResults} {
		for _, p := range group {
			r := p.Round
			if !gameID.MatchString(r.ID) || seen[r.ID] || !classical(p) {
				continue
			}
			status := "upcoming"
			if r.Finished || r.FinishedAt > 0 {
				status = "finished"
			} else if r.Ongoing {
				status = "live"
			}
			seen[r.ID] = true
			result = append(result, tournament{r.ID, p.Tour.Name, r.Name, p.Tour.Info.TC, status, r.StartsAt, r.FinishedAt, p.Tour.Tier})
		}
	}
	return result, nil
}

// Round feeds use a blank line between headers and moves, then blank
// lines between games. Heartbeats and arbitrary network chunks are harmless.
func readGames(reader io.Reader, emit func(string) error) error {
	scan := bufio.NewScanner(reader)
	scan.Buffer(make([]byte, 4096), 128<<10)
	var game strings.Builder
	moves := false
	flush := func() error {
		if !moves {
			return nil
		}
		raw := strings.TrimSpace(game.String())
		game.Reset()
		moves = false
		return emit(raw)
	}
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if line == "" {
			if err := flush(); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(line, "[Event ") {
			if err := flush(); err != nil {
				return err
			}
			game.Reset()
		}
		if line[0] != '[' && !moves {
			moves = true
			game.WriteByte('\n')
		}
		if game.Len()+len(line) > 120<<10 {
			return errors.New("Broadcast game too large.")
		}
		game.WriteString(line)
		game.WriteByte('\n')
	}
	if err := scan.Err(); err != nil {
		return err
	}
	return flush()
}

// Any transport bytes, including heartbeats between moves, count as activity.
type watchedStream struct {
	io.Reader
	timer *time.Timer
}

func (s watchedStream) Read(p []byte) (int, error) {
	n, err := s.Reader.Read(p)
	if n > 0 {
		s.timer.Reset(90 * time.Second)
	}
	return n, err
}

func (s *publicSource) round(w http.ResponseWriter, r *http.Request, id string, stream bool) {
	if !gameID.MatchString(id) {
		http.Error(w, "Invalid broadcast round.", 400)
		return
	}
	path := "broadcast/round/" + id + ".pgn?clocks=true&comments=true"
	var reader io.Reader
	if stream {
		// The standard client has an 18 s timeout. A subscription lives until
		// the browser switches rounds or closes the spectator dialog.
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		client := *s.client
		client.Timeout = 0
		req, _ := http.NewRequestWithContext(ctx, "GET", "https://lichess.org/api/stream/"+path, nil)
		req.Header.Set("Accept", "application/x-chess-pgn")
		req.Header.Set("User-Agent", "QuietMove/1.0 (local chess viewer)")
		timer := time.AfterFunc(20*time.Second, cancel)
		res, err := client.Do(req)
		timer.Stop()
		if err != nil {
			http.Error(w, "Stream unavailable.", 502)
			return
		}
		defer res.Body.Close()
		if res.StatusCode == 429 {
			http.Error(w, "Provider rate limit.", 429)
			return
		}
		if res.StatusCode != 200 {
			http.Error(w, "Broadcast stream unavailable.", 502)
			return
		}
		idle := time.AfterFunc(90*time.Second, cancel)
		defer idle.Stop()
		reader = watchedStream{res.Body, idle}
	} else {
		raw, err := s.get(r.Context(), "https://lichess.org/api/"+path, "application/x-chess-pgn")
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		reader = bytes.NewReader(raw)
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	enc := json.NewEncoder(w)
	flusher, _ := w.(http.Flusher)
	err := readGames(reader, func(pgn string) error {
		if !standard(pgn) {
			return nil
		}
		if err := enc.Encode(map[string]string{"pgn": pgn, "analysisID": s.games.add(pgn)}); err != nil {
			return err
		}
		if stream && flusher != nil {
			flusher.Flush()
		}
		return nil
	})
	if err != nil && r.Context().Err() == nil {
		enc.Encode(map[string]string{"error": "Broadcast interrupted."})
	}
}
