package v3
import(
 "testing"
 "math"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/opportunity"
 "propsmodel/internal/rotation"
)
func TestStarterMinutesRobustToShortAppearance(t *testing.T){
 samples:=[]WorkloadSample{{Minutes:32},{Minutes:7.6},{Minutes:35.8},{Minutes:30.4},{Minutes:27}}
 median,target,ok:=starterTarget(samples,27)
 if !ok||math.Abs(median-30.4)>1e-8||math.Abs(target-29.04)>1e-8{t.Fatal(median,target,ok)}
 if _,_,ok:=starterTarget(samples,32);ok{t.Fatal("unnecessary boost")}
}
func TestStarterRequiresFreshLineupAndAvailablePlayer(t *testing.T){
 f:=fixture(t,data.Points,17.5);at,_:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 l:=opportunity.Projected{Game:f.GameID,Team:1,Status:"expected",Captured:f.QuoteAt,Updated:f.QuoteAt}
 for i,pos:=range []string{"PG","SG","SF","PF","C"}{p:=opportunity.Starter{Position:pos};p.Player.ID=i+1;l.Lineup=append(l.Lineup,p)}
 s:=&StarterWorkload{Lineup:l,OwnStatus:"Questionable",Absent:rotation.Status{PlayerID:8,Status:"Out",At:f.QuoteAt},AbsentBaseline:25,AbsentPosition:"G",PlayerPosition:"PG"}
 if !starterInputs(f,s,at){t.Fatal("valid conditional scenario rejected")}
 s.OwnStatus="Out";if starterInputs(f,s,at){t.Fatal("out player accepted")}
 s.OwnStatus="Questionable";s.AbsentPosition="C";if starterInputs(f,s,at){t.Fatal("wrong position group accepted")}
 s.AbsentPosition="G";s.Lineup.Lineup[1].Position="G";if starterInputs(f,s,at){t.Fatal("invalid starter slot accepted")}
 s.Lineup.Lineup[1].Position="SG";s.Lineup.Captured=f.Tip;if starterInputs(f,s,at){t.Fatal("future lineup accepted")}
}

func TestStarterMinutesHarperCaseAndNonFiniteEvidence(t *testing.T){
 samples:=[]WorkloadSample{{Minutes:32.0833333333},{Minutes:7.6},{Minutes:35.8333333333},{Minutes:30.45},{Minutes:26.9666666667}}
 med,target,ok:=starterTarget(samples,27.0128929178)
 if !ok||math.Abs(med-30.45)>1e-8||math.Abs(target-29.0751571671)>1e-8{t.Fatal(med,target,ok)}
 samples[1].Minutes=math.NaN()
 if _,_,ok:=starterTarget(samples,27);ok{t.Fatal("nonfinite workload accepted")}
}
