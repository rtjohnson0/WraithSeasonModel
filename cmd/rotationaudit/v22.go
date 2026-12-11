package main

import (
	"math"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/v22shadow"
)

// V22Question is private replay evidence; never serialize it in public reports.
type V22Question struct {
	LoggedAt         string   `json:"loggedAt"`
	Tip              string   `json:"tip"`
	Date             string   `json:"date"`
	SourceID         string   `json:"sourceID"`
	PlayerGame       string   `json:"playerGame"`
	Stat             string   `json:"stat"`
	Side             string   `json:"side"`
	Status           string   `json:"status"`
	LiveOver         float64  `json:"liveOver"`
	CandidateOver    float64  `json:"candidateOver"`
	Line             float64  `json:"line"`
	Actual           float64  `json:"actual"`
	ActualMinutes    float64  `json:"actualMinutes"`
	BaseMinutes      float64  `json:"baseMinutes"`
	LiveMinutes      float64  `json:"liveMinutes"`
	CandidateMinutes float64  `json:"candidateMinutes"`
	Projection       float64  `json:"projection"`
	Spread           *float64 `json:"spread"`
	RelevantOut      int      `json:"relevantOut"`
	Supported        bool     `json:"supported"`
}

func v22Question(r replay.Record, base, live predictor.Pred, actual, minutes float64) (V22Question, error) {
	candidate := v22shadow.HalfMinutes(base, live)
	cp, err := v22shadow.Probability(r, candidate)
	q := V22Question{Date: r.Date, LoggedAt: r.At, Tip: r.Tip, SourceID: v22shadow.SourceID(r), Stat: string(r.Stat), Side: "OVER", Status: "unknown", LiveOver: r.P1, CandidateOver: cp, Line: r.Line, Actual: actual, ActualMinutes: minutes, BaseMinutes: base.Minutes, LiveMinutes: live.Minutes, CandidateMinutes: candidate.Minutes, Projection: live.Mean(r.Stat)}
	spread := r.Row.Features().AbsSpread()
	if !math.IsNaN(spread) && !math.IsInf(spread, 0) {
		q.Spread = &spread
	}
	if r.P1 < .5 {
		q.Side = "UNDER"
	}
	if s := r.Selection; s != nil && s.Revision == "exact-quote-selection-v1" && s.Side == q.Side {
		switch s.Status {
		case "posted", "excluded", "alternate-quote":
			q.Status = s.Status
		}
	}
	if r.Rotation != nil {
		q.RelevantOut = len(r.Rotation.RelevantOut)
		q.Supported = r.Rotation.Supported
	}
	return q, err
}
