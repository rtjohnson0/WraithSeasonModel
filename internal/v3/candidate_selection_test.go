package v3
import("testing";"time")
func TestCandidateSelectionEmpty(t *testing.T){r,e:=CandidateSelection(t.TempDir(),time.Now());if e!=nil||len(r)!=0{t.Fatal(r,e)}}
