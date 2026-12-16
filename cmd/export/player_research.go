package main

import (
 "bufio"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "time"

 "propsmodel/internal/data"
)

// Research is observational, separate from the forecasting pipeline.
// Compact positional arrays are intentionally avoided so absent fields cannot
// be confused with zero production. Only the current cached season is exported.
type ResearchGame struct {
 Date string `json:"date"`
 GameID int `json:"gameId"`
 Opp string `json:"opp,omitempty"`
 Home bool `json:"home"`
 Minutes float64 `json:"minutes"`
 Points float64 `json:"points"`
 Rebounds float64 `json:"rebounds"`
 Assists float64 `json:"assists"`
 Threes float64 `json:"threes"`
}
type ResearchPlayer struct {
 ID int `json:"id"`
 Name string `json:"name"`
 Team string `json:"team,omitempty"`
 Position string `json:"position,omitempty"`
 Active bool `json:"active"`
 Games []ResearchGame `json:"games,omitempty"`
}
type PlayerResearch struct {
 Season int `json:"season"`
 Through string `json:"through,omitempty"`
 Players []ResearchPlayer `json:"players"`
}
type researchRoster struct {
 ID int `json:"id"`
 First string `json:"first_name"`
 Last string `json:"last_name"`
 Position string `json:"position"`
 Team struct { Abbr string `json:"abbreviation"` } `json:"team"`
}
func readResearchRoster(dir string) (map[int]ResearchPlayer,error) {
 out:=map[int]ResearchPlayer{}
 f,e:=os.Open(filepath.Join(dir,"players_active.jsonl"))
 if os.IsNotExist(e){return out,nil};if e!=nil{return nil,e};defer f.Close()
 s:=bufio.NewScanner(f);s.Buffer(make([]byte,65536),1<<20)
 for s.Scan(){var row researchRoster;if json.Unmarshal(s.Bytes(),&row)!=nil||row.ID<=0{continue};name:=strings.TrimSpace(row.First+" "+row.Last);if name==""{continue};out[row.ID]=ResearchPlayer{ID:row.ID,Name:name,Team:row.Team.Abbr,Position:row.Position,Active:true}}
 return out,s.Err()
}
func buildPlayerResearch(roster map[int]ResearchPlayer, rows []data.PlayerGame, date string) *PlayerResearch {
 season:=data.SeasonOf(date)
 if season<=0{return nil}
 out:=&PlayerResearch{Season:season,Players:[]ResearchPlayer{}}
 players:=map[int]ResearchPlayer{}
 for id,p:=range roster{players[id]=p}
 abbr:=map[int]string{}
 for _,g:=range rows{if g.SourceFinal&&g.TeamAbbr!=""{abbr[g.TeamID]=g.TeamAbbr}}
 // Reject conflicting duplicates rather than double-counting a game.
 type key struct{player,game int}
 seen:=map[key]data.PlayerGame{}
 conflict:=map[key]bool{}
 for _,g:=range rows{
  if g.Season!=season||g.Date>date||g.PlayerID<=0||g.GameID<=0||g.Minutes<=0||!g.SourceFinal||!g.AnalyticsReady||!g.BoxScoreComplete{continue}
  if _,e:=time.Parse("2006-01-02",g.Date);e!=nil{continue}
  k:=key{g.PlayerID,g.GameID}
  if old,ok:=seen[k];ok&&(old.Date!=g.Date||old.TeamID!=g.TeamID||old.HomeTeamID!=g.HomeTeamID||old.VisitorTeamID!=g.VisitorTeamID||old.Minutes!=g.Minutes||old.Pts!=g.Pts||old.Reb!=g.Reb||old.Ast!=g.Ast||old.Fg3m!=g.Fg3m){conflict[k]=true}
  seen[k]=g
 }
 ordered:=make([]data.PlayerGame,0,len(seen))
 for k,g:=range seen{if !conflict[k]{ordered=append(ordered,g)}}
 sort.Slice(ordered,func(i,j int)bool{if ordered[i].Date!=ordered[j].Date{return ordered[i].Date<ordered[j].Date};return ordered[i].GameID<ordered[j].GameID})
 for _,g:=range ordered{
  p,ok:=players[g.PlayerID]
  if !ok{p=ResearchPlayer{ID:g.PlayerID,Name:g.Name}}
  if p.Name==""{continue}
  if !p.Active||p.Team==""{p.Team=g.TeamAbbr}
  if !p.Active||p.Position==""{p.Position=g.Pos}
  home:=g.TeamID==g.HomeTeamID
  opp:=g.HomeTeamID;if home{opp=g.VisitorTeamID}
  p.Games=append(p.Games,ResearchGame{Date:g.Date,GameID:g.GameID,Opp:abbr[opp],Home:home,Minutes:g.Minutes,Points:g.Pts,Rebounds:g.Reb,Assists:g.Ast,Threes:g.Fg3m})
  players[g.PlayerID]=p
  if g.Date>out.Through{out.Through=g.Date}
 }
 for _,p:=range players{out.Players=append(out.Players,p)}
 sort.Slice(out.Players,func(i,j int)bool{return out.Players[i].ID<out.Players[j].ID})
 if len(out.Players)==0{return nil};return out
}
func loadPlayerResearch(dir,date string)(*PlayerResearch,error){
 roster,e:=readResearchRoster(dir);if e!=nil{return nil,e}
 season:=data.SeasonOf(date);if season<=0{return nil,nil}
 rows,e:=data.LoadStatsFile(filepath.Join(dir,fmt.Sprintf("stats_%d.jsonl",season)))
 if os.IsNotExist(e){return buildPlayerResearch(roster,nil,date),nil};if e!=nil{return nil,e}
 return buildPlayerResearch(roster,rows,date),nil
}
