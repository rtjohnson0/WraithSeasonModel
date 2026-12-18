package main

import (
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

func TestActiveRosterAtomicRefresh(t *testing.T) {
 dir:=t.TempDir()
 path:=filepath.Join(dir,"players_active.jsonl")
 if err:=os.WriteFile(path,[]byte("previous"),0644);err!=nil{t.Fatal(err)}
 for _,fetch:=range []func(func(json.RawMessage)error)error{
  func(visit func(json.RawMessage)error)error{_ = visit(json.RawMessage(`{"id":1,"team":{"id":1}}`));return fmt.Errorf("page failed")},
  func(visit func(json.RawMessage)error)error{return visit(json.RawMessage(`{"id":1,"team":{"id":1}}`))},
 }{
  if err:=refreshActiveRoster(dir,fetch);err==nil{t.Fatal("partial roster accepted")}
  got,_:=os.ReadFile(path);if string(got)!="previous"{t.Fatal("previous roster lost")}
 }
 err:=refreshActiveRoster(dir,func(visit func(json.RawMessage)error)error{
  for team:=1;team<=30;team++{for n:=1;n<=8;n++{
   if err:=visit(json.RawMessage(fmt.Sprintf(`{"id":%d,"team":{"id":%d}}`,team*100+n,team)));err!=nil{return err}
  }}
  return nil
 })
 if err!=nil{t.Fatal(err)}
 got,_:=os.ReadFile(path);if string(got)=="previous"||len(got)==0{t.Fatal("new capture not installed")}
}
