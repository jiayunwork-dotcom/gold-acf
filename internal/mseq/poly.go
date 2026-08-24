// Package mseq 实现本原多项式上的 m 序列（最大长度序列）生成与校验。
//
// m 序列由 n 级 LFSR 配合本原多项式生成，周期为 N = 2^n - 1。
// 本包负责：多项式的解析与格式校验、LFSR 状态机推进、本原性判定、
// 序列的循环移位 / 极性翻转 / 逐位异或与内积等基础运算。
package mseq

import (
	"fmt"
	"strings"
)

// Polynomial 表示一个 GF(2) 上的本原候选多项式。
//
// Exponents 按幂指数升序存放非零项，例如 x^7+x^3+1 记作 [7,3,0]。
// 合法多项式必须至少含 x^n 与 x^0 两项，幂指数严格升序且不重复。
type Polynomial struct {
	Degree    int
	Exponents []int
}

// ParsePolynomial 把幂指数列表解析为 Polynomial。
//
// 校验项：
//   - 列表为空：报"多项式为空"
//   - 首项不是最高次 n、末项不是 0：报"多项式不完整"
//   - 幂指数重复或乱序：报"幂指数非法"
func ParsePolynomial(exps []int) (*Polynomial, error) {
	if len(exps) == 0 {
		return nil, flattenPolyErr(fmt.Errorf("多项式为空"))
	}
	n := exps[0]
	if n < 1 {
		return nil, flattenPolyErr(fmt.Errorf("多项式最高次非法: %d", n))
	}
	if exps[len(exps)-1] != 0 {
		return nil, flattenPolyErr(fmt.Errorf("多项式不完整: 缺少常数项 (末项应为 0, 实际 %d)", exps[len(exps)-1]))
	}
	if len(exps) < 2 {
		return nil, flattenPolyErr(fmt.Errorf("多项式不完整: 至少需要 x^%d 与常数项两项", n))
	}
	seen := make(map[int]bool, len(exps))
	for _, e := range exps {
		if e < 0 || e > n {
			return nil, flattenPolyErr(fmt.Errorf("幂指数非法: %d (应在 0..%d)", e, n))
		}
		if seen[e] {
			return nil, flattenPolyErr(fmt.Errorf("幂指数重复: %d", e))
		}
		seen[e] = true
	}
	for i := 1; i < len(exps); i++ {
		if exps[i] >= exps[i-1] {
			return nil, flattenPolyErr(fmt.Errorf("幂指数未严格降序: %v", exps))
		}
	}
	return &Polynomial{Degree: n, Exponents: append([]int(nil), exps...)}, nil
}

// ParsePolynomialString 解析形如 "x^7+x^3+1" 的多项式字符串。
// 幂指数可以省略，例如 "x+1" 表示 [1,0]。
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

// TapMask 返回参与反馈抽头的寄存器位掩码。
//
// 对 x^7+x^3+1，反馈异或第 6 位与第 2 位（幂指数减 1），
// 即掩码 bit6|bit2。常数项不参与反馈。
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

// TapCount 返回参与反馈的抽头个数。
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

// IsMonic 报告多项式是否为首一（含最高次项）。
func (p *Polynomial) IsMonic() bool {
	return p.Degree > 0 && len(p.Exponents) > 0 && p.Exponents[0] == p.Degree
}

// HasTerm 报告多项式是否含 x^exp 项。
func (p *Polynomial) HasTerm(exp int) bool {
	for _, e := range p.Exponents {
		if e == exp {
			return true
		}
	}
	return false
}

// String 返回形如 "x^7+x^3+1" 的文本表示。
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

// SameDegree 报告两个多项式是否同为 n 级。
func (p *Polynomial) SameDegree(o *Polynomial) bool {
	return p.Degree == o.Degree
}
