package main
import("testing";"encoding/json")
func TestHalftimeBoundary(t *testing.T){
 for _,s:=range []string{"Halftime","Half Time","End of 2nd Quarter"}{if !halftime(s){t.Fatal(s)}}
 for _,s:=range []string{"First Half","Second Half","3rd Quarter","Final","In Progress"}{if halftime(s){t.Fatal(s)}}
}
func TestLiveBoxRejectsNegativeAndFractionalTotals(t *testing.T){
 for _,raw:=range []string{`{"game":{"id":1},"player":{"id":2},"pts":-1,"reb":2,"ast":3,"fg3m":0}`,`{"game":{"id":1},"player":{"id":2},"pts":2.5,"reb":2,"ast":3,"fg3m":0}`}{if _,ok:=parseStats(json.RawMessage(raw));ok{t.Fatal(raw)}}
}
