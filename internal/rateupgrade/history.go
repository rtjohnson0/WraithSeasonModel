package rateupgrade

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/picklog"
	"propsmodel/internal/rotation"
	"strings"
	"time"
)

type Box struct {
	Minutes       float64
	Fetched, Date string
	Game, Player  int
	Stats         map[string]float64
}

// LoadHistory requires the exact identity-checked final source, not revised
// minutes silently substituted into an earlier settlement.
func LoadHistory(dir string) ([]Datum, map[[2]int]string, error) {
	boxes := map[string]Box{}
	fetches := map[[2]int]string{}
	files, e := filepath.Glob(filepath.Join(dir, "stats_*.jsonl"))
	if e != nil {
		return nil, nil, e
	}
	for _, path := range files {
		f, e := os.Open(path)
		if e != nil {
			return nil, nil, e
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 65536), 1<<24)
		for sc.Scan() {
			raw := []byte(strings.TrimPrefix(sc.Text(), "\ufeff"))
			var r struct {
				Fetched             string          `json:"_stats_fetched_at"`
				Min                 json.RawMessage `json:"min"`
				Pts, Reb, Ast, Fg3m *float64
				Game                struct {
					ID           int
					Date, Status string
				}
				Player struct{ ID int }
			}
			if json.Unmarshal(raw, &r) != nil || r.Game.Status != "Final" || r.Pts == nil || r.Reb == nil || r.Ast == nil || r.Fg3m == nil || r.Game.ID <= 0 || r.Player.ID <= 0 {
				continue
			}
			var str string
			json.Unmarshal(r.Min, &str)
			if str == "" {
				str = string(r.Min)
			}
			mins := data.ParseMinutes(json.RawMessage(`"` + str + `"`))
			h := sha256.Sum256(raw)
			date := data.NormalizeDate(r.Game.Date)
			boxes[hex.EncodeToString(h[:])] = Box{mins, r.Fetched, date, r.Game.ID, r.Player.ID, map[string]float64{"points": *r.Pts, "rebounds": *r.Reb, "assists": *r.Ast, "threes": *r.Fg3m}}
			if old := fetches[[2]int{r.Game.ID, r.Player.ID}]; r.Fetched > old {
				fetches[[2]int{r.Game.ID, r.Player.ID}] = r.Fetched
			}
		}
		err := sc.Err()
		f.Close()
		if err != nil {
			return nil, nil, err
		}
	}
	settled, e := picklog.LoadSettled(filepath.Join(dir, "v2_guardedsettled.jsonl"))
	if e != nil {
		return nil, nil, e
	}
	var out []Datum
	for _, s := range settled {
		if !s.Verified() || s.Rotation == nil || s.Rotation.Policy != rotation.GuardedPolicy || (s.Result != "WIN" && s.Result != "LOSS") {
			continue
		}
		b, ok := boxes[s.SourceHash]
		if !ok || b.Game != s.GameID || b.Player != s.PlayerID || b.Date != s.Date || b.Fetched != s.SourceFetchedAt {
			continue
		}
		actual, known := b.Stats[s.Stat]
		if !known || actual != s.Actual || actual == s.Line {
			continue
		}
		win := actual > s.Line
		if s.Side == "UNDER" {
			win = actual < s.Line
		}
		if win != (s.Result == "WIN") {
			continue
		}
		at, ea := time.Parse(time.RFC3339Nano, s.LoggedAt)
		q, eq := time.Parse(time.RFC3339Nano, s.QuoteAt)
		u, eu := time.Parse(time.RFC3339Nano, s.SourceUpdatedAt)
		if ea != nil || eq != nil || eu != nil || q.After(at) || u.After(at) || at.Sub(q) > 30*time.Minute || at.Sub(u) > 6*time.Hour {
			continue
		}
		p := s.Prob
		y := 0.
		if s.Result == "WIN" {
			y = 1
		}
		if s.Side == "UNDER" {
			p = 1 - p
			y = 1 - y
		} else if s.Side != "OVER" {
			continue
		}
		out = append(out, Datum{Key: fmt.Sprintf("%s/%d/%d", s.Date, s.GameID, s.PlayerID), Date: s.Date, LoggedAt: s.LoggedAt, FinalAt: s.SourceFetchedAt, Stat: s.Stat, Player: s.PlayerID, Minutes: s.ProjMin, ActualMinutes: b.Minutes, POver: p, Y: y})
	}
	return out, fetches, nil
}
