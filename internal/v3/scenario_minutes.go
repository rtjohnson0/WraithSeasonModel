package v3

import (
 "math"
 "sort"
 "propsmodel/internal/data"
)

// Condition the historical regulation workload distribution on the
// pregame blowout probability. This is not a prediction of the actual
// final score. Overtime exposure is deliberately not fabricated or added
// to the 240-minute regulation budget.
func scriptMinuteQuantiles(hist []data.PlayerGame, wideProbability float64, nodes int)([]float64,bool){
 if !finite(wideProbability)||wideProbability<0||wideProbability>1||nodes<1{return nil,false}
 type sample struct{minutes,weight float64;wide bool}
 rows:=[]sample{}
 closeN,wideN:=0,0
 for _,g:=range hist{
  if !g.SourceFinal||!g.BoxScoreComplete||g.FinalHomeScore<=0||g.FinalAwayScore<=0||!finite(g.Minutes)||g.Minutes<=0||g.Minutes>48{continue}
  wide:=math.Abs(g.FinalHomeScore-g.FinalAwayScore)>=15
  if wide{wideN++}else{closeN++}
  rows=append(rows,sample{minutes:g.Minutes,wide:wide})
 }
 if closeN<5||wideN<3{return nil,false}
 for i:=range rows{if rows[i].wide{rows[i].weight=wideProbability/float64(wideN)}else{rows[i].weight=(1-wideProbability)/float64(closeN)}}
 sort.SliceStable(rows,func(i,j int)bool{return rows[i].minutes<rows[j].minutes})
 result:=make([]float64,nodes)
 for i:=range result{
  target:=(float64(i)+.5)/float64(nodes)
  sum:=0.
  result[i]=rows[len(rows)-1].minutes
  for _,r:=range rows{sum+=r.weight;if sum>=target{result[i]=r.minutes;break}}
 }
 return result,true
}
