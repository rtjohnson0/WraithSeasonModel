package main
import("math";"sort";"time";"propsmodel/internal/settlement")
type marginReceipt struct{Policy string;HomeID,AwayID,PlayerTeam int;HomeScore,AwayScore,TeamMargin,RemainingMinutes,Mean float64}
type marginScore struct{Scope string `json:"scope"`;Captured int `json:"captured"`;N int `json:"resolved"`;Pending int `json:"pending"`;Dates int `json:"dates"`;BaseMAE float64 `json:"baseMAE"`;CandidateMAE float64 `json:"candidateMAE"`;BaseMinutesMAE float64 `json:"baseMinutesMAE"`;CandidateMinutesMAE float64 `json:"candidateMinutesMAE"`;days map[string]bool}
func validMargin(v row)bool{
 r:=v.Margin;if r==nil||r.Policy!="halftime-score-margin-workload-v1"||r.HomeID<=0||r.AwayID<=0||r.HomeID==r.AwayID||(r.PlayerTeam!=r.HomeID&&r.PlayerTeam!=r.AwayID){return false}
 for _,x:=range []float64{r.HomeScore,r.AwayScore}{if !finite(x)||x<0||x>150||x!=math.Trunc(x){return false}}
 if r.HomeScore+r.AwayScore==0||v.Question.ProjMin<=0{return false}
 margin:=r.HomeScore-r.AwayScore;if r.PlayerTeam==r.AwayID{margin=-margin}
 shift:=0.;if math.Abs(margin)>=15{d:=math.Min(2,(math.Abs(margin)-12)/8);if v.Question.ProjMin>=30{shift=-d}else if v.Question.ProjMin<=20{shift=d*.5}}
 m:=math.Max(0,math.Min(24,v.RemainingMinutes+shift))
 rate:=(v.FirstHalfTotal+24*v.Question.ProjMean/v.Question.ProjMin)/(v.FirstHalfMinutes+24)
 eq:=func(a,b float64)bool{return finite(a)&&finite(b)&&math.Abs(a-b)<1e-8}
 return eq(margin,r.TeamMargin)&&eq(m,r.RemainingMinutes)&&eq(v.FirstHalfTotal+m*rate,r.Mean)
}
func gradeMargins(rows []row,ix *settlement.Index,now time.Time)[]marginScore{
 groups:=map[string]*marginScore{}
 for _,v:=range rows{if !validMargin(v){continue};r:=v.Margin;p:=v.Question;g:=ix.Grade(p,0);m,ok:=ix.VerifiedMinutes(p);at,_:=time.Parse(time.RFC3339Nano,v.CapturedAt);final,e:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
 band:="close";if math.Abs(r.TeamMargin)>=15{band="15+"}
 for _,scope:=range []string{"all",p.Stat,"margin/"+band}{s:=groups[scope];if s==nil{s=&marginScore{Scope:scope,days:map[string]bool{}};groups[scope]=s};s.Captured++
 if !g.Verified()||e!=nil||!final.After(at)||final.After(now)||!ok||!finite(m)||m<v.FirstHalfMinutes||m>70||!finite(g.Actual)||g.Actual<v.FirstHalfTotal{s.Pending++;continue}
 s.N++;s.days[p.Date]=true;s.BaseMAE+=math.Abs(g.Actual-v.AdaptiveMean);s.CandidateMAE+=math.Abs(g.Actual-r.Mean);s.BaseMinutesMAE+=math.Abs(m-v.FirstHalfMinutes-v.RemainingMinutes);s.CandidateMinutesMAE+=math.Abs(m-v.FirstHalfMinutes-r.RemainingMinutes)
 }}
 names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names);out:=[]marginScore{};for _,k:=range names{s:=groups[k];s.Dates=len(s.days);if s.N>0{n:=float64(s.N);s.BaseMAE/=n;s.CandidateMAE/=n;s.BaseMinutesMAE/=n;s.CandidateMinutesMAE/=n};out=append(out,*s)};return out
}
