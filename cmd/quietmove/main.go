package main

import (
	"bytes"
	"chessgif"
	"chessgif/analysis"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/gif"
	"image/png"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

//go:embed ui/index.html
var page []byte

//go:embed ui/quiet-move.svg
var logo []byte

//go:embed ui/replay.js
var replayJS []byte

//go:embed ui/variation.js
var variationJS []byte

//go:embed ui/practice.js
var practiceJS []byte

//go:embed ui/desktop.js
var desktopJS []byte

//go:embed ui/studio.js
var studioJS []byte

//go:embed ui/notes.js
var notesJS []byte

//go:embed ui/library.js
var libraryJS []byte

//go:embed ui/habits.js
var habitsJS []byte

//go:embed ui/queue.js
var queueJS []byte

//go:embed ui/public.js
var publicJS []byte

//go:embed book/openings.json
var openings []byte

//go:generate go run book/bookgen.go
//go:embed book/branches.json
var branches []byte

//go:embed ui/studio.css
var studioCSS []byte

func studioPage() ([]byte, error) {
	styles, err := chessgif.BadgeStyles()
	if err != nil {
		return nil, err
	}
	var css strings.Builder
	shades, pieces := chessgif.ReplayArtwork()
	for i, shade := range shades {
		fmt.Fprintf(&css, "#replay .tile%d{background:#%02x%02x%02x}\n", i, shade.R, shade.G, shade.B)
	}
	for key, piece := range pieces {
		var buf bytes.Buffer
		if err := png.Encode(&buf, piece); err != nil {
			return nil, err
		}
		fmt.Fprintf(&css, ".man[data-piece=%q]{background-image:url(data:image/png;base64,%s)}\n", key, base64.StdEncoding.EncodeToString(buf.Bytes()))
	}
	for _, s := range styles {
		var buf bytes.Buffer
		if err := png.Encode(&buf, s.Icon); err != nil {
			return nil, err
		}
		name := strings.ReplaceAll(s.Label, " ", "")
		fmt.Fprintf(&css, ".grade.%s{background:#%02x%02x%02x;color:#%02x%02x%02x;--icon:url(data:image/png;base64,%s)}\n", name, s.Fill.R, s.Fill.G, s.Fill.B, s.Text.R, s.Text.G, s.Text.B, base64.StdEncoding.EncodeToString(buf.Bytes()))
	}
	stylesCSS := bytes.Replace(studioCSS, []byte("/* grade styles */"), []byte(css.String()), 1)
	js := bytes.Replace(studioJS, []byte("/* desktop */"), desktopJS, 1)
	js = bytes.Replace(js, []byte("/* replay code */"), replayJS, 1)
	js = bytes.Replace(js, []byte("/* study notes */"), notesJS, 1)
	js = bytes.Replace(js, []byte("/* variation code */"), variationJS, 1)
	js = bytes.Replace(js, []byte("/* practice code */"), practiceJS, 1)
	js = bytes.Replace(js, []byte("/* library code */"), libraryJS, 1)
	js = bytes.Replace(js, []byte("/* habits code */"), habitsJS, 1)
	js = bytes.Replace(js, []byte("/* queue code */"), queueJS, 1)
	js = bytes.Replace(js, []byte("/* public games */"), publicJS, 1)

	js = bytes.Replace(js, []byte("[/* opening positions */]"), openings, 1)
	html := bytes.Replace(page, []byte("/* studio style */"), stylesCSS, 1)
	return bytes.Replace(html, []byte("/* studio script */"), js, 1), nil
}

func handler(engine *analysis.Analyzer) http.Handler {
	return (&workspace{engine: engine}).handler()
}

func (s *workspace) handler() http.Handler {
	html, err := studioPage()
	if err != nil {
		panic(err)
	}
	turns := newTurns()

	rendering := make(chan struct{}, 1)
	source := newSource()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.URL.Path == "/status" {
			if r.URL.Query().Get("action") == "clear" {
				if r.Method != "POST" || r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("Content-Type") != "application/json" {
					http.Error(w, "Local requests only", 403)
					return
				}
				_, release, err := turns.borrow(r.Context())
				if err != nil {
					http.Error(w, "Wait for analysis to finish.", 429)
					return
				}
				defer release()
				if _, err := analysis.TrimCache(s.status.Cache, 0); err != nil {
					http.Error(w, "Cache cleanup incomplete.", 500)
					return
				}
				w.WriteHeader(204)
				return
			}
			s.control(w, r)
			return
		}
		s.mu.Lock()
		engine := s.engine
		s.mu.Unlock()
		switch r.URL.Path {
		case "/quiet-move.svg":
			w.Header().Set("Content-Type", "image/svg+xml")
			w.Write(logo)
			return
		case "/branches":
			w.Header().Set("Content-Type", "application/json")
			w.Write(branches)
			return
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(html)
			return
		case "/sample":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			io.WriteString(w, chessgif.SamplePGN)
			return
		case "/validate", "/gif", "/analyze", "/recap", "/variation", "/profile", "/habits":
		default:
			http.NotFound(w, r)
			return
		}
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+r.Host) {
			http.Error(w, "Expected local JSON POST", 403)
			return
		}
		switch r.URL.Path {
		case "/profile":
			source.serve(w, r)
			return
		case "/habits":
			var req struct{ Games []analysis.PlayedGame }
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<20)).Decode(&req) != nil {
				http.Error(w, "Invalid or too many reviews", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(analysis.HabitsOf(req.Games))
			return
		}
		var req struct {
			PGN          string
			Ply          int
			Moves        []string
			LegalOnly    bool
			Deep         bool
			CacheOnly    bool
			Background   bool // Steps aside when the user needs the engine.
			Size, Delay  int
			From, To     int
			Flip, Smooth bool
			Theme        string
			Annotations  chessgif.Annotations
			Timing       chessgif.Timing
			Grading      analysis.Grading
			Recap        chessgif.RecapOptions
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 128<<10))
		if err != nil || json.Unmarshal(data, &req) != nil {
			http.Error(w, "Invalid request or PGN too large", 400)
			return
		}
		if r.URL.Path == "/validate" {
			ps, err := chessgif.Positions(req.PGN)
			if err != nil {
				http.Error(w, "Invalid game in backup", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(ps)
			return
		}
		if r.URL.Path == "/variation" {
			if req.Deep && engine != nil {
				engine = engine.Deeper()
			}
			serveVariation(w, r, engine, turns, req.PGN, req.Ply, req.Moves, req.LegalOnly)
			return
		}
		if r.URL.Path == "/gif" {
			select {
			case rendering <- struct{}{}:
				defer func() { <-rendering }()
			case <-r.Context().Done():
				return
			default:
				http.Error(w, "Another GIF is rendering.", 429)
				return
			}
		}
		turn := r.Context()
		if r.URL.Path != "/gif" || req.Annotations.Enabled() || req.Timing.NeedsAnalysis() {
			var release func()
			var err error
			if req.Background && r.URL.Path == "/analyze" {
				turn, release, err = turns.borrow(turn)
			} else {
				// Allow an in-flight position search to finish before an export.
				release, err = turns.take(turn, 1500*time.Millisecond)
			}
			if err == errBusy {
				http.Error(w, "Another game is running. Try again shortly.", 429)
				return
			}
			if err != nil {
				return
			}
			defer release()
		}
		opts := chessgif.DefaultOptions()
		opts.BoardSize, opts.FrameDuration, opts.Timing = req.Size, req.Delay, req.Timing
		opts.From, opts.To, opts.Flip, opts.Smooth, opts.Theme = req.From, req.To, req.Flip, req.Smooth, req.Theme
		if r.URL.Path == "/gif" {
			if err := chessgif.CheckFrameBudget(req.PGN, opts, req.Annotations); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
		}
		render := func(report analysis.Report) {
			anim, err := chessgif.RenderContext(r.Context(), strings.NewReader(req.PGN), opts, req.Annotations, report)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			total := 0
			for _, delay := range anim.Delay {
				total += delay
			}
			w.Header().Set("X-Duration-Ms", fmt.Sprint(total*10))
			w.Header().Set("Content-Type", "image/gif")
			if err := gif.EncodeAll(w, anim); err != nil {
				panic(http.ErrAbortHandler)
			}
		}
		if r.URL.Path == "/gif" && !req.Annotations.Enabled() && !opts.Timing.NeedsAnalysis() {
			render(analysis.Report{})
			return
		}
		lookup := req.CacheOnly && r.URL.Path == "/analyze"
		if engine == nil && lookup {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if engine == nil {
			http.Error(w, "Engine unavailable. Check engine setup or supply -engine /path/to/stockfish.", 503)
			return
		}
		positions, game, err := chessgif.GamePositions(req.PGN)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		grading, err := req.Grading.Resolve(game.WhiteElo, game.BlackElo)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		ctx, cancel := context.WithTimeout(turn, 3*time.Minute+time.Duration(len(positions))*time.Second)
		defer cancel()
		analyze := engine.Analyze
		// The browser opts into one JSON record per update. Plain /analyze
		// requests keep the existing single-report response and status codes.
		stream := !lookup && r.URL.Path == "/analyze" && r.Header.Get("Accept") == "application/x-ndjson"
		enc := json.NewEncoder(w)
		if lookup {
			analyze = engine.Lookup
		} else if stream {
			w.Header().Set("Content-Type", "application/x-ndjson")
			rc := http.NewResponseController(w)
			analyze = engine.WithProgress(func(p analysis.Progress) {
				if enc.Encode(p) != nil || rc.Flush() != nil {
					cancel()
				}
			}).Analyze
		}
		result, hit, err := analyze(ctx, positions)
		if lookup && err == nil && !hit {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if err != nil {
			if r.Context().Err() != nil {
				return
			}
			if turn.Err() != nil {
				// Finished positions are kept, so the review continues later.
				enc.Encode(map[string]bool{"paused": true})
				return
			}
			log.Println(err)
			if stream {
				enc.Encode(map[string]string{"error": "Analysis failed: " + err.Error()})
				return
			}
			http.Error(w, "Analysis failed: "+err.Error(), 500)
			return
		}
		result = result.WithGrading(grading)
		if !stream {
			w.Header().Set("X-Cache", map[bool]string{true: "hit", false: "miss"}[hit])
		}
		if r.URL.Path == "/gif" {
			render(result)
			return
		}
		if r.URL.Path == "/recap" {
			var buf bytes.Buffer
			if err := chessgif.WriteRecap(&buf, game, result, grading, req.Recap); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Disposition", `attachment; filename="quiet-move-summary.png"`)
			w.Write(buf.Bytes())
			return
		}
		response := struct {
			analysis.Report
			Game    chessgif.GameInfo `json:"game"`
			Summary analysis.Summary  `json:"summary"`
			Grading analysis.Grading  `json:"grading"`
		}{result, game, result.Summary(), grading}
		if stream {
			enc.Encode(map[string]any{"report": response, "hit": hit})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		enc.Encode(response)
	})
}
