package v3

import (
	"testing"
	"propsmodel/internal/data"
	"path/filepath"
	"os"
	"encoding/json"
)

func TestFirstShortlistSeparateCapsAndNoRetroactiveReplacement(t *testing.T){
	rows:=[]Forecast{}
	for _, stat:=range []data.Stat{data.Points,data.PRA}{
		for i:=1;i<=20;i++{
			f:=fixture(t,stat,20.5)
			f.PlayerID=i
			f.Tier="PAPER"
			f.Selection=SelectionPolicy
			f.Prob=.60
			f.Variants=map[string]float64{"minutes":.60,"context":.60,"opportunity":.60,"full":.60}
			rows=append(rows,f)
		}
	}
	dir:=t.TempDir()
	if e:=FreezeFirstShortlist(dir,rows);e!=nil{t.Fatal(e)}
	count:=map[string]int{}
	for _,f:=range rows{if f.ShortlistRank>0{count[f.Stat]++};if f.ShortlistPolicy!=FirstShortlistPolicy{t.Fatal("unmarked batch")}}
	if count[string(data.Points)]!=15||count[string(data.PRA)]!=15{t.Fatal(count)}
	b,_:=json.Marshal(rows[0])
	if e:=os.WriteFile(filepath.Join(dir,LogFile),append(b,'\n'),0600);e!=nil{t.Fatal(e)}
	next:=append([]Forecast(nil),rows...)
	for i:=range next{next[i].ShortlistPolicy="";next[i].ShortlistRank=0}
	if e:=FreezeFirstShortlist(dir,next);e!=nil{t.Fatal(e)}
	for _,f:=range next{if f.ShortlistRank!=0||f.ShortlistPolicy!=""{t.Fatal("later capture reranked")}}
}
