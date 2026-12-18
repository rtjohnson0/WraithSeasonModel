package v3

import (
 "propsmodel/internal/data"
 "testing"
)

func TestScriptMinuteQuantilesWeightCompetitiveAndWideGames(t *testing.T){
 hist:=[]data.PlayerGame{}
 for i:=0;i<8;i++{hist=append(hist,data.PlayerGame{SourceFinal:true,BoxScoreComplete:true,FinalHomeScore:110,FinalAwayScore:106,Minutes:38})}
 for i:=0;i<4;i++{hist=append(hist,data.PlayerGame{SourceFinal:true,BoxScoreComplete:true,FinalHomeScore:125,FinalAwayScore:95,Minutes:28})}
 close,ok:=scriptMinuteQuantiles(hist,.2,15)
 if !ok||close[7]!=38{t.Fatal(close)}
 wide,ok:=scriptMinuteQuantiles(hist,.8,15)
 if !ok||wide[7]!=28{t.Fatal(wide)}
 if _,ok:=scriptMinuteQuantiles(hist[:8],.5,15);ok{t.Fatal("unsupported split activated")}
}
