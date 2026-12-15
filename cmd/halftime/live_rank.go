package main
import("sort";"time";"math")
type liveRankRow struct{Key string;CapturedAt,QuoteAt string;Over,Under,Push,MarketOver float64}
func rankLiveResearch(rows []liveRankRow,now time.Time)[]liveRankRow{
 out:=[]liveRankRow{};seen:=map[string]bool{}
 for _,r:=range rows{a,e:=time.Parse(time.RFC3339Nano,r.CapturedAt);q,z:=time.Parse(time.RFC3339Nano,r.QuoteAt);if e!=nil||z!=nil||q.After(a)||a.After(now)||now.Sub(q)>3*time.Minute||now.Sub(a)>3*time.Minute||r.Key==""||seen[r.Key]||!researchFinite(r.Over)||!researchFinite(r.Under)||!researchFinite(r.Push)||!researchFinite(r.MarketOver)||r.Over<0||r.Under<0||r.Push<0||math.Abs(r.Over+r.Under+r.Push-1)>1e-8||r.Over+r.Under<=0||r.MarketOver<=0||r.MarketOver>=1{continue};seen[r.Key]=true;out=append(out,r)}
 sort.SliceStable(out,func(i,j int)bool{a,b:=out[i],out[j];x:=math.Abs(a.Over/(a.Over+a.Under)-a.MarketOver);y:=math.Abs(b.Over/(b.Over+b.Under)-b.MarketOver);if x==y{return a.Key<b.Key};return x>y});if len(out)>15{out=out[:15]};return out
}
