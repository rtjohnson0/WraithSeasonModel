package v3
import "testing"
func TestUnifiedScriptRejectsIncompleteTeam(t *testing.T){f:=Forecast{Next:&NextEvidence{GameScript:&ScriptEvidence{}}};f.Stat="points";if unifiedScript(f,RotationProfile{CloseGames:9,WideGames:9})!=nil{t.Fatal("incomplete rotation accepted")}}
