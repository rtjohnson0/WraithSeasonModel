package v3

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"propsmodel/internal/feat"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"propsmodel/internal/v22shadow"
	"time"
)

// Earlier V3 singles already identify an immutable replay. Recover only that
// exact source, never a newer injury report or another quote for the player.
// Missing combo replay hashes remain unavailable; no guessed reconstruction.
func recoverSources(dir string, forecasts []Forecast) map[string]*SourceDetails {
	out := map[string]*SourceDetails{}
	wanted := map[string]Forecast{}
	dates := map[string]bool{}
	for _, f := range forecasts {
		_, dateErr := time.Parse("2006-01-02", f.Date)
		modelID, me := hex.DecodeString(f.ModelID)
		sourceID, se := hex.DecodeString(f.SourceID)
		if f.Source == nil && f.Policy == Policy && dateErr == nil && me == nil && se == nil && len(modelID) == 32 && len(sourceID) == 32 {
			wanted[f.SourceID] = f
			dates[f.Date] = true
		}
	}
	models := map[string]*predictor.Model{}
	for date := range dates {
		base := filepath.Join(dir, rotation.EvidenceDirectory(rotation.GuardedPolicy), "replay")
		rows, e := Read[replay.Record](filepath.Join(base, "decisions_"+date+".jsonl"))
		if e != nil {
			continue
		}
		for _, r := range rows {
			id := v22shadow.SourceID(r)
			f, ok := wanted[id]
			if !ok || f.ModelID != r.ModelID || f.Date != r.Date || f.GameID != r.Row.G.GameID || f.PlayerID != r.Row.G.PlayerID || f.Stat != string(r.Stat) || f.Line != r.Line || f.Tip != r.Tip || r.SelectionPolicy != rotation.GuardedPolicy || r.Rotation == nil || r.Rotation.Policy != rotation.GuardedPolicy {
				continue
			}
			at, ea := time.Parse(time.RFC3339Nano, r.At)
			logged, el := time.Parse(time.RFC3339Nano, f.LoggedAt)
			if ea != nil || el != nil || at.After(logged) || len(r.Row.X) != len(feat.CommonSpecs) {
				continue
			}
			schema := true
			for k := range r.Row.S {
				schema = schema && len(r.Row.S[k]) == len(feat.StatSpecs[k])
			}
			if !schema {
				continue
			}
			m, seen := models[r.ModelID]
			if !seen {
				b, e := os.ReadFile(filepath.Join(base, "model_"+r.ModelID+".json"))
				if e == nil {
					h := sha256.Sum256(b)
					if hex.EncodeToString(h[:]) == r.ModelID {
						var saved predictor.Model
						if json.Unmarshal(b, &saved) == nil && saved.TrainedBefore != "" && saved.TrainedBefore < r.Date {
							m = &saved
						}
					}
				}
				models[r.ModelID] = m
			}
			out[id] = detailsFromRecord(r, m, r.At)
		}
	}
	return out
}
