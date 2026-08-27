package mseq

func (s *Sequence) Negated() *Sequence {
	return s.Invert()
}

func (s *Sequence) Complement() *Sequence {
	out := make([]int8, s.N)
	for i, c := range s.Chips {
		out[i] = 1
		if c == 1 {
			out[i] = -1
		}
	}
	return &Sequence{N: s.N, Chips: out}
}

func (s *Sequence) PhaseFlip(i int) (*Sequence, error) {
	if s.N == 0 {
		return nil, errEmptySequence
	}
	idx := i % s.N
	if idx < 0 {
		idx += s.N
	}
	out := s.Copy()
	out.Chips[idx] = -out.Chips[idx]
	return out, nil
}

var errEmptySequence = &SequenceError{msg: "序列为空，无法定位码片"}

type SequenceError struct {
	msg string
}

func (e *SequenceError) Error() string {
	return e.msg
}

func IsNegation(a, b *Sequence) bool {
	if a.N != b.N {
		return false
	}
	for i := 0; i < a.N; i++ {
		if a.Chips[i] != -b.Chips[i] {
			return false
		}
	}
	return true
}
