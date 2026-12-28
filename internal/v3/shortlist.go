package v3

import (
	"fmt"
	"path/filepath"
	"propsmodel/internal/data"
	"sort"
)

const FirstShortlistPolicy = "first-slate-top15-v1"

func shortlistCohort(f Forecast) string {
	if f.Next == nil { return LogFile }
	if f.Next.Production != nil { return ProductionLogFile }
	return JointLogFile
}

// FreezeFirstShortlist marks the first complete eligible capture per date and
// revision, with up to 15 singles and 15 combos separately. Subsequent refreshes
// cannot add a winner or replace a loser. Historical dates are never backfilled.
func FreezeFirstShortlist(dir string, rows []Forecast) error {
	if len(rows)==0 { return nil }
	date, cohort := rows[0].Date, shortlistCohort(rows[0])
	for _, f := range rows {
		if f.Date != date || shortlistCohort(f) != cohort || f.ShortlistPolicy != "" || f.ShortlistRank != 0 {
			return fmt.Errorf("mixed or already classified shortlist capture")
		}
	}
	old, err := Read[Forecast](filepath.Join(dir,cohort))
	if err != nil { return err }
	for _, f := range old {
		if f.Date == date { return nil }
	}
	markFirstShortlist(rows)
	return nil
}
// Rank already qualified forecasts by the lower of conservative and
// adverse-workload price margins. Never use later results or change tiers.
func shortlistMargin(f Forecast)float64{
 if f.Next==nil||f.Next.SelectionEvidence==nil{return -2}
 e:=f.Next.SelectionEvidence
 if !finite(e.Edge)||e.BreakEven<=0||e.BreakEven>=1||!finite(e.BreakEven){return -2}
 margin:=e.Edge
 if e.StressProbability!=nil&&finite(*e.StressProbability)&&*e.StressProbability-e.BreakEven<margin{
  margin=*e.StressProbability-e.BreakEven
 }
 return margin
}
func markFirstShortlist(rows []Forecast) {
	groups := map[bool][]int{}
	for i := range rows {
		f := &rows[i]
		f.ShortlistPolicy = FirstShortlistPolicy
		if f.Selection == SelectionPolicy && f.Tier == "PAPER" && finite(ModelScore(*f)) && ModelScore(*f)+1e-9 >= MainScoreFloor {
			c := data.Stat(f.Stat).IsCombo()
			groups[c] = append(groups[c],i)
		}
	}
	for _, ids := range groups {
		sort.SliceStable(ids,func(i,j int)bool{
			a,b := rows[ids[i]],rows[ids[j]]
			if x,y:=shortlistMargin(a),shortlistMargin(b);x!=y{return x>y}
            if ModelScore(a)!=ModelScore(b) { return ModelScore(a)>ModelScore(b) }
			if a.Prob!=b.Prob { return a.Prob>b.Prob }
			ak,bk:=fmt.Sprintf("%d/%s",a.PlayerID,a.Stat),fmt.Sprintf("%d/%s",b.PlayerID,b.Stat)
			if ak!=bk {return ak<bk}
			return key(a)<key(b)
		})
		seen:=map[string]bool{}
		rank:=0
		for _, i := range ids {
			if seen[key(rows[i])] {continue}
			seen[key(rows[i])]=true
			rank++
			if rank>15 {break}
			rows[i].ShortlistRank=rank
		}
	}
}
