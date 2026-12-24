package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStreamHeartbeat(t *testing.T) {
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	s := watchedStream{strings.NewReader("\n"), timer}
	timer.Stop()
	if n, err := s.Read(make([]byte, 1)); n != 1 || err != nil || !timer.Stop() {
		t.Fatal("heartbeat did not restart timeout")
	}
}

func TestClassicalFilter(t *testing.T) {
	for _, c := range []struct {
		name, tc string
		tier     int
		want     bool
	}{
		{"Masters", "90 min / 40 moves + 30 min + 30 sec", 4, true},
		{"Open", "G/90;30", 3, true},
		{"Open", "60+30", 3, true},
		{"Open", "2 hours", 3, true},
		{"Regional", "90 min", 2, false},
		{"Rapid championship", "90 min", 4, false},
		{"Classical", "15 min + 10 sec", 4, false},
		{"Mixed", "45 min + 30 sec", 4, false},
		{"Unclear", "", 4, false},
		{"TCEC", "120 min", 4, false},
		{"Open", "90 seconds", 3, false},
	} {
		var p preview
		p.Tour.Name = c.name
		p.Tour.Info.TC = c.tc
		p.Tour.Info.FideTC = "standard"
		p.Tour.Tier = c.tier
		if classical(p) != c.want {
			t.Errorf("incorrect classification for %+v", c)
		}
	}
}

func TestScheduleGroups(t *testing.T) {
	const tour = `"tour":{"name":"Masters","tier":4,"info":{"tc":"90 min"}}`
	rows, err := tournaments([]byte(`{"active":[{` + tour + `,"round":{"id":"abcd1234","ongoing":true}},{` + tour + `,"round":{"id":"abcd1235"}}],"upcoming":[{` + tour + `,"round":{"id":"abcd1235"}}],"past":{"currentPageResults":[{` + tour + `,"round":{"id":"abcd1236","finished":true}}]}}`))
	if err != nil || len(rows) != 3 || rows[0].Status != "live" || rows[1].Status != "upcoming" || rows[2].Status != "finished" {
		t.Fatal(rows, err)
	}
}

func TestRoundStreamAndFallback(t *testing.T) {
	const first = "[Event \"Test\"]\r\n[White \"A\"]\r\n[Black \"B\"]\r\n[Result \"*\"]\r\n\r\n1. e4 *\r\n\r\n\r\n"
	const last = "[Event \"Test\"]\n[White \"A\"]\n[Black \"B\"]\n[Result \"1-0\"]\n\n1. e4 e5 1-0"
	s := newSource()
	s.client.Transport = mockProvider(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "lichess.org" {
			t.Fatal(r.URL)
		}
		switch r.URL.Path {
		case "/api/stream/broadcast/round/abcd1234.pgn":
			return response(200, first), nil
		case "/api/broadcast/round/abcd1234.pgn":
			return response(200, first+last), nil
		}
		t.Fatal(r.URL)
		return nil, nil
	})
	for _, stream := range []bool{true, false} {
		w := httptest.NewRecorder()
		s.round(w, httptest.NewRequest("POST", "/round", nil), "abcd1234", stream)
		lines := strings.Split(strings.TrimSpace(w.Body.String()), "\n")
		if w.Code != 200 || stream && (!w.Flushed || len(lines) != 1) || !stream && len(lines) != 2 {
			t.Fatal(w.Body.String())
		}
		var msg struct{ PGN string }
		if err := json.Unmarshal([]byte(lines[len(lines)-1]), &msg); err != nil {
			t.Fatal(err)
		}
		game, err := liveGame(msg.PGN)
		if err != nil || (game.PGN == "") != stream {
			t.Fatal(err, game.Game)
		}
	}
}
