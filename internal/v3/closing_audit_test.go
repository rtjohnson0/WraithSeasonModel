package v3
import(
 "testing"
 "propsmodel/internal/data"
 "propsmodel/internal/sgo"
)
func TestClosingMatchRequiresOriginalIdentityAndLatestHandicap(t *testing.T){
 f:=fixture(t,data.Points,17.5);f.Book="sgo/test";f.Side="OVER";f.Odds=-110
 mk:=func(at string,line float64,odds int)sgo.SnapshotRow{
  return sgo.SnapshotRow{CapturedAt:at,PlayerLine:sgo.PlayerLine{PlayerKey:"TEST_1_NBA",Name:f.Player,EventID:"E1",EventStart:f.Tip,Book:"test",Stat:data.Points,Line:line,UnderLine:line,OverOdds:odds,UnderOdds:-110,Period:"game",PairVerified:true,OverUpdatedAt:at,UnderUpdatedAt:at}}
 }
 open:=mk(f.QuoteAt,f.Line,-110);close:=mk("2026-12-10T22:50:00Z",f.Line,-130)
 v,s:=closingMatch(f,buildClosingIndex([]sgo.SnapshotRow{open,close}));if s!="paired"||v<=0{t.Fatal(v,s)}
 changed:=mk("2026-12-10T22:55:00Z",18.5,-110)
 if _,s:=closingMatch(f,buildClosingIndex([]sgo.SnapshotRow{open,close,changed}));s!="changed"{t.Fatal(s)}
 if _,s:=closingMatch(f,buildClosingIndex([]sgo.SnapshotRow{close}));s!="missing"{t.Fatal(s)}
 wrong:=open;wrong.PlayerKey="OTHER"
 if _,s:=closingMatch(f,buildClosingIndex([]sgo.SnapshotRow{open,wrong,close}));s!="missing"{t.Fatal(s)}
 if _,s:=closingMatch(f,buildClosingIndex([]sgo.SnapshotRow{open,close,mk("2026-12-10T23:01:00Z",19.5,-120)}));s!="paired"{t.Fatal(s)}
}
