package v3
import("testing";"time";"propsmodel/internal/data")
func TestFrozenReplayWindow(t *testing.T){
 at:=time.Date(2026,11,20,0,0,0,0,time.UTC)
 if e:=validateHistoricalWindow("2026-11-21","2026-12-08",at);e!=nil{t.Fatal(e)}
 for _,p:=range [][2]string{{"2026-11-21","2026-12-11"},{"2026-11-20","2026-12-08"},{"2026-12-08","2026-11-21"},{"bad","2026-12-08"}}{if validateHistoricalWindow(p[0],p[1],at)==nil{t.Fatalf("accepted %v",p)}}
}
func TestFrozenReplayFixedMethods(t *testing.T){
 for s,want:=range map[data.Stat]string{data.Assists:"combined",data.Rebounds:"combined",data.Threes:"opportunity",data.Points:"unchanged"}{if fixedReplayMethod(s)!=want{t.Fatalf("wrong policy for %s",s)}}
}
func TestFrozenReplayRejectsChangedManifest(t *testing.T){
 if _,e:=GradeHistoricalComponents("no-data",[]byte("{}"),"not-the-digest");e==nil{t.Fatal("accepted modified manifest")}
}
