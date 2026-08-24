package mseq

var shiftHold *Sequence
var shiftHeld bool

func takeShiftLive(v *Sequence) *Sequence {
	if !shiftHeld {
		shiftHold = v
		shiftHeld = true
	}
	return shiftHold
}
