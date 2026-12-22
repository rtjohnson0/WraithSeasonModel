package v3
import("propsmodel/internal/data";"propsmodel/internal/predictor")
func lineupContextTrial(f Forecast,p predictor.Pred)(ContextTrial,bool){
 if f.Next==nil||f.Next.SimilarLineup==nil||data.Stat(f.Stat).IsCombo(){return ContextTrial{},false}
 k:=data.StatIndex(data.Stat(f.Stat));if k<0||k>=data.NStats{return ContextTrial{},false}
 h:=f.Next.SimilarLineup
 if h.Games<5||h.EffectiveGames<2||h.Similarity<.65||!finite(h.Rates[k])||h.Rates[k]<0||p.Rate[k]<=0{return ContextTrial{},false}
 factor:=clamp(1+.20*(h.Rates[k]/p.Rate[k]-1),.94,1.06)
 return contextTrial(f,p,p.Rate[k]*factor,p.Alpha[k])
}
func opponentContextTrial(f Forecast,p predictor.Pred)(ContextTrial,bool){
 if f.Next==nil||f.Next.SimilarOpponents==nil||data.Stat(f.Stat).IsCombo(){return ContextTrial{},false}
 k:=data.StatIndex(data.Stat(f.Stat));if k<0||k>=data.NStats{return ContextTrial{},false}
 h:=f.Next.SimilarOpponents
 if h.Games<5||h.Minutes<60||len(h.Opponents)==0||!finite(h.Rates[k])||h.Rates[k]<0||p.Rate[k]<=0{return ContextTrial{},false}
 if f.Next.HeadToHead!=nil&&f.Next.HeadToHead.Matches[k]>=3{return ContextTrial{},false}
 factor:=clamp(1+.15*(h.Rates[k]/p.Rate[k]-1),.95,1.05)
 return contextTrial(f,p,p.Rate[k]*factor,p.Alpha[k])
}

// Compare role-matched opponents against the player's own other-opponent
// rates, not a projection which already contains matchup adjustments.
func opponentRelativeTrial(f Forecast,p predictor.Pred)(ContextTrial,bool){
 if f.Next==nil||f.Next.SimilarOpponents==nil||data.Stat(f.Stat).IsCombo(){return ContextTrial{},false}
 k:=data.StatIndex(data.Stat(f.Stat));if k<0||k>=data.NStats{return ContextTrial{},false}
 h:=f.Next.SimilarOpponents
 if h.Games<5||h.Minutes<60||h.BaselineGames<8||h.BaselineMinutes<120||!finite(h.BaselineRates[k])||h.BaselineRates[k]<=0||!finite(h.Rates[k])||h.Rates[k]<0||p.Rate[k]<=0{return ContextTrial{},false}
 if f.Next.HeadToHead!=nil&&f.Next.HeadToHead.Matches[k]>=3{return ContextTrial{},false}
 factor:=clamp(1+.15*(h.Rates[k]/h.BaselineRates[k]-1),.97,1.03)
 return contextTrial(f,p,p.Rate[k]*factor,p.Alpha[k])
}
