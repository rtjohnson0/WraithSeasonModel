package main
import("testing";"propsmodel/internal/picklog";"math")
func TestHalftimeResearchUsesOriginalMinutesAndObservedExposure(t *testing.T){
 p:=picklog.Entry{Date:"2026-11-25",GameID:11,PlayerID:22,Player:"Test",Stat:"assists",Side:"OVER",Line:6.5,Tip:"2026-11-25T19:00:00Z",LoggedAt:"2026-11-25T18:10:00Z",Period:"game",QuoteAt:"2026-11-25T18:09:00Z",SourceUpdatedAt:"2026-11-25T18:09:00Z",Odds:-110,Book:"test",AuditVersion:2,ProjMin:30,ProjMean:6}
 m:=15.;s:=StatLine{GameID:11,PlayerID:22,Minutes:&m,Assists:5}
 r:=halftimeResearch(p,s,"2026-11-25T20:00:00Z")
 if r==nil||math.Abs(r.WorkloadMean-8)>1e-8||r.AdaptiveMean<=r.WorkloadMean||r.RemainingMinutes!=15{t.Fatal(r)}
 s.Minutes=nil;if halftimeResearch(p,s,"2026-11-25T20:00:00Z")!=nil{t.Fatal("missing minutes")}
}
