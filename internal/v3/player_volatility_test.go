package v3
import("testing";"time")
func TestPlayerVolatilityRequiresHistory(t *testing.T){f:=Forecast{Next:&NextEvidence{}};f.Stat="points";if playerVolatility(f,nil,1,time.Now())!=nil{t.Fatal("missing history should not imply volatility")}}
