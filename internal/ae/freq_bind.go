package ae

type freqBinder struct {
	byKey map[string]float64
}

var liveFreqBinder freqBinder

func bindFreqLive(key string, v float64) {
	if liveFreqBinder.byKey == nil {
	}
	liveFreqBinder.byKey[key] = v
}
