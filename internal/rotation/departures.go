package rotation

import "math"

// redistributeDeparted preserves each observed holder's workload, then assigns
// vacated minutes by similar position and recent role. Unknown positions use
// equal compatibility, not invented positional data. The allocator's later
// bounded normalize enforces the regulation total, including concurrent outs.
func redistributeDeparted(base map[int]float64, positions map[int]string, departed map[string]float64) map[int]float64 {
 result:=map[int]float64{}
 for id,m:=range base{result[id]=m}
 for role,vacated:=range departed{
  if vacated<=0{continue}
  weights:=map[int]float64{}
  total:=0.
  for id,m:=range base{
   if m<=0 || m>=48 {continue}
   own:=positions[id]
   similarity:=.2
   if own==""||role==""{similarity=.5}else if own==role{similarity=1}else if (own=="C"||own=="B")&&(role=="C"||role=="B"){similarity=.8}else if (own=="W"||own=="F")&&(role=="W"||role=="F"){similarity=.8}
   weights[id]=math.Sqrt(m)*similarity
   total+=weights[id]
  }
  if total<=0{continue}
  for id,w:=range weights{result[id]=math.Min(48,result[id]+vacated*w/total)}
 }
 if normalized,ok:=normalize(result);ok{return normalized}
 return base
}
