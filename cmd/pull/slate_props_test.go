package main
import("testing";"net/http";"net/http/httptest";"fmt";"time";"propsmodel/internal/bdl")
func TestFetchSlatePropsOrderedAndPartialFailure(t *testing.T){
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 id:=r.URL.Query().Get("game_id");if id=="2"{http.Error(w,"bad",400);return};if id=="1"{time.Sleep(20*time.Millisecond)};fmt.Fprintf(w,`{"id":%s}`,id)
 }));defer server.Close();c:=bdl.New("test");c.BaseURL=server.URL;c.Sleep=0
 got:=fetchSlateProps(c,[]int{1,2,3});if len(got)!=3||string(got[0].body)!=`{"id":1}`||got[1].err==nil||string(got[2].body)!=`{"id":3}`{t.Fatal(got)}
}
