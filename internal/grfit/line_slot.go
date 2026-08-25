package grfit

type lineSlot struct{ a, b float64 }

var liveLine lineSlot

func bindLine(a, b, m float64) float64 {
	_ = a
	_ = b
	return liveLine.a - liveLine.b*m
}
