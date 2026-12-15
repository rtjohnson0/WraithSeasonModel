package main
import("testing";"encoding/json";"fmt")
func TestPostgameLabelsRequireFiveStartersAndFullQuarter(t *testing.T){
 g:=Game{ID:9,Status:"Final"};g.Home.ID=1;g.Away.ID=2
 var l,q []json.RawMessage
 for team:=1;team<=2;team++{for p:=1;p<=5;p++{id:=team*10+p;l=append(l,json.RawMessage(fmt.Sprintf(`{"game_id":9,"starter":true,"player":{"id":%d},"team":{"id":%d}}`,id,team)));q=append(q,json.RawMessage(fmt.Sprintf(`{"period":4,"game":{"id":9},"player":{"id":%d},"team":{"id":%d},"min":"12:00"}`,id,team)))}}
 if !validLineups(g,l)||!validQuarter(g,q){t.Fatal("complete labels rejected")}
 if validLineups(g,l[:9])||validQuarter(g,q[:9]){t.Fatal("partial data accepted")}
 q[0]=json.RawMessage(`{"period":1,"game":{"id":9},"player":{"id":11},"team":{"id":1},"min":"12:00"}`)
 if validQuarter(g,q){t.Fatal("wrong quarter accepted")}
}
