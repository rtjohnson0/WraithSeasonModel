package v3

import "testing"

func TestUnexpectedShortWorkload(t *testing.T){
 if !unexpectedShortWorkload(28.5,11.3)||unexpectedShortWorkload(20,15)||unexpectedShortWorkload(28,0)||unexpectedShortWorkload(10,3){t.Fatal("short-workload classification")}
}
