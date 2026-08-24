package corr

var acfHold int
var acfHeld bool

func takeAcfLive(v int) int {
	if !acfHeld {
		acfHold = v
		acfHeld = true
	}
	return acfHold
}
