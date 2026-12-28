package v3
import("testing";"propsmodel/internal/data")
func TestDiversifyMainKeepsBestSharedComponentAndIndependentMarkets(t *testing.T){
 makeRow:=func(s data.Stat,edge float64,pid int)Forecast{
  f:=fixture(t,s,12.5);f.PlayerID=pid;f.Tier="PAPER";f.Next=&NextEvidence{SelectionEvidence:&SelectionEvidence{Edge:edge}}
  return f
 }
 rows:=[]Forecast{makeRow(data.PRA,.06,1),makeRow(data.Points,.04,1),makeRow(data.Threes,.03,1),makeRow(data.Assists,.03,2),makeRow(data.Rebounds,.02,2)}
 diversifyMain(rows)
 if rows[0].Tier!="PAPER"||rows[1].Tier!="LEAN"||rows[2].Tier!="LEAN"||rows[3].Tier!="PAPER"||rows[4].Tier!="PAPER"{t.Fatal("overlap selection failed")}
 if rows[1].Next.SelectionEvidence.Overlap.PrimaryStat!="pra"{t.Fatal("missing explanation")}
 if marketsOverlap(data.Assists,data.Rebounds)||!marketsOverlap(data.Points,data.Threes){t.Fatal("incorrect component mapping")}
}

func TestOverlapAccountsForAdverseMinutes(t *testing.T){
 combo:=fixture(t,data.PRA,25.5)
 single:=fixture(t,data.Points,17.5)
 stress:=.51
 combo.Next=&NextEvidence{SelectionEvidence:&SelectionEvidence{Edge:.12,BreakEven:.52,StressProbability:&stress}}
 single.Next=&NextEvidence{SelectionEvidence:&SelectionEvidence{Edge:.04,BreakEven:.52}}
 rows:=[]Forecast{combo,single}
 for i:=range rows{rows[i].Tier="PAPER"}
 diversifyMain(rows)
 if rows[0].Tier!="LEAN" || rows[1].Tier!="PAPER" || rows[0].Next.SelectionEvidence.Overlap==nil{t.Fatal("fragile combo displaced the stronger single")}
}
