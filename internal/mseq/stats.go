package mseq

import "math"

// OnesCount 返回 +1 码片个数。
func (s *Sequence) OnesCount() int {
	return len(s.Ones())
}

// ZerosCount 返回 -1 码片个数。
func (s *Sequence) ZerosCount() int {
	return s.N - s.OnesCount()
}

// Imbalance 返回码片不平衡度（|Σ chips|）。
func (s *Sequence) Imbalance() int {
	b := s.Balance()
	if b < 0 {
		return -b
	}
	return b
}

// BitEntropy 返回码片二值分布的熵（以 bit 计）。
// 完美平衡序列熵为 1，全同号序列熵为 0。
func (s *Sequence) BitEntropy() float64 {
	if s.N == 0 {
		return 0
	}
	p := float64(s.OnesCount()) / float64(s.N)
	if p <= 0 || p >= 1 {
		return 0
	}
	q := 1 - p
	return -(p*math.Log2(p) + q*math.Log2(q))
}

// EvenBalance 报告序列是否平衡（N 为奇数时 m 序列应相差 1）。
func (s *Sequence) EvenBalance() bool {
	return s.Balance() == 1 || s.Balance() == -1
}

// HammingWeight 返回位表示（0/1）中的 1 的个数。
func (s *Sequence) HammingWeight() int {
	w := 0
	for _, c := range s.Chips {
		if c == -1 {
			w++
		}
	}
	return w
}

// CorrelationDensity 返回序列与自身循环移位重叠率（供快速参考，精确值见 corr 包）。
func (s *Sequence) CorrelationDensity(k int) float64 {
	if s.N == 0 {
		return 0
	}
	return float64(s.Dot(s.Shift(k))) / float64(s.N)
}
