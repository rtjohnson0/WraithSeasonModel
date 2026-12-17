package v3
import("testing";"math")
func TestTeammateSimilarityIgnoresTargetMinutes(t *testing.T){
 a:=map[int]float64{1:30,2:35,3:20};b:=map[int]float64{1:40,2:35,3:20}
 if math.Abs(teammateSimilarity(a,b,1)-1)>1e-9{t.Fatal("target minutes leaked into similarity")}
 if s:=teammateSimilarity(a,map[int]float64{1:30,4:35,5:20},1);s!=0{t.Fatal(s)}
}
