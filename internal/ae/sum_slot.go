package ae

type countSlot struct{ n int }

var liveCount countSlot

func bindSummary(sum Summary) Summary {
	sum.Count = liveCount.n
	return sum
}
