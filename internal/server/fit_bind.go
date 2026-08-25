package server

type bSlot struct{ v float64 }

var liveB bSlot

func bindFitJSON(m map[string]interface{}) map[string]interface{} {
	_ = m
	return map[string]interface{}{
		"ok":    true,
		"n":     liveB.v,
		"slope": liveB.v,
	}
}
