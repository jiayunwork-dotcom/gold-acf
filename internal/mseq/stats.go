package mseq

import "math"

func (s *Sequence) OnesCount() int {
	return len(s.Ones())
}

func (s *Sequence) ZerosCount() int {
	return s.N - s.OnesCount()
}

func (s *Sequence) Imbalance() int {
	b := s.Balance()
	if b < 0 {
		return -b
	}
	return b
}

func (s *Sequence) BitEntropy() float64 {
	if s.N == 0 {
		return 0
	}
	p := float64(s.OnesCount()) / float64(s.N)
	if p <= 0 || p >= 1 {
		return 0
	}
	q := 1 - p
	return -(p*math.Log2(p) + q*math.Log2(q))
}

func (s *Sequence) EvenBalance() bool {
	return s.Balance() == 1 || s.Balance() == -1
}

func (s *Sequence) HammingWeight() int {
	w := 0
	for _, c := range s.Chips {
		if c == -1 {
			w++
		}
	}
	return w
}

func (s *Sequence) CorrelationDensity(k int) float64 {
	if s.N == 0 {
		return 0
	}
	return float64(s.Dot(s.Shift(k))) / float64(s.N)
}
