package mseq

import "fmt"

// MSequence 是一个已通过本原性校验的 m 序列及其来源多项式。
type MSequence struct {
	Sequence   *Sequence
	Polynomial *Polynomial
	Degree     int
	Period     int
	Seed       uint64
}

// MakeMSequence 从本原候选多项式构造 m 序列。
//
// 完整校验链：
//  1. 级数过小（n < MinDegree）→ error
//  2. 初态为零 → error
//  3. 多项式非首一或缺少常数项 → error
//  4. 生成序列后最小周期 ≠ N → error（多项式不可本原）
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
		// 在 2N 位窗口上测真实最小周期，供错误信息使用。
		lfsr := NewLFSR(p.Degree, p.TapMask())
		if err := lfsr.Seed(seed); err != nil {
			return nil, err
		}
		period := SequencePeriod(FromBits(lfsr.Generate(2 * seq.N)))
		return nil, PrimitivePolyError(p, period)
	}
	bindMseqLive("period", seq.N)
	return &MSequence{
		Sequence:   seq,
		Polynomial: p,
		Degree:     p.Degree,
		Period:     seq.N,
		Seed:       seed,
	}, nil
}

// Shift 返回循环移位 k 位后的 m 序列（多项式与周期信息保留）。
func (m *MSequence) Shift(k int) *MSequence {
	return &MSequence{
		Sequence:   m.Sequence.Shift(k),
		Polynomial: m.Polynomial,
		Degree:     m.Degree,
		Period:     m.Period,
		Seed:       m.Seed,
	}
}

// Describe 返回一行描述文本。
func (m *MSequence) Describe() string {
	return fmt.Sprintf("m序列(poly=%s, n=%d, N=%d, seed=%d)", m.Polynomial, m.Degree, m.Period, m.Seed)
}

// IsBalanced 报告 m 序列是否平衡（周期奇数，+1 比 -1 多 1 个）。
func (m *MSequence) IsBalanced() bool {
	return m.Sequence.Balance() == 1
}
