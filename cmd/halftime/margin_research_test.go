package main
import("testing";"propsmodel/internal/picklog")
func TestMarginResearchOnlyExplicitHalftimeScore(t *testing.T){
 a,b:=75.,50.;g:=Game{ID:1,Status:"Halftime",HomeID:2,AwayID:3,HomeScore:&a,AwayScore:&b}
 r:=HalftimeResearch{Question:picklog.Entry{GameID:1,ProjMin:32,ProjMean:20},FirstHalfMinutes:16,FirstHalfTotal:12,RemainingMinutes:16}
 q:=marginResearch(r,g,2);if q==nil||q.TeamMargin!=25||q.RemainingMinutes>=16{t.Fatal(q)}
 if q:=marginResearch(r,g,3);q==nil||q.TeamMargin!=-25{t.Fatal(q)}
 g.HomeScore=nil;if marginResearch(r,g,2)!=nil{t.Fatal("missing score inferred")}
 g.HomeScore=&a;g.Status="3rd Quarter";if marginResearch(r,g,2)!=nil{t.Fatal("wrong phase")}
}
