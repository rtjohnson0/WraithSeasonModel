package v3
import("os";"path/filepath";"time";"fmt")
type ResidualUpgradeReceipt struct {
 Date string `json:"date"`
 AsOf string `json:"asOf"`
 Revision string `json:"revision"`
 TrainedThrough string `json:"trainedThrough"`
 PlayerCohorts int `json:"playerCohorts"`
 UsageCohorts int `json:"usageCohorts"`
 MinuteCohorts int `json:"minuteCohorts"`
 MinuteGate ResidualMinutesGate `json:"minuteGate"`
 MinuteActive bool `json:"minuteActive"`
 TrialGates map[string]ContextGate `json:"trialGates"`
 ActiveTrials []string `json:"activeTrials"`
}
func writeResidualUpgradeReceipt(dir,date string,at time.Time,rev string,fit residualContextFit,minute ResidualMinutesGate,gates map[string]ContextGate)error{
 r:=ResidualUpgradeReceipt{Date:date,AsOf:at.UTC().Format(time.RFC3339Nano),Revision:rev,TrainedThrough:fit.Through,PlayerCohorts:len(fit.Player),UsageCohorts:len(fit.Usage),MinuteCohorts:len(fit.Minutes),MinuteGate:minute,MinuteActive:minute.active(date),TrialGates:map[string]ContextGate{},ActiveTrials:[]string{}}
 for _,stat:=range []string{"points","rebounds","assists","threes"}{for _,method:=range []string{"player-residual","usage-residual","script-mixture-v2"}{id:=stat+"/"+method;g:=gates[id];r.TrialGates[id]=g;if g.Active(date){r.ActiveTrials=append(r.ActiveTrials,id)}}}
 folder:=filepath.Join(dir,"..","run_evidence","context-gates");if err:=os.MkdirAll(folder,0755);err!=nil{return err}
 fmt.Printf("Residual upgrade gates: player=%d usage=%d minutes=%d; minute active=%t (%d rows/%d days); active rate trials=%v\n",r.PlayerCohorts,r.UsageCohorts,r.MinuteCohorts,r.MinuteActive,minute.N,minute.Days,r.ActiveTrials)
 return atomicJSON(filepath.Join(folder,"residual-upgrades.json"),r)
}
