package main

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

type publicProfile struct {
	Username   string
	Title      string
	Followers  int
	Count      struct{ All int }
	Months     []string
	Games      []string
	NextBefore int64
}

var username = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,40}$`)
var archiveMonth = regexp.MustCompile(`^[0-9]{4}/(0[1-9]|1[012])$`)
var resultTag = regexp.MustCompile(`(?m)^\[Result "(1-0|0-1|1/2-1/2)"\]`)

func (s *publicSource) profile(ctx context.Context, provider, name, month string, until int64) (publicProfile, error) {
	var p publicProfile
	if until < 0 || until != 0 && provider != "lichess" {
		return p, errors.New("Invalid game history cursor.")
	}
	if !username.MatchString(name) || (provider != "lichess" && provider != "chess") || month != "" && !archiveMonth.MatchString(month) {
		return p, errors.New("Check the provider, username and archive month.")
	}
	name = strings.ToLower(name)
	lichess := provider == "lichess"
	base := "https://api.chess.com/pub/player/" + name
	if lichess {
		base = "https://lichess.org/api/user/" + name
	}
	request := func(url string, out any) error {
		raw, err := s.get(ctx, url, "application/json")
		if err != nil {
			return err
		}
		if json.Unmarshal(raw, out) != nil {
			return errors.New("Unexpected response from the public profile service.")
		}
		return nil
	}
	if err := request(base, &p); err != nil {
		return p, err
	}
	if p.Username == "" {
		return p, errors.New("No public profile found.")
	}
	type record struct {
		PGN, Rules string
		CreatedAt  int64
	}
	var archive struct{ Games []record }
	if lichess {
		url := "https://lichess.org/api/games/user/" + name + "?max=20&finished=true&ongoing=false&pgnInJson=true&evals=false&clocks=true"
		if until != 0 {
			url += "&until=" + strconv.FormatInt(until, 10)
		}
		raw, err := s.get(ctx, url, "application/x-ndjson")
		if err != nil {
			return p, err
		}
		decoder := json.NewDecoder(strings.NewReader(string(raw)))
		for decoder.More() {
			var game record
			if decoder.Decode(&game) != nil {
				return p, errors.New("Could not read the Lichess game list.")
			}
			archive.Games = append(archive.Games, game)
		}
		if len(archive.Games) == 20 {
			oldest := archive.Games[19].CreatedAt
			if oldest > 1 && (until == 0 || oldest <= until) {
				p.NextBefore = oldest - 1
			}
		}
	} else {
		var list struct{ Archives []string }
		if err := request(base+"/games/archives", &list); err != nil {
			return p, err
		}
		for i := len(list.Archives) - 1; i >= 0; i-- {
			path := list.Archives[i]
			if len(path) < 7 {
				continue
			}
			part := path[len(path)-7:]
			if archiveMonth.MatchString(part) {
				p.Months = append(p.Months, part)
			}
		}
		if len(p.Months) == 0 {
			return p, nil
		}
		if month == "" {
			month = p.Months[0]
		}
		if err := request(base+"/games/"+month, &archive); err != nil {
			return p, err
		}
		for i, j := 0, len(archive.Games)-1; i < j; i, j = i+1, j-1 {
			archive.Games[i], archive.Games[j] = archive.Games[j], archive.Games[i]
		}
	}
	for _, game := range archive.Games {
		if game.Rules != "" && game.Rules != "chess" {
			continue
		}
		if len(game.PGN) <= 100<<10 && standard(game.PGN) && resultTag.MatchString(game.PGN) {
			p.Games = append(p.Games, game.PGN)
		}
	}
	return p, nil
}
