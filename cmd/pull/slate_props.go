package main
import("sync";"time";"net/url";"strconv";"encoding/json";"fmt";"propsmodel/internal/bdl")
type slatePropResult struct{body []byte;captured string;err error}
// Three workers overlap network waits. One client paces all request starts;
// output remains in schedule order and only the caller writes the ledger.
func fetchSlateProps(c *bdl.Client,ids []int)[]slatePropResult{
 out:=make([]slatePropResult,len(ids));jobs:=make(chan int);var wg sync.WaitGroup
 for w:=0;w<3;w++{wg.Add(1);go func(){defer wg.Done();for i:=range jobs{
  captured:=time.Now().UTC().Format(time.RFC3339)
  body,err:=c.Get("/nba/v2/odds/player_props",url.Values{"game_id":{strconv.Itoa(ids[i])}})
  if err==nil&&!json.Valid(body){err=fmt.Errorf("invalid prop JSON")}
  out[i]=slatePropResult{body,captured,err}
 }}()}
 for i:=range ids{jobs<-i};close(jobs);wg.Wait();return out
}
