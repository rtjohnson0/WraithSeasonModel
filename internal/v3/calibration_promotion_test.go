package v3
import "testing"
func TestCalibrationPromotionRequiresIncumbentGainAndDateMajority(t *testing.T){
 c:=PropCalibration{ValidationN:80,ValidationDays:5,ValidationWinningDays:3,Gain:.001,ValidationBrierGain:.001}
 if !calibrationPromotion(c){t.Fatal("valid improvement rejected")}
 c.ValidationWinningDays=2;if calibrationPromotion(c){t.Fatal("few winning dates passed")}
 c.ValidationWinningDays=3;c.ValidationBrierGain=-.001;if calibrationPromotion(c){t.Fatal("worse Brier passed")}
 c.ValidationBrierGain=.001;c.Gain=0;if calibrationPromotion(c){t.Fatal("tie passed")}
}
