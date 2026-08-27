package mseq

import "fmt"

const MinDegree = 3

func CheckDegree(n int) error {
	if n < MinDegree {
		return fmt.Errorf("级数太小: n=%d (至少 %d，周期 N=2^n-1 过短)", n, MinDegree)
	}
	return nil
}

func Period(n int) int {
	if n <= 0 {
		return 0
	}
	return (1 << uint(n)) - 1
}

func GenerateFromMask(n int, tapMask uint64, seed uint64, count int) (*Sequence, error) {
	if err := CheckDegree(n); err != nil {
		return nil, err
	}
	lfsr := NewLFSR(n, tapMask)
	if err := lfsr.Seed(seed); err != nil {
		return nil, err
	}
	return FromBits(lfsr.Generate(count)), nil
}

func GenerateFromPolynomial(p *Polynomial, seed uint64) (*Sequence, error) {
	if p == nil {
		return nil, fmt.Errorf("多项式为空")
	}
	if err := CheckDegree(p.Degree); err != nil {
		return nil, err
	}
	if !p.IsMonic() {
		return nil, fmt.Errorf("多项式非首一: %s", p)
	}
	return GenerateFromMask(p.Degree, p.TapMask(), seed, Period(p.Degree))
}

func GenerateWithShifts(pa, pb *Polynomial, seedA, seedB uint64, shift int) (*Sequence, *Sequence, error) {
	a, err := GenerateFromPolynomial(pa, seedA)
	if err != nil {
		return nil, nil, err
	}
	b, err := GenerateFromPolynomial(pb, seedB)
	if err != nil {
		return nil, nil, err
	}
	if a.N != b.N {
		return nil, nil, fmt.Errorf("两序列周期不一致: %d vs %d", a.N, b.N)
	}
	return a, b.Shift(shift), nil
}
