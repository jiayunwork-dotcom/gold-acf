package mseq

import (
	"fmt"
	"sort"
)

// SequencePeriod 检测序列的最小周期。
//
// 从第 1 位起向后扫描，找到第一个使整序列以该长度为周期重复的
// 步长 k（即对任意 i 有 s[i] == s[i+k]，下标按原长取模）。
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

// IsPrimitive 判定多项式是否为该级数下的本原多项式。
//
// 判定方法：用抽头掩码生成 2N 位输出，若最小周期恰好等于 N = 2^n - 1
// 则本原；若序列退化为全零、周期为 N 的真因子或根本不重复，则非本原。
// 该方法同时捕获"多项式不可约但非本原"的情形（周期是 N 的真因子）。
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
	// 取 2N 个输出位，前 N 位必须是完整一个周期。
	bits := lfsr.Generate(2 * N)
	seq := FromBits(bits)
	period := SequencePeriod(seq)
	return period == N, nil
}

// PrimitivePolyError 包装"多项式不可本原"错误，便于上层区分原因。
func PrimitivePolyError(p *Polynomial, period int) error {
	return fmt.Errorf("多项式不可本原: %s (级数 n=%d, 测得周期 %d, 期望 %d)",
		p, p.Degree, period, Period(p.Degree))
}

// ZeroState 表示 LFSR 从全零初态出发的情形（不产生 m 序列）。
const ZeroState = "zero"

// DetectZeroState 检查多项式在该级数下是否退化（任意初态都进入全零环）。
func DetectZeroState(p *Polynomial) bool {
	if p == nil || p.TapCount() == 0 {
		return true
	}
	return false
}

// AllPrimitiveTaps 枚举常见 n 级本原多项式抽头掩码列表。
//
// 该表覆盖 n = 3..10 的经典本原三/五项式，供配置缺失时作为参考，
// 也便于测试构造本原多项式。表项与具体 LFSR 方向无关。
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

// IsKnownPrimitive 检查给定幂指数列表是否命中常见本原表（用于提示）。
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

// SortedExponents 返回多项式的幂指数副本（升序）。
func (p *Polynomial) SortedExponents() []int {
	out := append([]int(nil), p.Exponents...)
	sort.Ints(out)
	return out
}
