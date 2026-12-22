package v3
import("testing";"math";"propsmodel/internal/data";"propsmodel/internal/rotation")
func TestResidualContextRoleAndUsageContrast(t *testing.T){
 f:=fixture(t,data.Points,17.5);f.Next=&NextEvidence{Team:TeamBudget{Team:1,Available:true,Players:[]BudgetPlayer{{PlayerID:1,Minutes:30},{PlayerID:8,Minutes:24}}}}
 f.Source=&SourceDetails{CapturedAt:f.LoggedAt,Lineup:&LineupDetails{}}
 p:=f.Distributions["full"];role,ok:=residualRole(f,p);if !ok{t.Fatal("role missing")}
 m:=residualContextFit{Through:"2026-12-09",Player:map[residualKey]residualMoment{},Usage:map[usageKey]residualMoment{},Minutes:map[residualMinuteKey]residualMinuteMoment{}}
 m.Player[role]=residualMoment{N:12,Sum:2.4};m.Minutes[residualMinuteKey{1,1,role.Band}]=residualMinuteMoment{N:12,Sum:60}
 m.Usage[usageKey{role,8,true}]=residualMoment{N:12,Sum:3.6}
 m.Usage[usageKey{role,8,false}]=residualMoment{N:12,Sum:-1.2}
 e:=m.evidence(f,p);if e==nil||e.PlayerFactor<=1||e.UsageFactor>=1||e.UsagePairs!=1||e.SuggestedMinutes<=30||e.SuggestedMinutes>33{t.Fatal(e)}
 f.Next.ResidualContext=e
 tr,ok:=residualContextTrial(f,p,true);if !ok||tr.Rate>=p.Rate[0]{t.Fatal(tr,ok)}
 f.Source.Lineup.OwnReplacements=[]rotation.Replacement{{PlayerID:8,Baseline:24,Projected:0}}
 f.Source.Lineup.ConfirmedOut=[]rotation.Status{{PlayerID:8,Status:"out",At:f.LoggedAt}}
 f.Next.Team.Players[1].Minutes=0
 e=m.evidence(f,p);if e==nil||e.UsageFactor<=1{t.Fatal("confirmed absence should move opposite the projected-present state",e)}
 f.Next.Team.Team=2;if m.evidence(f,p)!=nil{t.Fatal("prior-team residual applied")}
 f.Next.Team.Team=1;m.Through=f.Date;if m.evidence(f,p)!=nil{t.Fatal("same-date training applied")}
}
func TestResidualMinuteDedupAndClamp(t *testing.T){
 m:=residualMinuteMoment{}.add("2026-12-01",30).add("2026-12-01",-5)
 if m.N!=1||m.Sum!=12{t.Fatal(m)}
}
func TestScriptMixtureUsesWorkloadWithoutChangingTeamMinutes(t *testing.T){
 f:=fixture(t,data.Points,17.5);p:=f.Distributions["full"];f.Next=&NextEvidence{GameScript:&ScriptEvidence{Games:60,Dates:8}}
 for i:=range f.Next.GameScript.Nodes{m:=30.;if i<3{m=35}else{m=25};f.Next.GameScript.Nodes[i]=ScriptNode{Weight:1./6,Minutes:m,Factor:1}}
 tr,ok:=scriptMixtureTrial(f,p);if !ok||math.Abs(tr.Rate-p.Rate[0])>1e-8||tr.Alpha<=p.Alpha[0]||p.Minutes!=30{t.Fatal(tr,ok)}
 f.Next.GameScript.Nodes[0].Weight+=.1;if _,ok:=scriptMixtureTrial(f,p);ok{t.Fatal("bad scenario mass accepted")}
}

func TestResidualMinutesConserveAndWaitForValidatedGate(t *testing.T){
 b:=TeamBudget{Team:1,Available:true,Minutes:240,Players:[]BudgetPlayer{}}
 for i:=1;i<=8;i++{b.Players=append(b.Players,BudgetPlayer{PlayerID:i,Minutes:30,FGA:10,FgaKnown:true})}
 fit:=residualContextFit{Through:"2026-12-09",Minutes:map[residualMinuteKey]residualMinuteMoment{{1,1,"26-32"}:{N:12,Sum:60},{1,2,"26-32"}:{N:12,Sum:-60}}}
 date:="2026-12-10";shadow:=residualMinuteBudget(b,fit,ResidualMinutesGate{},date)
 if len(shadow.ResidualMinuteTrials)!=2||shadow.ResidualMinutesApplied||shadow.Players[0].Minutes!=30||!validResidualMinuteBudget(shadow){t.Fatal(shadow)}
 gate:=ResidualMinutesGate{N:150,Days:7,WinningDays:4,BaseMAE:5,TestMAE:4.8,BaseMSE:30,TestMSE:28,Through:"2026-12-09"}
 active:=residualMinuteBudget(b,fit,gate,date);if !active.ResidualMinutesApplied||active.Players[0].Minutes!=32.5||active.Players[1].Minutes!=27.5||!validResidualMinuteBudget(active)||b.Players[0].Minutes!=30{t.Fatal(active)}
 active.ResidualMinuteTrials[0].Candidate++;if validResidualMinuteBudget(active){t.Fatal("tampered transfer accepted")}
}
