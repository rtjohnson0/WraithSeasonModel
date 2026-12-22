package rotation

import (
 "math"
 "testing"
)

func TestKnownTradeVacancyFavorsCompatibleRotation(t *testing.T){
 rows,roster:=fixture(1)
 for i:=range rows{
  rows[i].Pos="G"
  if rows[i].PlayerID==101||rows[i].PlayerID==102{rows[i].Pos="C"}
 }
 roster[101]=2
 a:=New(rows).Allocate(1,"2026-11-11",roster,nil)
 if !a.Valid||!a.RosterChange||a.DepartedMinutes<=0||a.Minutes[101]!=0{t.Fatal(a)}
 sum:=0.
 for id,m:=range a.Minutes{if roster[id]!=1||m>48{t.Fatal(id,m)};sum+=m}
 if math.Abs(sum-240)>1e-7||a.Minutes[102]<=a.Minutes[104]{t.Fatal(a)}
 if target,ok:=SupportedTarget(a,102);!ok||target!=a.Minutes[102]{t.Fatal("confirmed trade never reached guarded target",target,ok)}
 a.RelevantOut=[]int{103};a.Supported=false
 if _,ok:=SupportedTarget(a,102);ok{t.Fatal("unvalidated concurrent absence bypassed gate")}
 delete(roster,101)
 b:=New(rows).Allocate(1,"2026-11-11",roster,nil)
 if b.RosterChange{t.Fatal("missing roster identity treated as trade")}
}
