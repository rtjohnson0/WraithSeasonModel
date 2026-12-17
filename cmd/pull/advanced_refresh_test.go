package main
import "testing"
func TestAdvancedRefreshStart(t *testing.T){
 for _,c:=range []struct{stats,advanced,want string}{
 {"2026-12-16","2026-12-16","2026-12-14"},
 {"2026-12-16","2026-12-10","2026-12-08"},
 {"2026-12-16","","2026-12-09"},
 {"2026-12-16","2026-12-17","2026-12-14"},
 }{if got:=advancedRefreshStart(c.stats,c.advanced);got!=c.want{t.Fatal(c,got)}}
}
