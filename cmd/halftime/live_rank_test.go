package main
import("testing";"time")
func TestLiveRankExpiration(t *testing.T){now:=time.Date(2026,12,15,20,0,0,0,time.UTC);r:=liveRankRow{"a",now.Format(time.RFC3339),now.Format(time.RFC3339),.6,.4,0,.5};if len(rankLiveResearch([]liveRankRow{r},now))!=1||len(rankLiveResearch([]liveRankRow{r},now.Add(4*time.Minute)))!=0{t.Fatal("expiry")}}
