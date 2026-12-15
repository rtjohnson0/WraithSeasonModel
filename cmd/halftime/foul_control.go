package main
import "math"
// Experimental workload stress arm; only explicit first-half foul counts.
// Not a learned causal effect or a prediction of disqualification.
func foulWorkloadControl(minutes float64,fouls *int)(float64,bool){
 if fouls==nil||*fouls<0||*fouls>6||!researchFinite(minutes)||minutes<0||minutes>24{return 0,false}
 shift:=0.;switch *fouls{case 3:shift=1;case 4:shift=3;case 5:shift=6;case 6:return 0,true}
 return math.Max(0,minutes-shift),true
}
