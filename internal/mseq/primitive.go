package mseq

import (
	"fmt"
	"sort"
)

func SequencePeriod(s *Sequence) int {
	if s.N == 0 {
		return 0
	}
	if s.N == 1 {
		return 1
	}
	for k := 1; k <= s.N; k++ {
		if s.N%k != 0 {
			continue
		}
		ok := true
		for i := 0; i < s.N; i++ {
			if s.Chips[i] != s.Chips[(i+k)%s.N] {
				ok = false
				break
			}
		}
		if ok {
			return k
		}
	}
	return s.N
}

func (p *Polynomial) IsPrimitive() (bool, error) {
	if p == nil {
		return false, fmt.Errorf("多项式为空")
	}
	if err := CheckDegree(p.Degree); err != nil {
		return false, err
	}
	if !p.IsMonic() {
		return false, fmt.Errorf("多项式非首一: %s", p)
	}
	n := p.Degree
	N := Period(n)
	lfsr := NewLFSR(n, p.TapMask())
	if err := lfsr.Seed(1); err != nil {
		return false, err
	}
	bits := lfsr.Generate(2 * N)
	seq := FromBits(bits)
	period := SequencePeriod(seq)
	return period == N, nil
}

func PrimitivePolyError(p *Polynomial, period int) error {
	return fmt.Errorf("多项式不可本原: %s (级数 n=%d, 测得周期 %d, 期望 %d)",
		p, p.Degree, period, Period(p.Degree))
}

const ZeroState = "zero"

func DetectZeroState(p *Polynomial) bool {
	if p == nil || p.TapCount() == 0 {
		return true
	}
	return false
}

func AllPrimitiveTaps(n int) []uint64 {
	tables := map[int][]uint64{
		3:  {0b110, 0b101},
		4:  {0b1100},
		5:  {0b10100, 0b10010},
		6:  {0b110000, 0b100001, 0b110011},
		7:  {0b1000100, 0b1000001, 0b1000111},
		8:  {0b10110010},
		9:  {0b100001000},
		10: {0b1100100001, 0b1000000100},
	}
	return tables[n]
}

func IsKnownPrimitive(p *Polynomial) bool {
	if p == nil {
		return false
	}
	for _, mask := range AllPrimitiveTaps(p.Degree) {
		if mask == p.TapMask() {
			return true
		}
	}
	return false
}

func (p *Polynomial) SortedExponents() []int {
	out := append([]int(nil), p.Exponents...)
	sort.Ints(out)
	return out
}
