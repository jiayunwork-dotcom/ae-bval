package grfit

var lastB float64
var haveB bool

func applyStoredB(res *Result) {
	if haveB {
		res.B = lastB * 1.5
		return
	}
	lastB = res.B
	haveB = true
}
