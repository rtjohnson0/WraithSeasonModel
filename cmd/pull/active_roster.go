package main

import (
 "bufio"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
)

// Download to a private temporary file. A failed or partial page must never
// truncate the last successfully captured active roster.
func refreshActiveRoster(dir string, fetch func(func(json.RawMessage) error) error) error {
 if err:=os.MkdirAll(dir,0755);err!=nil{return err}
 f,err:=os.CreateTemp(dir,".active-roster-*")
 if err!=nil{return err}
 defer os.Remove(f.Name())
 defer f.Close()
 w:=bufio.NewWriter(f)
 seen:=map[int]int{}
 teams:=map[int]int{}
 err=fetch(func(raw json.RawMessage)error{
  var r struct {
   ID int `json:"id"`
   TeamID int `json:"team_id"`
   Team struct{ ID int `json:"id"` } `json:"team"`
  }
  if err:=json.Unmarshal(raw,&r);err!=nil{return err}
  if r.TeamID>0&&r.Team.ID>0&&r.TeamID!=r.Team.ID{return fmt.Errorf("conflicting team for player %d",r.ID)}
  team:=r.Team.ID;if team==0{team=r.TeamID}
  if r.ID<=0||team<0{return fmt.Errorf("invalid active-player identity")}
  if previous,ok:=seen[r.ID];ok{
   if previous!=team{return fmt.Errorf("conflicting active roster for player %d",r.ID)}
   return nil
  }
  seen[r.ID]=team
  if team>0{teams[team]++}
  var compact json.RawMessage=raw
  body,err:=json.Marshal(compact);if err!=nil{return err}
  if _,err=w.Write(body);err!=nil{return err}
  return w.WriteByte('\n')
 })
 if err!=nil{return err}
 // The endpoint is league-wide; reject grossly incomplete pages, including
 // silently successful partial pagination. Do not require a fixed roster size.
 if len(teams)!=30{return fmt.Errorf("incomplete active-player capture: %d teams",len(teams))}
 for team,n:=range teams{if n<8{return fmt.Errorf("incomplete active roster: team %d has %d players",team,n)}}
 if err=w.Flush();err!=nil{return err}
 if err=f.Sync();err!=nil{return err}
 if err=f.Close();err!=nil{return err}
 if err=os.Chmod(f.Name(),0644);err!=nil{return err}
 if err=os.Rename(f.Name(),filepath.Join(dir,"players_active.jsonl"));err!=nil{return err}
 fmt.Printf("wrote %d active players across %d teams\n",len(seen),len(teams))
 return nil
}
