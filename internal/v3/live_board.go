package v3
import("encoding/json";"os";"path/filepath";"sort";"time";"fmt";"propsmodel/internal/data")
const LiveBoardFile="v3_live_board.json"
type LiveBoard struct{ Date string `json:"date"`; At string `json:"at"`; Rows []Forecast `json:"rows"` }
// Replace only the ephemeral slate; never modify the settlement ledger.
func SaveLiveBoard(dir,date string,rows []Forecast,at time.Time)error{
 b:=LiveBoard{Date:date,At:at.UTC().Format(time.RFC3339Nano),Rows:[]Forecast{}}
 seen:=map[string]bool{}
 for _,f:=range rows{
  if f.Date!=date||!Valid(f){return fmt.Errorf("invalid live forecast")}
  logged,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);tip,et:=time.Parse(time.RFC3339Nano,f.Tip)
  if e!=nil||et!=nil||logged.After(at)||!at.Before(tip){continue}
  if seen[key(f)]{return fmt.Errorf("duplicate live forecast")};seen[key(f)]=true
  b.Rows=append(b.Rows,f)
 }
 sort.Slice(b.Rows,func(i,j int)bool{return key(b.Rows[i])<key(b.Rows[j])})
 raw,e:=json.Marshal(b);if e!=nil{return e}
 file,e:=os.CreateTemp(dir,".v3-live-*");if e!=nil{return e};defer os.Remove(file.Name())
 if _,e=file.Write(raw);e!=nil{file.Close();return e};if e=file.Close();e!=nil{return e}
 return os.Rename(file.Name(),filepath.Join(dir,LiveBoardFile))
}
func livePublicRows(dir,date string,now time.Time)([]PublicPick,[]PublicPick,string,bool){
 p,c,_,_,at,ok:=livePublicRowsWithSaved(dir,date,now)
 return p,c,at,ok
}
// Expired quotes remain research only; they never enter the current selection arrays.
func livePublicRowsWithSaved(dir,date string,now time.Time)([]PublicPick,[]PublicPick,[]PublicPick,[]PublicPick,string,bool){
 raw,e:=os.ReadFile(filepath.Join(dir,LiveBoardFile));if e!=nil{return nil,nil,nil,nil,"",false}
 var b LiveBoard;if json.Unmarshal(raw,&b)!=nil||b.Date!=date||b.Rows==nil{return nil,nil,nil,nil,"",false}
 at,e:=time.Parse(time.RFC3339Nano,b.At);if e!=nil||at.After(now){return nil,nil,nil,nil,"",false}
 props,combos,savedProps,savedCombos:=[]PublicPick{},[]PublicPick{},[]PublicPick{},[]PublicPick{};seen:=map[string]bool{}
 for _,f:=range b.Rows{
  tip,et:=time.Parse(time.RFC3339Nano,f.Tip);logged,el:=time.Parse(time.RFC3339Nano,f.LoggedAt)
  if f.Date!=date||!Valid(f)||et!=nil||el!=nil||logged.After(at)||!at.Before(tip)||seen[key(f)]{return nil,nil,nil,nil,"",false}
  seen[key(f)]=true
  if !now.Before(tip){continue}
  if !liveQuoteFresh(f,now){
   // Valid guarantees quote freshness at its own original logged time.
   // Do not use the latest partition timestamp to re-age an older capture.
   p:=PublicPick{Entry:f.Entry,MarketOver:f.MarketOver,Blend:f.Blend,Variants:f.Variants,Result:"PENDING",Reason:"Saved pregame forecast; expired quote, research only"}
   if data.Stat(f.Stat).IsCombo(){savedCombos=append(savedCombos,p)}else{savedProps=append(savedProps,p)}
   continue
  }
  p:=PublicPick{MarketOver:f.MarketOver,Blend:f.Blend,Next:f.Next,Selection:f.Selection,Upgrade:f.Upgrade,Analysis:AnalysisFor(f),Entry:f.Entry,Result:"PENDING",Reason:"Latest pregame refresh; not the frozen record",Variants:f.Variants,MatchupGames:f.Context.MatchupGames,TrainingN:f.TrainingN}
  if f.Next!=nil{p.Revision=f.Next.Policy;if f.Next.Production!=nil{p.Revision=f.Next.Production.Revision}}
  for k,c:=range f.Context.Counts{p.OpportunityGames[k]=c.Games}
  if data.Stat(f.Stat).IsCombo(){combos=append(combos,p)}else{props=append(props,p)}
 }
 return props,combos,savedProps,savedCombos,b.At,true
}
