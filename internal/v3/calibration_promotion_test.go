package v3
import "testing"
func TestCalibrationPromotionRequiresIncumbentGainAndDateMajority(t *testing.T){
 c:=PropCalibration{ValidationN:80,ValidationDays:5,ValidationWinningDays:3,Gain:.001,ValidationBrierGain:.001}
 if !calibrationPromotion(c){t.Fatal("valid improvement rejected")}
 c.ValidationWinningDays=2;if calibrationPromotion(c){t.Fatal("few winning dates passed")}
 c.ValidationWinningDays=3;c.ValidationBrierGain=-.001;if calibrationPromotion(c){t.Fatal("worse Brier passed")}
 c.ValidationBrierGain=.001;c.Gain=0;if calibrationPromotion(c){t.Fatal("tie passed")}
}

func TestMarketResidualRejectsReversedSignal(t *testing.T) {
 var rows []calObservation
 for i:=0;i<120;i++ {
  y:=float64(i%2)
  rows=append(rows,calObservation{raw:.9-.8*y,market:.5,y:y})
 }
 bad:=fitMarketResidual(rows)
 if bad.Model!=0 || bad.Market!=1 {t.Fatal(bad)}
 for i:=range rows { rows[i].raw=1-rows[i].raw }
 good:=fitMarketResidual(rows)
 if good.Model<=0 || good.Model>1 || good.Model+good.Market!=1 || good.probability(.9,.5)<=.5 {t.Fatal(good)}
}

func TestComboDirectionCheck(t *testing.T){
 c:=PropCalibration{ComboOverN:25,ComboUnderN:24,ComboOverGain:.02,ComboUnderGain:-.001}
 if comboDirectionCheck(c){t.Fatal("aggregate gain masked losing side")}
 c.ComboUnderGain=.001
 if !comboDirectionCheck(c){t.Fatal("supported directions rejected")}
 c.ComboOverN=19
 if comboDirectionCheck(c){t.Fatal("thin over sample")}
}
