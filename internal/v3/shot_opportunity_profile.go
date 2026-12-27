package v3

import (
 "math"
 "sort"
 "time"
 "propsmodel/internal/data"
)

// ShotOpportunityProfile separates opportunity volume from conversion.
// It is descriptive, not an assumed independent-binomial scoring model.
type ShotOpportunityProfile struct {
 ExpectedAttempts float64 `json:"expectedThreeAttempts"`
 AttemptSD float64 `json:"threeAttemptSD"`
 ConversionSE float64 `json:"threeConversionSE,omitempty"`
 Games int `json:"games"`
 Minutes float64 `json:"minutes"`
 FGAPerMinute float64 `json:"fgaPerMinute"`
 ThreeAPerMinute float64 `json:"threeAPerMinute"`
 FTAPerMinute float64 `json:"ftaPerMinute"`
 FGPercent float64 `json:"fgPercent"`
 ThreePercent float64 `json:"threePercent"`
 ThreeAttemptsVariance float64 `json:"threeAttemptsVariance"`
 PointsRateVariance float64 `json:"pointsRateVariance"`
 ThreeConversionKnown bool `json:"threeConversionKnown"`
}
func shotOpportunityProfile(hist []data.PlayerGame,pid,team int,date string,at time.Time,minutes float64)*ShotOpportunityProfile{
 if pid<=0||team<=0||!finite(minutes)||minutes<8||minutes>48{return nil}
 ordered:=append([]data.PlayerGame(nil),hist...)
 sort.SliceStable(ordered,func(i,j int)bool{if ordered[i].Date!=ordered[j].Date{return ordered[i].Date>ordered[j].Date};return ordered[i].GameID>ordered[j].GameID})
 out:=&ShotOpportunityProfile{};seen:=map[int]bool{}
 exposure,fga,fgm,threea,threem,fta,weight:=0.,0.,0.,0.,0.,0.,0.
 a1,a2,p1,p2:=0.,0.,0.,0.
 for _,r:=range ordered{
  age:=data.DayNumber(date)-data.DayNumber(r.Date)
  stamp,err:=time.Parse(time.RFC3339Nano,r.SourceFetchedAt)
  if age<1||age>120||err!=nil||!stamp.Before(at)||r.PlayerID!=pid||r.TeamID!=team||r.GameID<=0||seen[r.GameID]||!r.SourceFinal||!r.BoxScoreComplete||!r.AnalyticsReady||!r.ShootingComplete||!r.ShootingMakesComplete||!finite(r.Minutes)||r.Minutes<8||r.Minutes>48||math.Abs(r.Minutes-minutes)>6{continue}
  valid:=true;for _,v:=range []float64{r.Fga,r.Fgm,r.Fg3a,r.Fg3m,r.Fta,r.Pts}{if !finite(v)||v<0{valid=false}}
  if !valid||r.Fgm>r.Fga||r.Fg3a>r.Fga||r.Fg3m>r.Fg3a||r.Fg3m>r.Fgm{continue}
  seen[r.GameID]=true;w:=math.Exp(-float64(age)/60)
  out.Games++;out.Minutes+=r.Minutes;exposure+=w*r.Minutes;weight+=w
  fga+=w*r.Fga;fgm+=w*r.Fgm;threea+=w*r.Fg3a;threem+=w*r.Fg3m;fta+=w*r.Fta
  a,p:=r.Fg3a/r.Minutes,r.Pts/r.Minutes
  a1+=w*a;a2+=w*a*a;p1+=w*p;p2+=w*p*p
  if out.Games>=25{break}
 }
 if out.Games<8||exposure<100||weight<4||fga<30{return nil}
 out.FGAPerMinute=fga/exposure;out.ThreeAPerMinute=threea/exposure;out.FTAPerMinute=fta/exposure;out.FGPercent=fgm/fga
 if threea>=15{out.ThreePercent=threem/threea;out.ThreeConversionKnown=true}
 out.ThreeAttemptsVariance=math.Max(0,a2/weight-math.Pow(a1/weight,2))
 out.PointsRateVariance=math.Max(0,p2/weight-math.Pow(p1/weight,2))
 // Descriptive dispersion across comparable games, not a forecast interval.
 out.ExpectedAttempts=minutes*out.ThreeAPerMinute
 out.AttemptSD=minutes*math.Sqrt(out.ThreeAttemptsVariance)
 if out.ThreeConversionKnown{
  // Jeffreys smoothing keeps uncertainty nonzero for perfect/empty shooting.
  a,b:=threem+.5,threea-threem+.5
  out.ConversionSE=math.Sqrt(a*b/((a+b)*(a+b)*(a+b+1)))
 }
 return out
}
