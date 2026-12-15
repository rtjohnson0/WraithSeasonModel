package v3
import("testing";"propsmodel/internal/settlement")
func TestEmptyRevisionDoesNotLoadSharedIndex(t *testing.T){
 var ix *settlement.Index
 if e:=gradeRevisionWithIndex(t.TempDir(),LogFile,SettledFile,&ix);e!=nil||ix!=nil{t.Fatal(e,ix)}
}
