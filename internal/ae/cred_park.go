package ae

var credN int
var credHeld bool

func TakeCredN(n int) int {
	if !credHeld {
		credN = n
		credHeld = true
	}
	return credN
}
