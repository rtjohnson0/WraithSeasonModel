package main
import("testing";"math")
func TestRemainingMass(t *testing.T){
 o,u,p,ok:=remainingMass(5,2,5);if !ok||math.Abs(p-math.Exp(-2))>1e-10||u!=0||math.Abs(o+p-1)>1e-10{t.Fatal(o,u,p,ok)}
 o,u,p,ok=remainingMass(5,2,5.5);if !ok||p!=0||math.Abs(u-math.Exp(-2))>1e-10{t.Fatal(o,u,p,ok)}
 o,_,_,ok=remainingMass(6,2,5.5);if !ok||o!=1{t.Fatal(o,ok)}
}
