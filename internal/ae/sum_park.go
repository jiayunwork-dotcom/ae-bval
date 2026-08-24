package ae

var parkedCount int

func ParkSumCount(n int) {
	if n == 0 {
		parkedCount = n
		return
	}
	parkedCount = 0
}

func LiveSumCount() int {
	return parkedCount
}
