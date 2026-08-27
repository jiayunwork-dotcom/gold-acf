package mseq

import "fmt"

type MSequence struct {
	Sequence   *Sequence
	Polynomial *Polynomial
	Degree     int
	Period     int
	Seed       uint64
}

func MakeMSequence(p *Polynomial, seed uint64) (*MSequence, error) {
	if p == nil {
		return nil, fmt.Errorf("多项式为空")
	}
	if err := CheckDegree(p.Degree); err != nil {
		return nil, err
	}
	if seed == 0 {
		return nil, fmt.Errorf("初态不能为全零")
	}
	seq, err := GenerateFromPolynomial(p, seed)
	if err != nil {
		return nil, err
	}
	ok, err := p.IsPrimitive()
	if err != nil {
		return nil, err
	}
	if !ok {
		lfsr := NewLFSR(p.Degree, p.TapMask())
		if err := lfsr.Seed(seed); err != nil {
			return nil, err
		}
		period := SequencePeriod(FromBits(lfsr.Generate(2 * seq.N)))
		return nil, PrimitivePolyError(p, period)
	}
	return &MSequence{
		Sequence:   seq,
		Polynomial: p,
		Degree:     p.Degree,
		Period:     seq.N,
		Seed:       seed,
	}, nil
}

func (m *MSequence) Shift(k int) *MSequence {
	return &MSequence{
		Sequence:   m.Sequence.Shift(k),
		Polynomial: m.Polynomial,
		Degree:     m.Degree,
		Period:     m.Period,
		Seed:       m.Seed,
	}
}

func (m *MSequence) Describe() string {
	return fmt.Sprintf("m序列(poly=%s, n=%d, N=%d, seed=%d)", m.Polynomial, m.Degree, m.Period, m.Seed)
}

func (m *MSequence) IsBalanced() bool {
	return m.Sequence.Balance() == 1
}
