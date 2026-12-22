package v3
import("testing";"time";"os";"path/filepath";"propsmodel/internal/data")
func TestEmptyLiveSlateDoesNotRewriteHistory(t *testing.T){
 dir:=t.TempDir();p:=filepath.Join(dir,ProductionLogFile);if e:=os.WriteFile(p,[]byte("original"),0600);e!=nil{t.Fatal(e)}
 at:=time.Date(2026,12,17,12,0,0,0,time.UTC)
 if e:=SaveLiveBoard(dir,"2026-12-17",nil,at);e!=nil{t.Fatal(e)}
 a,b,_,ok:=livePublicRows(dir,"2026-12-17",at);if !ok||a==nil||b==nil||len(a)+len(b)!=0{t.Fatal("empty slate not recognized")}
 raw,_:=os.ReadFile(p);if string(raw)!="original"{t.Fatal("ledger changed")}
 if _,_,_,ok:=livePublicRows(dir,"2026-12-18",at);ok{t.Fatal("old slate reused")}
}
func TestExpiredLiveQuotesRemainSeparatePregameResearch(t *testing.T){
 dir:=t.TempDir()
 prop:=fixture(t,data.Points,25.5)
 combo:=fixture(t,data.PRA,30.5)
 at,_:=time.Parse(time.RFC3339,prop.LoggedAt)
 tip,_:=time.Parse(time.RFC3339,prop.Tip)
 if e:=SaveLiveBoard(dir,prop.Date,[]Forecast{prop,combo},at);e!=nil{t.Fatal(e)}
 p,c,sp,sc,_,ok:=livePublicRowsWithSaved(dir,prop.Date,at)
 if !ok||len(p)!=1||len(c)!=1||len(sp)+len(sc)!=0{t.Fatal("fresh capture misplaced")}
 p,c,sp,sc,_,ok=livePublicRowsWithSaved(dir,prop.Date,at.Add(31*time.Minute))
 if !ok||len(p)+len(c)!=0||len(sp)!=1||len(sc)!=1||sp[0].Entry.QuoteAt!=prop.QuoteAt{t.Fatal("expired capture lost or treated as current")}
 if e:=MergeLiveGames(dir,prop.Date,[]int{99},nil,at.Add(32*time.Minute));e!=nil{t.Fatal(e)}
 p,c,sp,sc,_,ok=livePublicRowsWithSaved(dir,prop.Date,at.Add(33*time.Minute))
 if !ok||len(p)+len(c)!=0||len(sp)!=1||len(sc)!=1{t.Fatal("unrelated partition deleted expired research")}
 p,c,sp,sc,_,ok=livePublicRowsWithSaved(dir,prop.Date,tip)
 if !ok||len(p)+len(c)+len(sp)+len(sc)!=0{t.Fatal("started game shown as pregame")}
 _,_,_,_,_,ok=livePublicRowsWithSaved(dir,"2026-12-11",tip)
 if ok{t.Fatal("cross-date research leaked")}
}
