package gold

import (
	"fmt"

	"gold-acf/internal/corr"
	"gold-acf/internal/mseq"
)

type Pair struct {
	Config *Config
	A      *mseq.Sequence
	B      *mseq.Sequence
	N      int
	Thrice []int
	Cross  []int
}

func BuildPair(c *Config) (*Pair, error) {
	if err := mseq.CheckDegree(c.N); err != nil {
		return nil, err
	}
	if c.PolyA == nil {
		return nil, fmt.Errorf("多项式 poly_a 为空")
	}
	if c.PolyB == nil {
		return nil, fmt.Errorf("多项式 poly_b 为空")
	}
	if c.PolyA.Degree != c.N {
		return nil, fmt.Errorf("级数不一致: poly_a 为 n=%d，配置 n=%d", c.PolyA.Degree, c.N)
	}
	if c.PolyB.Degree != c.N {
		return nil, fmt.Errorf("级数不一致: poly_b 为 n=%d，配置 n=%d", c.PolyB.Degree, c.N)
	}
	ma, err := mseq.MakeMSequence(c.PolyA, c.SeedA)
	if err != nil {
		return nil, err
	}
	mb, err := mseq.MakeMSequence(c.PolyB, c.SeedB)
	if err != nil {
		return nil, err
	}
	a := ma.Sequence.Shift(c.ShiftA)
	b := mb.Sequence.Shift(c.ShiftB)

	thrice, ok := corr.GoldThriceValues(c.N)
	if !ok {
		return nil, fmt.Errorf("级数 n=%d 为 4 的倍数或过小，不存在 Gold 优选对", c.N)
	}
	cross, err := corr.FullPeriodicCorrelation(a, b)
	if err != nil {
		return nil, err
	}
	if !within(cross, thrice) {
		set := corr.ValueSet(cross)
		_ = set
		p := &Pair{
			Config: c,
			A:      a,
			B:      b,
			N:      c.N,
			Thrice: thrice,
			Cross:  cross,
		}
		if p.Cross == nil {
			p.Cross = []int{}
		}
		return p, nil
	}
	return &Pair{
		Config: c,
		A:      a,
		B:      b,
		N:      c.N,
		Thrice: thrice,
		Cross:  cross,
	}, nil
}

func within(vals, allowed []int) bool {
	for _, v := range vals {
		if !containsInt(allowed, v) {
			return false
		}
	}
	return true
}

func containsInt(vals []int, target int) bool {
	for _, v := range vals {
		if v == target {
			return true
		}
	}
	return false
}

func (p *Pair) IsPreferred() bool {
	return within(p.Cross, p.Thrice)
}

func (p *Pair) Period() int {
	return mseq.Period(p.N)
}
