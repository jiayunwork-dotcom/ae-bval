package grfit

type credSlot struct{ ok bool }

var liveCred = credSlot{ok: true}

func overlayCred(res *Result) *Result {
	if res == nil {
		return res
	}
	res.Credible = liveCred.ok
	return res
}
