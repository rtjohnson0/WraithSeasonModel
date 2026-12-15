package main
import("testing";"time";"propsmodel/internal/picklog";"propsmodel/internal/rotation";"propsmodel/internal/opportunity")
func TestExpectedRoleRejectsPostCaptureActualInformation(t *testing.T){
 f:=picklog.Entry{GameID:9,PlayerID:1,Rotation:&rotation.Context{}}
 at,_:=time.Parse(time.RFC3339,"2026-12-10T18:00:00Z")
 l:=opportunity.Projected{Game:9,Team:2,Status:"expected",Captured:"2026-12-10T17:55:00Z",Updated:"2026-12-10T17:50:00Z"}
 for i,pos:=range []string{"PG","SG","SF","PF","C"}{p:=opportunity.Starter{Position:pos};p.Player.ID=i+1;l.Lineup=append(l.Lineup,p)}
 f.Rotation.PregameLineups=[]opportunity.Projected{l}
 if start,_,ok:=expectedRole(f,2,at);!ok||!start{t.Fatal("starter missing")}
 f.PlayerID=8;if start,_,ok:=expectedRole(f,2,at);!ok||start{t.Fatal("bench missing")}
 f.Rotation.PregameLineups[0].Captured="2026-12-10T18:01:00Z"
 if _,_,ok:=expectedRole(f,2,at);ok{t.Fatal("future lineup")}
}
