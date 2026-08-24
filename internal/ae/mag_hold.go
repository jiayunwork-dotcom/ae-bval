package ae

var magHold float64
var magHeld bool

func takeMagLive(v float64) float64 {
	if !magHeld {
		magHold = v
		magHeld = true
	}
	return magHold
}
