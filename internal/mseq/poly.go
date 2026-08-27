package mseq

import (
	"fmt"
	"strings"
)

type Polynomial struct {
	Degree    int
	Exponents []int
}

func ParsePolynomial(exps []int) (*Polynomial, error) {
	if len(exps) == 0 {
		return nil, fmt.Errorf("多项式为空")
	}
	n := exps[0]
	if n < 1 {
		return nil, fmt.Errorf("多项式最高次非法: %d", n)
	}
	if exps[len(exps)-1] != 0 {
		return nil, fmt.Errorf("多项式不完整: 缺少常数项 (末项应为 0, 实际 %d)", exps[len(exps)-1])
	}
	if len(exps) < 2 {
		return nil, fmt.Errorf("多项式不完整: 至少需要 x^%d 与常数项两项", n)
	}
	seen := make(map[int]bool, len(exps))
	for _, e := range exps {
		if e < 0 || e > n {
			return nil, fmt.Errorf("幂指数非法: %d (应在 0..%d)", e, n)
		}
		if seen[e] {
			return nil, fmt.Errorf("幂指数重复: %d", e)
		}
		seen[e] = true
	}
	for i := 1; i < len(exps); i++ {
		if exps[i] >= exps[i-1] {
			return nil, fmt.Errorf("幂指数未严格降序: %v", exps)
		}
	}
	return &Polynomial{Degree: n, Exponents: append([]int(nil), exps...)}, nil
}

func ParsePolynomialString(s string) (*Polynomial, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("多项式为空")
	}
	terms := strings.Split(s, "+")
	exps := make([]int, 0, len(terms))
	for _, t := range terms {
		t = strings.TrimSpace(t)
		if t == "1" {
			exps = append(exps, 0)
			continue
		}
		if strings.HasPrefix(t, "x^") {
			var e int
			if _, err := fmt.Sscanf(t[2:], "%d", &e); err != nil {
				return nil, fmt.Errorf("无法解析项 %q", t)
			}
			exps = append(exps, e)
			continue
		}
		if t == "x" {
			exps = append(exps, 1)
			continue
		}
		return nil, fmt.Errorf("无法解析项 %q", t)
	}
	return ParsePolynomial(exps)
}

func (p *Polynomial) TapMask() uint64 {
	var mask uint64
	for _, e := range p.Exponents {
		if e == 0 {
			continue
		}
		mask |= 1 << uint(e-1)
	}
	return mask
}

func (p *Polynomial) TapCount() int {
	c := 0
	for _, e := range p.Exponents {
		if e == 0 {
			continue
		}
		c++
	}
	return c
}

func (p *Polynomial) IsMonic() bool {
	return p.Degree > 0 && len(p.Exponents) > 0 && p.Exponents[0] == p.Degree
}

func (p *Polynomial) HasTerm(exp int) bool {
	for _, e := range p.Exponents {
		if e == exp {
			return true
		}
	}
	return false
}

func (p *Polynomial) String() string {
	parts := make([]string, 0, len(p.Exponents))
	for _, e := range p.Exponents {
		switch e {
		case 0:
			parts = append(parts, "1")
		case 1:
			parts = append(parts, "x")
		default:
			parts = append(parts, fmt.Sprintf("x^%d", e))
		}
	}
	return strings.Join(parts, "+")
}

func (p *Polynomial) SameDegree(o *Polynomial) bool {
	return p.Degree == o.Degree
}
