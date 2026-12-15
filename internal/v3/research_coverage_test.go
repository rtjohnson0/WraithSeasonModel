package v3
import ("testing";"time")
func TestRankAnomaliesDoNotReconstructShortlist(t *testing.T){
 d,m:=rankAnomalies(map[int]int{1:1,2:2,4:1})
 if d!=1||m!=1{t.Fatal(d,m)}
 d,m=rankAnomalies(map[int]int{1:1,2:1});if d!=0||m!=0{t.Fatal(d,m)}
}
func TestEmptyResearchCoverageIsNotAnAccuracyClaim(t *testing.T){
 r,e:=ResearchCoverageAudit(t.TempDir(),time.Now())
 if e!=nil||len(r.Slates)!=0{t.Fatal(r,e)}
}
