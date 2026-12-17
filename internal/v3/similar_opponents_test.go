package v3
import "testing"
func TestSimilarOpponentsExcludeOwnAndThinTeams(t *testing.T){
 p:=map[int]opponentProfile{1:{10,100,1.1,1.1,0},2:{10,101,1.1,1.1,0},3:{10,100,1.1,1.1,0},4:{3,100,1.1,1.1,0},5:{10,115,1.3,.9,20}}
 x:=similarOpponents(p,1,3);if len(x)!=1||x[0].Team!=2{t.Fatal(x)}
}
