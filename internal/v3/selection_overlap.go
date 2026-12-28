package v3

import (
 "sort"
 "propsmodel/internal/data"
)

// Related markets remain tracked, but only a non-overlapping set is featured
// as main. This is exposure control, not a change to the marginal probability.
type SelectionOverlap struct {
 PrimaryStat string `json:"primaryStat"`
 PrimarySide string `json:"primarySide"`
 Reason string `json:"reason"`
}
func marketComponents(s data.Stat) map[data.Stat]bool {
 out:=map[data.Stat]bool{}
 if s.IsCombo(){for _,p:=range s.Parts(){out[p]=true}}else{out[s]=true}
 // Made threes contribute directly to points.
 if s==data.Threes{out[data.Points]=true}
 return out
}
func marketsOverlap(a,b data.Stat)bool{
 x,y:=marketComponents(a),marketComponents(b)
 for k:=range x{if y[k]{return true}}
 return false
}
func diversifyMain(rows []Forecast){
 indices:=[]int{}
 for i:=range rows{
  f:=&rows[i]
  if f.Next!=nil&&f.Next.SelectionEvidence!=nil{
   f.Next.SelectionEvidence.Overlap=nil
   if f.Tier=="PAPER"{indices=append(indices,i)}
  }
 }
 // Favor the strongest conservative margin, not simply the most optimistic probability.
 sort.SliceStable(indices,func(i,j int)bool{
  a,b:=rows[indices[i]],rows[indices[j]]
  x,y:=shortlistMargin(a),shortlistMargin(b)
  if x == -2 && y == -2 {
   // Older captures have no saved break-even price.
   x,y=a.Next.SelectionEvidence.Edge,b.Next.SelectionEvidence.Edge
  }
  if finite(x)&&finite(y)&&x!=y{return x>y}
  if ModelScore(a)!=ModelScore(b){return ModelScore(a)>ModelScore(b)}
  return key(a)<key(b)
 })
 selected:=map[[2]int][]int{}
 for _,i:=range indices{
  f:=&rows[i];k:=[2]int{f.GameID,f.PlayerID}
  for _,j:=range selected[k]{
   p:=&rows[j]
   if marketsOverlap(data.Stat(f.Stat),data.Stat(p.Stat)){
    f.Tier="LEAN"
    f.Next.SelectionEvidence.Overlap=&SelectionOverlap{PrimaryStat:p.Stat,PrimarySide:p.Side,Reason:"Related alternative: shares a statistical component with a higher downside-adjusted main forecast"}
    break
   }
  }
  if f.Tier=="PAPER"{selected[k]=append(selected[k],i)}
 }
}
