package opportunity
import("testing";"time";"propsmodel/internal/data")
func TestLoadAtBoxHistoryCutoffAndAmbiguity(t *testing.T){
 at,_:=time.Parse(time.RFC3339,"2026-12-10T18:00:00Z")
 first:=data.PlayerGame{PlayerID:1,GameID:7,TeamID:2,Date:"2026-12-08",SourceFinal:true,BoxScoreComplete:true,Minutes:30,Pts:15,SourceFetchedAt:"2026-12-09T04:00:00Z"}
 late:=first;late.Pts=50;late.SourceFetchedAt="2026-12-11T00:00:00Z"
 revised:=first;revised.Pts=16;revised.SourceFetchedAt="2026-12-10T05:00:00Z"
 ix,e:=LoadAt(t.TempDir(),[]data.PlayerGame{late,revised,first},at)
 if e!=nil||len(ix.History[1])!=1||ix.History[1][0].Pts!=16||ix.Rejected["future box capture"]!=1{t.Fatal(ix,e)}
 conflict:=revised;conflict.Pts=99
 ix,e=LoadAt(t.TempDir(),[]data.PlayerGame{first,revised,conflict},at)
 if e!=nil||len(ix.History[1])!=0||ix.Rejected["ambiguous box versions"]!=1{t.Fatal(ix,e)}
}
