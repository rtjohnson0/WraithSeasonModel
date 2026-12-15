package v3

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/picklog"
	"propsmodel/internal/predictor"
	"propsmodel/internal/settlement"
	"sort"
	"time"
)

const LogFile = "v3_forecasts.jsonl"
const SettledFile = "v3_settled.jsonl"
const JointLogFile = "v3_joint_forecasts.jsonl"
const JointSettledFile = "v3_joint_settled.jsonl"
const ProductionLogFile = "v3_production_forecasts.jsonl"
const ProductionSettledFile = "v3_production_settled.jsonl"

type Forecast struct {
	ShortlistRank int `json:"shortlistRank,omitempty"`
	ShortlistPolicy string `json:"shortlistPolicy,omitempty"`
	Next      *NextEvidence  `json:"next,omitempty"`
	Selection string         `json:"selectionPolicy,omitempty"`
	Upgrade   *Upgrade       `json:"upgrade,omitempty"`
	Source    *SourceDetails `json:"sourceDetails,omitempty"`
	picklog.Entry
	Policy          string                    `json:"policy"`
	SourceID        string                    `json:"sourceID"`
	ModelID         string                    `json:"modelID"`
	FitBefore       string                    `json:"fitBefore"`
	BaselineOver    float64                   `json:"baselineOver"`
	MarketOver      float64                   `json:"marketOver"`
	Blend           float64                   `json:"blend"`
	LiveRate        [data.NStats]float64      `json:"liveRate"`
	LocationMinutes float64                   `json:"locationMinutes"`
	Context         Context                   `json:"context"`
	Variants        map[string]float64        `json:"variants"`
	Distributions   map[string]predictor.Pred `json:"distributions"`
	TrainingN       int                       `json:"trainingN"`
}
type Result struct {
	Forecast
	Grade         picklog.Settled `json:"grade"`
	ActualMinutes *float64        `json:"actualMinutes,omitempty"`
}

func key(f Forecast) string {
	k := fmt.Sprintf("%s/%d/%d/%s", f.Date, f.GameID, f.PlayerID, f.Stat)
	if f.Next != nil {
		if f.Next.Production != nil {
			return f.Next.Production.Revision + "/" + k
		}
		return f.Next.Policy + "/" + k
	}
	return k
}
func Read[T any](path string) ([]T, error) {
	f, e := os.Open(path)
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	var rows []T
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 65536), 1<<24)
	for s.Scan() {
		var r T
		if e = json.Unmarshal(s.Bytes(), &r); e != nil {
			return nil, e
		}
		rows = append(rows, r)
	}
	return rows, s.Err()
}
func Valid(f Forecast) bool {
	if !validNext(f) {
		return false
	}

	if f.ShortlistPolicy != "" && f.ShortlistPolicy != FirstShortlistPolicy {
		return false
	}
	if f.ShortlistRank < 0 || f.ShortlistRank > 15 || (f.ShortlistRank > 0 &&
		(f.ShortlistPolicy != FirstShortlistPolicy || f.Selection != SelectionPolicy || f.Tier != "PAPER")) {
		return false
	}
	if f.Selection != "" && f.Selection != SelectionPolicy {
		return false
	}
	if f.Selection == SelectionPolicy && f.Tier == "PAPER" {
		score := ModelScore(f)
		if !finite(score) || score+1e-9 < MainScoreFloor || (f.Variants["minutes"]-.5)*(f.Variants["full"]-.5) < 0 {
			return false
		}
	}

	for _, id := range []string{f.SourceID, f.ModelID} {
		b, e := hex.DecodeString(id)
		if e != nil || len(b) != 32 {
			return false
		}
	}
	if u := f.Upgrade; u != nil {
		if !validUpgrade(u) {
			return false
		}
		for _, x := range u.LineupFeatures {
			if !finite(x) {
				return false
			}
		}
		q, e := price(u.LegacyDistribution, data.Stat(f.Stat), f.Line, f.MarketOver, f.Blend, f.GameID, f.PlayerID)
		if e != nil || !finite(u.LegacyOver) || math.Abs(q-u.LegacyOver) > 1e-8 {
			return false
		}
	}
	at, a := time.Parse(time.RFC3339Nano, f.LoggedAt)
	tip, b := time.Parse(time.RFC3339Nano, f.Tip)
	q, c := time.Parse(time.RFC3339Nano, f.QuoteAt)
	u, d := time.Parse(time.RFC3339Nano, f.SourceUpdatedAt)
	if f.Policy != Policy || f.SourceID == "" || f.ModelID == "" || f.FitBefore != f.Date || a != nil || b != nil || c != nil || d != nil || !at.Before(tip) || q.After(at) || u.After(at) || at.Sub(q) > 30*time.Minute || at.Sub(u) > 6*time.Hour || f.BookCount < 3 || !f.FullGame() || !f.Verified() || f.GameID <= 0 || f.PlayerID <= 0 || f.Player == "" || f.Team == "" || f.Book == "" || f.Line < 0 || !finite(f.Line) || f.Blend < 0 || f.Blend > 1 || !finite(f.Blend) || f.MarketOver <= 0 || f.MarketOver >= 1 || !finite(f.MarketOver) || f.BaselineOver <= 0 || f.BaselineOver >= 1 || !finite(f.BaselineOver) || len(f.Context.Features) != len(FeatureNames) {
		return false
	}
	for _, x := range f.Context.Features {
		if !finite(x) {
			return false
		}
	}
	for _, name := range []string{"minutes", "context", "opportunity", "full"} {
		if _, ok := f.Distributions[name]; !ok {
			return false
		}
		if _, ok := f.Variants[name]; !ok {
			return false
		}
	}
	for name, p := range f.Distributions {
		v, exists := f.Variants[name]
		calc, e := forecastPrice(f, p)
		if !exists || e != nil || !finite(v) || !finite(calc) || math.Abs(v-calc) > 1e-8 {
			return false
		}
	}
	full, exists := f.Distributions["full"]
	if !exists || !finite(full.Minutes) || full.Minutes <= 0 || full.Minutes > 48 || math.Abs(full.Minutes-f.ProjMin) > 1e-8 || f.LocationMinutes != f.Distributions["minutes"].Minutes {
		return false
	}
	for _, p := range f.Distributions {
		avg, weight := 0., 0.
		for i, n := range p.MinNodes {
			w := p.NodeWeight(i)
			if !finite(w) || w < 0 {
				return false
			}
			avg += w * n
			weight += w
		}
		if !finite(p.Minutes) || math.Abs(avg-p.Minutes) > 1e-7 || math.Abs(weight-1) > 1e-7 {
			return false
		}
		for _, n := range p.MinNodes {
			if !finite(n) || n < 0 || n > 48 {
				return false
			}
		}
		for k, rate := range p.Rate {
			if !finite(rate) || rate < 0 || !finite(p.Alpha[k]) || p.Alpha[k] < 0 {
				return false
			}
		}
	}
	mean := full.Mean(data.Stat(f.Stat))
	if data.Stat(f.Stat).IsCombo() {
		mean = 0
		for _, s := range data.Stat(f.Stat).Parts() {
			mean += full.Mean(s)
		}
	}
	if !finite(f.ProjMean) || math.Abs(mean-f.ProjMean) > 1e-8 {
		return false
	}
	p, ok := f.Variants["full"]
	if !ok || len(f.Distributions) != 4 || len(f.Variants) != 4 {
		return false
	}
	prob := p
	if f.Side == "UNDER" {
		prob = 1 - p
	} else if f.Side != "OVER" {
		return false
	}
	return math.Abs(f.Prob-prob) < 1e-8 && ((f.Odds <= -100) || (f.Odds >= 100)) && (f.Tier == "PAPER" || f.Tier == "LEAN" || f.Tier == "CHECK")
}

// Append freezes one earliest displayed question per player/stat/game/day.
// Subsequent runs cannot replace a losing line, direction, rank or probability.
func Append(dir string, rows []Forecast) (int, error) {
	name := LogFile
	cohort := func(f Forecast) string {
		if f.Next != nil {
			if f.Next.Production != nil {
				return ProductionLogFile
			}
			return JointLogFile
		}
		return LogFile
	}
	if len(rows) > 0 {
		name = cohort(rows[0])
	}
	for _, r := range rows {
		if cohort(r) != name {
			return 0, fmt.Errorf("mixed revision append rejected")
		}
	}

	path := filepath.Join(dir, name)
	old, e := Read[Forecast](path)
	if e != nil {
		return 0, e
	}
	seen := map[string]bool{}
	for _, f := range old {
		seen[key(f)] = true
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].LoggedAt != rows[j].LoggedAt {
			a, _ := time.Parse(time.RFC3339Nano, rows[i].LoggedAt)
			b, _ := time.Parse(time.RFC3339Nano, rows[j].LoggedAt)
			return a.Before(b)
		}
		return key(rows[i]) < key(rows[j])
	})
	f, e := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if e != nil {
		return 0, e
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	n := 0
	for _, r := range rows {
		if !Valid(r) {
			return n, fmt.Errorf("invalid V3 forecast %s", key(r))
		}
		if seen[key(r)] {
			continue
		}
		if e = enc.Encode(r); e != nil {
			return n, e
		}
		seen[key(r)] = true
		n++
	}
	return n, nil
}
func Grade(dir string) error {
	var ix *settlement.Index
	for _, p := range [][2]string{{LogFile, SettledFile}, {JointLogFile, JointSettledFile}, {ProductionLogFile, ProductionSettledFile}} {
		if e := gradeRevisionWithIndex(dir, p[0], p[1], &ix); e != nil {
			return e
		}
	}
	return nil
}
func gradeRevision(dir, logName, settledName string) error {
 var ix *settlement.Index
 return gradeRevisionWithIndex(dir, logName, settledName, &ix)
}
func gradeRevisionWithIndex(dir, logName, settledName string, shared **settlement.Index) error {
	rows, e := Read[Forecast](filepath.Join(dir, logName))
	if e != nil {
		return e
	}
	if len(rows) == 0 {
		return nil
	}
	if *shared==nil {
  ix,err:=settlement.Load(dir);if err!=nil{return err};*shared=ix
 }
 ix:=*shared
	out := []Result{}
	seen := map[string]bool{}
	for _, f := range rows {
		if seen[key(f)] {
			continue
		}
		seen[key(f)] = true
		g := picklog.Settled{Entry: f.Entry, Result: "REVIEW", SettlementReason: "Invalid V3 forecast integrity"}
		valid:=Valid(f)
		if valid {
			g = ix.Grade(f.Entry, 0)
		}
		r := Result{Forecast: f, Grade: g}
		if valid && g.Verified() {
			if minutes, ok := ix.VerifiedMinutes(f.Entry); ok {
				r.ActualMinutes = &minutes
			}
		}
		out = append(out, r)
	}
	path := filepath.Join(dir, settledName)
	file, e := os.Create(path + ".tmp")
	if e != nil {
		return e
	}
	enc := json.NewEncoder(file)
	for _, r := range out {
		if e = enc.Encode(r); e != nil {
			file.Close()
			return e
		}
	}
	if e = file.Close(); e != nil {
		return e
	}
	return os.Rename(path+".tmp", path)
}
