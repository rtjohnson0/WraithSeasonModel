package v3

import (
 "path/filepath"
 "propsmodel/internal/data"
 "propsmodel/internal/sgo"
 "sort"
 "strings"
 "time"
 "unicode"
)

type ClosingCoverage struct {
 Scope string `json:"scope"`
 Forecasts int `json:"forecasts"`
 Eligible int `json:"sgoEligible"`
 Paired int `json:"paired"`
 Changed int `json:"changedHandicap"`
 Missing int `json:"missingOrAmbiguous"`
 Positive int `json:"positive"`
 Mean *float64 `json:"meanImpliedProbabilityChange,omitempty"`
 sum float64
}
type closingRow struct{
 sgo.SnapshotRow
 at,tip time.Time
}
type closingIndex map[string][]closingRow
func closingKey(name,book,stat string)string{
 n:=strings.Join(strings.Fields(strings.Map(func(r rune)rune{if unicode.IsLetter(r)||unicode.IsDigit(r){return unicode.ToLower(r)};return ' '},name))," ")
 return n+"/"+strings.ToLower(strings.TrimSpace(book))+"/"+stat
}
func impliedClose(odds int)float64{
 if odds>=100{return 100/(100+float64(odds))}
 if odds<=-100{return -float64(odds)/(100-float64(odds))}
 return 0
}
func buildClosingIndex(rows []sgo.SnapshotRow)closingIndex{
 out:=closingIndex{}
 for _,r:=range rows{
  at,ea:=time.Parse(time.RFC3339Nano,r.CapturedAt)
  tip,et:=time.Parse(time.RFC3339Nano,r.EventStart)
  o,eo:=time.Parse(time.RFC3339Nano,r.OverUpdatedAt)
  u,eu:=time.Parse(time.RFC3339Nano,r.UnderUpdatedAt)
  if ea!=nil||et!=nil||eo!=nil||eu!=nil||!at.Before(tip)||o.After(at)||u.After(at)||!r.PairVerified||r.Period!="game"||r.EventID==""||r.PlayerKey==""||r.Name==""||r.Book==""||!finite(r.Line)||r.Line<0||r.Line!=r.UnderLine||impliedClose(r.OverOdds)==0||impliedClose(r.UnderOdds)==0{continue}
  k:=closingKey(r.Name,r.Book,string(r.Stat))
  out[k]=append(out[k],closingRow{r,at,tip})
 }
 return out
}
func closeSide(q closingRow,side string)int{if side=="OVER"{return q.OverOdds};return q.UnderOdds}
func closingMatch(f Forecast,index closingIndex)(float64,string){
 if !strings.HasPrefix(strings.ToLower(f.Book),"sgo/"){return 0,"unsupported"}
 logged,el:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 tip,et:=time.Parse(time.RFC3339Nano,f.Tip)
 quote,eq:=time.Parse(time.RFC3339Nano,f.QuoteAt)
 if el!=nil||et!=nil||eq!=nil||!logged.Before(tip)||quote.After(logged){return 0,"missing"}
 rows:=index[closingKey(f.Player,f.Book[4:],f.Stat)]
 identity:=""
 for _,q:=range rows{
  if !q.at.Equal(quote)||!q.tip.Equal(tip)||q.Line!=f.Line||closeSide(q,f.Side)!=f.Odds{continue}
  id:=q.EventID+"/"+q.PlayerKey
  if identity!=""&&identity!=id{return 0,"missing"}
  identity=id
 }
 if identity==""{return 0,"missing"}
 var best *closingRow
 ambiguous:=false
 for _,q:=range rows{
  if q.EventID+"/"+q.PlayerKey!=identity||!q.tip.Equal(tip)||!q.at.After(logged)||!q.at.Before(tip)||tip.Sub(q.at)>45*time.Minute{continue}
  o,_:=time.Parse(time.RFC3339Nano,q.OverUpdatedAt)
  u,_:=time.Parse(time.RFC3339Nano,q.UnderUpdatedAt)
  if q.at.Sub(o)>15*time.Minute||q.at.Sub(u)>15*time.Minute{continue}
  if best==nil||q.at.After(best.at){copy:=q;best=&copy;ambiguous=false
  }else if q.at.Equal(best.at)&&(q.Line!=best.Line||q.OverOdds!=best.OverOdds||q.UnderOdds!=best.UnderOdds){ambiguous=true}
 }
 if best==nil||ambiguous{return 0,"missing"}
 if best.Line!=f.Line{return 0,"changed"}
 return impliedClose(closeSide(*best,f.Side))-impliedClose(f.Odds),"paired"
}

// ClosingAudit reads only immutable validated forecasts and saved pretip
// snapshots. All cohorts remain separate; no forecast or result is changed.
func ClosingAudit(dir string,at time.Time)([]ClosingCoverage,error){
 groups:=map[string]*ClosingCoverage{}
 indexes:=map[string]closingIndex{}
 for _,file:=range []string{LogFile,JointLogFile,ProductionLogFile}{
  rows,err:=Read[Forecast](filepath.Join(dir,file));if err!=nil{return nil,err}
  sort.SliceStable(rows,func(i,j int)bool{return rows[i].LoggedAt<rows[j].LoggedAt})
  seen:=map[string]bool{}
  for _,f:=range rows{
   tip,e:=time.Parse(time.RFC3339Nano,f.Tip)
   if e!=nil||tip.After(at)||seen[key(f)]||!Valid(f){continue}
   seen[key(f)]=true
   category:="props";if data.Stat(f.Stat).IsCombo(){category="combos"}
   scopes:=[]string{file+"/"+category+"/all",file+"/"+category+"/"+f.Stat}
   if f.ShortlistRank>0{scopes=append(scopes,file+"/"+category+"/first-shortlist")}
   delta,status:=0.,"unsupported"
   if strings.HasPrefix(strings.ToLower(f.Book),"sgo/"){
    if _,ok:=indexes[f.Date];!ok{
     snapshots,err:=Read[sgo.SnapshotRow](filepath.Join(dir,"snapshots","sgo_"+f.Date+".jsonl"));if err!=nil{return nil,err}
     indexes[f.Date]=buildClosingIndex(snapshots)
    }
    delta,status=closingMatch(f,indexes[f.Date])
   }
   for _,scope:=range scopes{
    g:=groups[scope];if g==nil{g=&ClosingCoverage{Scope:scope};groups[scope]=g}
    g.Forecasts++
    if status=="unsupported"{continue};g.Eligible++
    switch status{case "paired":g.Paired++;g.sum+=delta;if delta>0{g.Positive++};case "changed":g.Changed++;default:g.Missing++}
   }
  }
 }
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys)
 out:=[]ClosingCoverage{};for _,k:=range keys{g:=groups[k];if g.Paired>0{v:=g.sum/float64(g.Paired);g.Mean=&v};out=append(out,*g)}
 return out,nil
}
