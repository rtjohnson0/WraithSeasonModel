package combo

import (
	"propsmodel/internal/predictor"
	"sync"
)

type simulationKey struct {
	P          predictor.Pred
	PR, PA, RA float64
	N          int
	Seed       int64
}

var simulations = struct {
	sync.Mutex
	rows  map[simulationKey]*Dist
	order []simulationKey
}{rows: map[simulationKey]*Dist{}}

// CachedSimulate is numerically identical to Simulate. Dist has no public
// mutation API. The bounded cache shares one joint draw across combo markets,
// exact-line repricing, validation and sensitivity analytics.
func CachedSimulate(p predictor.Pred, c Corr, n int, seed int64) *Dist {
	key := simulationKey{p, c.PR, c.PA, c.RA, n, seed}
	simulations.Lock()
	d := simulations.rows[key]
	simulations.Unlock()
	if d != nil {
		return d
	}
	d = Simulate(p, c, n, seed)
	simulations.Lock()
	defer simulations.Unlock()
	if previous := simulations.rows[key]; previous != nil {
		return previous
	}
	if len(simulations.order) >= 512 {
		delete(simulations.rows, simulations.order[0])
		simulations.order = simulations.order[1:]
	}
	simulations.order = append(simulations.order, key)
	simulations.rows[key] = d
	return d
}
