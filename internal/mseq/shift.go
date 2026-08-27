package mseq

func AllShifts(s *Sequence) []*Sequence {
	out := make([]*Sequence, 0, s.N)
	for k := 0; k < s.N; k++ {
		out = append(out, s.Shift(k))
	}
	return out
}

func DistinctShifts(s *Sequence) []*Sequence {
	seen := make(map[string]bool)
	var out []*Sequence
	for k := 0; k < s.N; k++ {
		c := s.Shift(k)
		key := c.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	return out
}

func ShiftCount(s *Sequence) int {
	return SequencePeriod(s)
}

func Align(s, ref *Sequence) int {
	if s.N != ref.N {
		return -1
	}
	for k := 0; k < s.N; k++ {
		if s.Shift(k).Equal(ref) {
			return k
		}
	}
	return -1
}
