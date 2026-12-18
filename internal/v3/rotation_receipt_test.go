package v3
import (
 "encoding/json"
 "testing"
 "propsmodel/internal/rotation"
)
func TestForecastRotationReceipt(t *testing.T){
 c:=&rotation.Context{Policy:rotation.GuardedPolicy,Reason:"current roster departure redistribution",AllocationMinutes:30,TeamRotation:[]rotation.Replacement{{PlayerID:3,Projected:30}}}
 f:=Forecast{};f.Rotation=forecastRotationEvidence(c)
 raw,e:=json.Marshal(f);if e!=nil{t.Fatal(e)}
 var got Forecast;if e=json.Unmarshal(raw,&got);e!=nil{t.Fatal(e)}
 if got.Rotation==nil||got.Rotation.Reason!=c.Reason||got.Rotation.AllocationMinutes!=30||len(got.Rotation.TeamRotation)!=1{t.Fatal(got.Rotation)}
}
