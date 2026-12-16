package main

import (
 "testing"
 "propsmodel/internal/data"
)
func TestResearchIncludesRosterWithoutForecasts(t *testing.T){
 roster:=map[int]ResearchPlayer{1:{ID:1,Name:"Roster Only",Active:true,Team:"BOS"},2:{ID:2,Name:"Player",Active:true,Team:"NYK"}}
 g:=data.PlayerGame{PlayerID:2,GameID:10,Date:"2026-12-15",Season:2026,Name:"Player",TeamID:2,TeamAbbr:"NYK",HomeTeamID:2,VisitorTeamID:1,Minutes:20,SourceFinal:true,AnalyticsReady:true,BoxScoreComplete:true,Pts:0,Reb:3,Ast:4}
 future:=g;future.GameID=11;future.Date="2026-12-17"
 incomplete:=g;incomplete.GameID=12;incomplete.AnalyticsReady=false
 dup:=g;dup.GameID=13
 bad:=dup;bad.Pts=99
 r:=buildPlayerResearch(roster,[]data.PlayerGame{g,g,future,incomplete,dup,bad},"2026-12-16")
 if r==nil||len(r.Players)!=2||len(r.Players[0].Games)!=0||len(r.Players[1].Games)!=1||r.Through!="2026-12-15"{t.Fatalf("unexpected research %+v",r)}
 if r.Players[1].Games[0].Points!=0{t.Fatal("zero production must remain known")}
}
