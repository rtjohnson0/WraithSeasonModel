package v3

import (
	"fmt"
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/picklog"
	"testing"
	"time"
)

func TestPersistentRoleShadowFrozenAndBounded(t *testing.T){
	f:=fixture(t,data.Points,17.5)
	at,_:=time.Parse(time.RFC3339Nano,f.LoggedAt)
	f.Next=&NextEvidence{Policy:NextPolicy,AsOf:f.LoggedAt,Calibration:PropCalibration{Stat:f.Stat}}
	f.Next.RawOver,_=forecastRaw(f,f.Distributions["full"])
	hist:=[]data.PlayerGame{}
	for i:=1;i<=8;i++{
		d:=fmt.Sprintf("2026-12-%02d",i)
		m:=24.
		if i>=6{m=36}
		hist=append(hist,data.PlayerGame{GameID:100+i,PlayerID:f.PlayerID,TeamID:1,Date:d,Minutes:m,SourceFetchedAt:d+"T23:55:00Z",SourceFinal:true,BoxScoreComplete:true,AnalyticsReady:true})
	}
	f.Next.WorkloadShadow=buildWorkloadShadow(f,hist,1,at)
	if s:=f.Next.WorkloadShadow;s==nil||math.Abs(s.TargetMinutes-33)>1e-8||!Valid(f){t.Fatal(s)}
	if f.ProjMin!=30||f.Variants["full"]!=f.BaselineOver{t.Fatal("challenger changed published pick")}
	bad:=clone(f)
	bad.Next.WorkloadShadow.Over=.01
	if Valid(bad){t.Fatal("tampered challenger accepted")}
	bad=clone(f)
	bad.Next.WorkloadShadow.Samples[0].FinalAt=f.Tip
	if Valid(bad){t.Fatal("future sample accepted")}
	hist[7].Minutes=8
	if buildWorkloadShadow(f,hist,1,at)!=nil{t.Fatal("single noisy game treated as role change")}
}
func TestWorkloadComparisonCountsOnePlayerGame(t *testing.T){
	f:=fixture(t,data.Points,17.5)
	at,_:=time.Parse(time.RFC3339Nano,f.LoggedAt)
	f.Next=&NextEvidence{Policy:NextPolicy,AsOf:f.LoggedAt,Calibration:PropCalibration{Stat:f.Stat}}
	f.Next.RawOver,_=forecastRaw(f,f.Distributions["full"])
	hist:=[]data.PlayerGame{}
	for i:=1;i<=8;i++{
		d:=fmt.Sprintf("2026-12-%02d",i);m:=24.;if i>=6{m=36}
		hist=append(hist,data.PlayerGame{GameID:100+i,PlayerID:f.PlayerID,TeamID:1,Date:d,Minutes:m,SourceFetchedAt:d+"T23:55:00Z",SourceFinal:true,BoxScoreComplete:true,AnalyticsReady:true})
	}
	f.Next.WorkloadShadow=buildWorkloadShadow(f,hist,1,at)
	dir:=t.TempDir()
	if _,e:=Append(dir,[]Forecast{f});e!=nil{t.Fatal(e)}
	final(t,dir,false)
	if e:=Grade(dir);e!=nil{t.Fatal(e)}
	report,e:=ReportFor(dir,"2026-12-11")
	if e!=nil||report.WorkloadComparison==nil{t.Fatal(e,report.WorkloadComparison)}
	s:=report.WorkloadComparison
	if s.Players!=1||math.Abs(s.IncumbentMAE-2)>1e-8||math.Abs(s.ShadowMAE-1)>1e-8{t.Fatal(s)}
	// A missing grade is not a verified minutes sample.
	pending:=scoreWorkloadShadow([]Forecast{f,f},map[string]picklog.Settled{},nil,"2026-12-11")
	if pending==nil||pending.Players!=0||pending.Incumbent[0].Pending!=1{t.Fatal(pending)}
}

func TestWorkloadOrderingKeepsDuplicateCandidatesAndInputOrder(t *testing.T) {
 f:=fixture(t,data.Points,17.5)
 late:=f
 late.LoggedAt="2099-01-01T00:00:00Z"
 rows:=[]Forecast{late,f,f}
 ordered:=orderedWorkloadRows(rows)
 if len(ordered)!=3||ordered[0].LoggedAt!=f.LoggedAt||ordered[1].LoggedAt!=f.LoggedAt||ordered[2].LoggedAt!=late.LoggedAt||rows[0].LoggedAt!=late.LoggedAt{
  t.Fatal("shared ordering must retain duplicates without mutating the ledger")
 }
 calls:=0
 scoreSelectedWorkload([]Forecast{{}},nil,nil,"2099-01-01",func(Forecast)*WorkloadShadow{calls++;return nil})
 if calls!=0{t.Fatal("unvalidated standalone row reached workload comparison")}
}
