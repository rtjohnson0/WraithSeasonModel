package main

import (
 "encoding/json"
 "testing"
)

func TestLiveAvailabilityOnlyUsesExplicitExitStatus(t *testing.T){
 raw:=json.RawMessage(`{"id":9,"date":"2026-12-17","status":"Halftime","home_team":{"id":1,"players":[{"player":{"id":11},"status":"will not return","min":"11:18","pts":2,"reb":0,"ast":1,"fg3m":0},{"player":{"id":12},"min":"0:00","pts":0,"reb":0,"ast":0,"fg3m":0}]},"visitor_team":{"id":2,"players":[]}}`)
 _,stats,ok:=parseLiveBox(raw,map[string]int{"1/2":9})
 if !ok||!liveUnavailable(stats[11].Availability)||liveUnavailable(stats[12].Availability){t.Fatal(stats)}
 for _,s:=range []string{"","questionable","injured","bench","DNP"}{if liveUnavailable(explicitLiveAvailability(s)){t.Fatal(s)}}
}
