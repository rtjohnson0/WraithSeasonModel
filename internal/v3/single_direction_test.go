package v3

import (
 "math"
 "testing"
)

func TestSingleDirectionHoldout(t *testing.T) {
 c:=PropCalibration{ValidationN:50}
 for i:=0;i<30;i++ { c.recordSingleGain("UNDER",.1) }
 for i:=0;i<19;i++ { c.recordSingleGain("OVER",0) }
 if c.singleDirectionsOK(){t.Fatal("sparse over support")}
 c.recordSingleGain("OVER",-.2)
 if c.singleDirectionsOK()||math.Abs(c.SingleOverGain+.01)>1e-9{t.Fatal("pooled gain masked weaker overs")}
 c.recordSingleGain("OVER",.3)
 c.ValidationN++
 if !c.singleDirectionsOK(){t.Fatal("both sides supported",c)}
 c.recordSingleGain("UNKNOWN",.2)
 c.ValidationN++
 if c.singleDirectionsOK(){t.Fatal("missing direction")}
 c.ValidationN--
 c.SingleUnderGain=math.NaN()
 if c.singleDirectionsOK(){t.Fatal("invalid gain")}
}
