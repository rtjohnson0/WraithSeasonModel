package v3
import("fmt";"os";"path/filepath";"encoding/json";"time";"sort")
// MergeLiveGames replaces complete explicitly named game partitions only.
// Untouched pregame games retain their original capture for research only when expired.
// No capture timestamp is rewritten and no historical ledger is touched.
func MergeLiveGames(dir,date string,gameIDs []int,rows []Forecast,at time.Time)error{
 ids:=map[int]bool{};for _,id:=range gameIDs{if id<=0||ids[id]{return fmt.Errorf("invalid game scope")};ids[id]=true}
 if len(ids)==0{return fmt.Errorf("empty game scope")}
 for _,f:=range rows{if !ids[f.GameID]||f.Date!=date||!Valid(f){return fmt.Errorf("forecast outside validated scope")}}
 raw,e:=os.ReadFile(filepath.Join(dir,LiveBoardFile));if e!=nil&&!os.IsNotExist(e){return e}
 var old LiveBoard
 if e==nil{if e=json.Unmarshal(raw,&old);e!=nil{return e}}
 if old.Date==date{
  stamp,e:=time.Parse(time.RFC3339Nano,old.At);if e!=nil||stamp.After(at){return fmt.Errorf("invalid or newer live slate")}
  for _,f:=range old.Rows{
   if ids[f.GameID]||f.Date!=date||!Valid(f){continue}
   tip,err:=time.Parse(time.RFC3339Nano,f.Tip);if err==nil&&at.Before(tip){rows=append(rows,f)}
  }
 }
 sort.Slice(rows,func(i,j int)bool{return key(rows[i])<key(rows[j])})
 return SaveLiveBoard(dir,date,rows,at)
}
func liveQuoteFresh(f Forecast,at time.Time)bool{
 q,e:=time.Parse(time.RFC3339Nano,f.QuoteAt);u,z:=time.Parse(time.RFC3339Nano,f.SourceUpdatedAt);tip,t:=time.Parse(time.RFC3339Nano,f.Tip)
 return e==nil&&z==nil&&t==nil&&!q.After(at)&&!u.After(at)&&at.Before(tip)&&at.Sub(q)<=30*time.Minute&&at.Sub(u)<=6*time.Hour
}
