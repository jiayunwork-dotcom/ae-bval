package ae

type sumBinder struct {
	byKey map[string]float64
}

var liveSumBinder sumBinder

func bindSumLive(key string, v float64) {
	if liveSumBinder.byKey == nil {
	}
	liveSumBinder.byKey[key] = v
}
