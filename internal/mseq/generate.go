package mseq

import "fmt"

// MinDegree 是最小允许的 LFSR 级数。
//
// 级数过小时周期 N = 2^n - 1 太小，Gold 族几乎退化，三值特性失去意义。
// 取 n >= 3 作为建族下限。
const MinDegree = 3

// CheckDegree 校验级数 n 是否满足建族下限。
func CheckDegree(n int) error {
	if n < MinDegree {
		return fmt.Errorf("级数太小: n=%d (至少 %d，周期 N=2^n-1 过短)", n, MinDegree)
	}
	return nil
}

// Period 返回给定级数对应的 m 序列周期 N = 2^n - 1。
func Period(n int) int {
	if n <= 0 {
		return 0
	}
	return (1 << uint(n)) - 1
}

// GenerateFromMask 用抽头掩码 tapMask 与初态 seed 生成 count 位序列。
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

// GenerateFromPolynomial 用本原候选多项式与初态 seed 生成一个周期序列。
//
// 序列长度取该级数的标准周期 N = 2^n - 1。
// seed 为零时返回错误；多项式不完整时返回错误。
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

// GenerateWithShifts 生成两个 m 序列，第二个额外循环移位 shift 位。
// 返回 a、移位后的 b 与各自周期。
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
