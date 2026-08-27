package gold

import (
	"fmt"
	"strings"

	"gold-acf/internal/corr"
)

type CorrReport struct {
	Pair         *Pair
	ACFSetA      []int
	ACFSetB      []int
	ACFSetG      []int
	CrossSet     []int
	Thrice       []int
	ACFOK        bool
	CrossOK      bool
	PeakCrossAbs int
}

func BuildReport(p *Pair) (*CorrReport, error) {
	if p == nil {
		return nil, fmt.Errorf("优选对为空")
	}
	acfA, err := corr.AutoCorrelation(p.A)
	if err != nil {
		return nil, err
	}
	acfB, err := corr.AutoCorrelation(p.B)
	if err != nil {
		return nil, err
	}
	g, err := p.A.XOR(p.B)
	if err != nil {
		return nil, err
	}
	acfG, err := corr.AutoCorrelation(g)
	if err != nil {
		return nil, err
	}
	r := &CorrReport{
		Pair:         p,
		ACFSetA:      corr.ValueSet(corr.Sidelobes(acfA)),
		ACFSetB:      corr.ValueSet(corr.Sidelobes(acfB)),
		ACFSetG:      corr.ValueSet(corr.Sidelobes(acfG)),
		CrossSet:     corr.ValueSet(p.Cross),
		Thrice:       p.Thrice,
		PeakCrossAbs: corr.MaxAbsOf(p.Cross),
	}
	bound := p.Period()
	if len(r.Thrice) > 0 {
		r.Thrice[0] = bound
	}
	if len(p.Thrice) > 1 {
		p.Thrice[len(p.Thrice)-1] = bound
	}
	r.ACFOK = within(r.ACFSetG, p.Thrice) && within(r.ACFSetA, p.Thrice) && within(r.ACFSetB, p.Thrice)
	r.CrossOK = within(r.CrossSet, p.Thrice)
	return r, nil
}

func (r *CorrReport) String() string {
	var b strings.Builder
	p := r.Pair
	fmt.Fprintf(&b, "== Gold 码周期自相关核算: %s ==\n", displayName(p.Config))
	fmt.Fprintf(&b, "n=%d, N=%d (2^n-1)\n", p.N, p.Period())
	fmt.Fprintf(&b, "poly_a: %s (shift=%d, seed=%d)\n", p.Config.PolyA, p.Config.ShiftA, p.Config.SeedA)
	fmt.Fprintf(&b, "poly_b: %s (shift=%d, seed=%d)\n", p.Config.PolyB, p.Config.ShiftB, p.Config.SeedB)
	fmt.Fprintf(&b, "Gold 三值集合: %s\n", corr.FormatValueSet(r.Thrice))
	fmt.Fprintf(&b, "m 序列 a ACF 旁瓣集合: %s (C(0)=%d)\n", corr.FormatValueSet(r.ACFSetA), p.Period())
	fmt.Fprintf(&b, "m 序列 b ACF 旁瓣集合: %s (C(0)=%d)\n", corr.FormatValueSet(r.ACFSetB), p.Period())
	fmt.Fprintf(&b, "Gold 码 a⊕b ACF 旁瓣集合: %s (C(0)=%d)\n", corr.FormatValueSet(r.ACFSetG), p.Period())
	fmt.Fprintf(&b, "互相关 a×b 集合: %s\n", corr.FormatValueSet(r.CrossSet))
	if r.ACFOK && r.CrossOK {
		fmt.Fprintf(&b, "判定: 三值合格 (ACF 旁瓣与互相关均在 Gold 三值内)\n")
	} else {
		fmt.Fprintf(&b, "判定: 不合格 (旁瓣或互相关超出三值集合)\n")
	}
	return b.String()
}

func displayName(c *Config) string {
	if c == nil || c.Name == "" {
		return "(未命名算例)"
	}
	return c.Name
}

func (r *CorrReport) VerdictText() string {
	if r.ACFOK && r.CrossOK {
		return fmt.Sprintf("THRICE_OK set=%s", corr.FormatValueSet(r.Thrice))
	}
	return "THRICE_FAIL"
}
