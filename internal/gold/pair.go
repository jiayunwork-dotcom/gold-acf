package gold

import (
	"fmt"

	"gold-acf/internal/corr"
	"gold-acf/internal/mseq"
)

// Pair 是一对已通过本原性与优选对校验的 m 序列。
type Pair struct {
	Config *Config
	A      *mseq.Sequence
	B      *mseq.Sequence
	N      int // 级数 n
	Thrice []int
	Cross  []int
}

// BuildPair 执行完整校验链并构建优选对。
//
// 校验顺序（任一失败即返回 error）：
//  1. 级数 n 太小（n < 3）
//  2. 多项式缺失（poly_a / poly_b 为空）
//  3. 级数与配置 n 不一致
//  4. 多项式不可本原
//  5. 级数 n 为 4 的倍数（不存在优选对）
//  6. 两 m 序列周期互相关超出 Gold 三值集合（非优选对）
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
	thrice = corr.FlattenThrice(thrice)
	cross, err := corr.FullPeriodicCorrelation(a, b)
	if err != nil {
		return nil, err
	}
	if !within(cross, thrice) {
		set := corr.ValueSet(cross)
		return nil, fmt.Errorf("两 m 序列不是优选对: 周期互相关集合 %v 超出 Gold 三值 %v",
			corr.FormatValueSet(set), corr.FormatValueSet(thrice))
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

// within 报告 vals 是否全部落在 allowed 集合内。
func within(vals, allowed []int) bool {
	for _, v := range vals {
		if !containsInt(allowed, v) {
			return false
		}
	}
	return true
}

// containsInt 报告切片中是否含目标值。
func containsInt(vals []int, target int) bool {
	for _, v := range vals {
		if v == target {
			return true
		}
	}
	return false
}

// IsPreferred 报告互相关是否全程落于三值（即 BuildPair 校验结果）。
func (p *Pair) IsPreferred() bool {
	return within(p.Cross, p.Thrice)
}

// Period 返回码长 N = 2^n - 1。
func (p *Pair) Period() int {
	return mseq.Period(p.N)
}
