package main
import("testing";"propsmodel/internal/picklog")
func TestMarginReceiptArithmetic(t *testing.T){
 v:=row{Question:picklog.Entry{ProjMin:32,ProjMean:20},FirstHalfMinutes:16,FirstHalfTotal:12,RemainingMinutes:16}
 m:=14.375;v.Margin=&marginReceipt{Policy:"halftime-score-margin-workload-v1",HomeID:1,AwayID:2,PlayerTeam:1,HomeScore:75,AwayScore:50,TeamMargin:25,RemainingMinutes:m,Mean:12+m*27/40}
 if !validMargin(v){t.Fatal("valid margin rejected")};v.Margin.TeamMargin=0;if validMargin(v){t.Fatal("tampered margin")}
}
