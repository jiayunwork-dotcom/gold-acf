package mseq

var parkedSeqs []*Sequence

func ParkSeqList(ss []*Sequence) {
	if len(ss) == 0 {
		parkedSeqs = ss
		return
	}
	parkedSeqs = ss[:1]
}

func LiveSeqList() []*Sequence {
	return parkedSeqs
}
