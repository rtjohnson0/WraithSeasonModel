package main
import("testing";"fmt")
func TestGateRequiresProspectiveCoverageAndNoPropRegression(t *testing.T){
 var rows []Observation
 for day:=16;day<=29;day++{date:=fmt.Sprintf("2026-12-%02d",day);for p:=1;p<=25;p++{id:=fmt.Sprintf("%s/%d",date,p);rows=append(rows,Observation{date,id,id+"/points","points",25,28,29,.5,.6,1,false})}}
 g:=evaluate(rows,"production","conserved-team")
 if !g.Eligible||g.Minutes.N!=350||g.Dates!=14{t.Fatal(g)}
 for i:=range rows{rows[i].Q=.4}
 if evaluate(rows,"production","conserved-team").Eligible{t.Fatal("prop regression promoted")}
 for i:=range rows{rows[i].Date="2026-12-15"}
 if evaluate(rows,"production","conserved-team").Eligible{t.Fatal("development data promoted")}
}
