package opportunity

import (
	"math"
	"propsmodel/internal/data"
	"sort"
)

// CountModel separates chance creation from conversion. It is an independent
// experimental model, not a fitted probability calibration for rotation-v5.
type CountModel struct {
	Available          bool    `json:"available"`
	Reason             string  `json:"reason"`
	Games              int     `json:"games"`
	Through            string  `json:"through"`
	ChanceRate         float64 `json:"chanceRate"`
	Conversion         float64 `json:"conversion"`
	ConversionVariance float64 `json:"conversionVariance"`
	ChanceAlpha        float64 `json:"chanceAlpha"`
}

func (ix *Index) FitCount(player int, stat data.Stat, before string) CountModel {
	out := CountModel{Reason: "Need recent covered opportunity history"}
	if ix == nil || (stat != data.Assists && stat != data.Threes && stat != data.Rebounds) || data.DayNumber(before) == 0 {
		return out
	}
	var hist []data.PlayerGame
	for _, g := range ix.History[player] {
		if g.Date < before && data.DayNumber(before)-data.DayNumber(g.Date) <= 365 && g.Minutes > 0 {
			hist = append(hist, g)
		}
	}
	sort.Slice(hist, func(i, j int) bool {
		if hist[i].Date != hist[j].Date {
			return hist[i].Date < hist[j].Date
		}
		return hist[i].GameID < hist[j].GameID
	})
	if len(hist) > 40 {
		hist = hist[len(hist)-40:]
	}
	type observation struct{ ch, success, minutes float64 }
	var rows []observation
	chances, success, minutes, recentCh, recentMin := 0., 0., 0., 0., 0.
	recentN := 0
	for i, g := range hist {
		ch := math.NaN()
		if stat == data.Threes && g.ShootingComplete {
			ch = g.Fg3a
		}
		if stat == data.Rebounds {
			if r, ok := ix.row(player, g.GameID, "rebounding", before); ok {
				ch = r.Value("reb_chances", "rebound_chances_total")
			}
		}
		if stat == data.Assists {
			if r, ok := ix.row(player, g.GameID, "passing", before); ok {
				ch = r.Value("potential_ast")
			}
		}
		y := g.Value(stat)
		if !finite(ch) || !finite(y) || ch < 0 || y < 0 || y > ch {
			continue
		}
		rows = append(rows, observation{ch, y, g.Minutes})
		chances += ch
		success += y
		minutes += g.Minutes
		if i >= len(hist)-10 && data.DayNumber(before)-data.DayNumber(g.Date) <= 60 {
			recentN++
			recentCh += ch
			recentMin += g.Minutes
			out.Through = g.Date
		}
	}
	required := len(hist)
	if required > 10 {
		required = 10
	}
	if recentN < 5 || float64(recentN) < .6*float64(required) || recentMin < 60 || chances < 15 || minutes <= 0 {
		return out
	}
	if len(hist) > 1 && out.Through < hist[len(hist)-2].Date {
		out.Reason = "Newest games lack tracking"
		return out
	}
	longRate := chances / minutes
	// A 60-minute prior shrinks recent volume, not realized makes, to the
	// player's earlier long-run opportunity rate. No opponent-specific bonus.
	out.ChanceRate = (recentCh + 60*longRate) / (recentMin + 60)
	a, b := success+.5, chances-success+.5
	out.Conversion = a / (a + b)
	out.ConversionVariance = a * b / ((a + b) * (a + b) * (a + b + 1))
	num, den := 0., 0.
	for _, r := range rows {
		mu := longRate * r.minutes
		num += (r.ch-mu)*(r.ch-mu) - mu
		den += mu * mu
	}
	if den > 0 {
		out.ChanceAlpha = math.Max(0, num/den) * float64(len(rows)) / float64(len(rows)+20)
	}
	out.Games = recentN
	out.Available = true
	out.Reason = "Earlier opportunity volume × beta-shrunk conversion; opportunity and conversion uncertainty included"
	return out
}

// Moments propagates chance-count and conversion uncertainty through binomial
// thinning. Consumers may moment-match a count distribution, but must label it
// an approximation and validate it independently before live promotion.
func (m CountModel) Moments(minutes float64) (mean, variance float64) {
	if !m.Available || !finite(minutes) || minutes < 0 {
		return 0, 0
	}
	volume := minutes * m.ChanceRate
	chanceVariance := volume + m.ChanceAlpha*volume*volume
	mean = volume * m.Conversion
	variance = volume*m.Conversion*(1-m.Conversion) + chanceVariance*m.Conversion*m.Conversion + (chanceVariance+volume*volume-volume)*m.ConversionVariance
	return mean, math.Max(mean, variance)
}
