package v3

// This classification is deliberately cause-agnostic. An early injury,
// foul trouble, benching or a rotation change can all shorten workload.
func unexpectedShortWorkload(projected,actual float64)bool{
 return finite(projected)&&finite(actual)&&projected>=18&&actual>0&&actual<=.5*projected&&projected-actual>=8
}
