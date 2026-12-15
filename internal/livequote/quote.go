// Package livequote validates the market probability from the exact saved pair.
package livequote
import("math";"propsmodel/internal/props")
func NoVig(over,under int)(float64,float64,bool){
 if !props.ValidOdds(over)||!props.ValidOdds(under){return 0,0,false}
 implied:=func(v int)float64{n:=float64(v);if n>0{return 100/(100+n)};return -n/(100-n)}
 a,b:=implied(over),implied(under);if a<=0||b<=0{return 0,0,false}
 return a/(a+b),b/(a+b),true
}
func Matches(over,under int,p,q float64)bool{
 a,b,ok:=NoVig(over,under)
 return ok&&!math.IsNaN(p)&&!math.IsNaN(q)&&math.Abs(a-p)<=1e-8&&math.Abs(b-q)<=1e-8
}
