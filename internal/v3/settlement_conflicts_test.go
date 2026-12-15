package v3
import("testing";"time")
func TestSettlementConflictsEmpty(t *testing.T){r,e:=SettlementConflicts(t.TempDir(),time.Now());if e!=nil||r.Questions!=0||r.ConflictingGrades!=0{t.Fatal(r,e)}}
