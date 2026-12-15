package bdl
import("testing";"encoding/json";"fmt";"net/http";"net/http/httptest";"net/url";"strings")
func TestPaginationRejectsCursorCycle(t *testing.T){
 n:=0;s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){n++;fmt.Fprint(w,`{"data":[{"id":1}],"meta":{"next_cursor":"loop"}}`)}));defer s.Close()
 c:=New("test");c.BaseURL=s.URL;c.Sleep=0
 e:=c.Paginate("/stats",url.Values{},func(json.RawMessage)error{return nil})
 if e==nil||!strings.Contains(e.Error(),"cursor repeated")||n!=2{t.Fatal(n,e)}
}
