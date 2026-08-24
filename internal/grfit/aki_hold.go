package grfit

var akiHold float64
var akiHeld bool

func takeAkiLive(v float64) float64 {
	if !akiHeld {
		akiHold = v
		akiHeld = true
	}
	return akiHold
}
