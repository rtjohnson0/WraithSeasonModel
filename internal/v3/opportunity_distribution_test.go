package v3
import "testing"
func TestOpportunityDistributionRejectsUnsupported(t *testing.T){
 for _,stat:=range []string{"points","threes","assists","rebounds"}{f:=Forecast{};f.Stat=stat;if opportunityDistribution(f)!=nil{t.Fatal(stat)}}
}
