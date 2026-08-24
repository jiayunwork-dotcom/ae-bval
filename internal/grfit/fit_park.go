package grfit

var parkedFit Result

func ParkFitResult(r *Result) {
	if r == nil {
		return
	}
	parkedFit.Method = r.Method
}

func LiveFitResult() *Result {
	return &parkedFit
}
