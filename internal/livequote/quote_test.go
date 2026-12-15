package livequote
import "testing"
func TestExactPairedOdds(t *testing.T){
 a,b,ok:=NoVig(-125,105);if !ok||!Matches(-125,105,a,b){t.Fatal(a,b,ok)}
 if Matches(-125,105,.5,.5)||Matches(0,105,a,b)||Matches(-125,0,a,b){t.Fatal("fabricated or invalid quote accepted")}
}
