package main
import("testing";"time";"math")
func TestFoulExposureAsOfAndProbability(t *testing.T){
 at,_:=time.Parse(time.RFC3339,"2026-12-10T18:00:00Z")
 b:=Box{1,2,3,"2026-12-09",at.Add(-time.Hour),30,4}
 revised:=b;revised.At=at.Add(time.Hour);revised.Fouls=6
 f:=fit([]Box{b,b,revised},"2026-12-10",at)
 if f.League.N!=1||f.League.Fouls!=4{t.Fatal(f)}
 if fivePlus(0)!=0||math.Abs(fivePlus(3)-.18473675547622787)>1e-9{t.Fatal("invalid Poisson tail")}
 if _,_,ok:=f.predict(2,30);ok{t.Fatal("thin sample accepted")}
}
func TestMissingFoulsNeverBecomeZero(t *testing.T){
 raw:=[]byte(`{"_stats_endpoint":"/nba/v1/stats","_stats_fetched_at":"2026-12-10T03:00:00Z","game":{"id":1,"date":"2026-12-09","status":"Final","home_team_id":1,"visitor_team_id":2},"team":{"id":1},"player":{"id":2},"min":"30:00"}`)
 if _,ok:=decode(raw);ok{t.Fatal("missing personal fouls accepted")}
}
