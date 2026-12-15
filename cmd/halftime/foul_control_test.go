package main
import "testing"
func TestFoulWorkloadControl(t *testing.T){if _,ok:=foulWorkloadControl(18,nil);ok{t.Fatal("missing fouls")};n:=4;if m,ok:=foulWorkloadControl(18,&n);!ok||m!=15{t.Fatal(m,ok)};n=6;if m,ok:=foulWorkloadControl(18,&n);!ok||m!=0{t.Fatal(m,ok)}}
