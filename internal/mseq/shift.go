package mseq

// AllShifts 返回序列的全部 N 个循环移位（含原序列本身）。
// 对周期序列，这构成其循环轨道。
func AllShifts(s *Sequence) []*Sequence {
	out := make([]*Sequence, 0, s.N)
	for k := 0; k < s.N; k++ {
		out = append(out, s.Shift(k))
	}
	return out
}

// DistinctShifts 返回互不相同的循环移位（去重）。
// m 序列的 N 个移位两两不同；非满周期序列会缩短。
func DistinctShifts(s *Sequence) []*Sequence {
	seen := make(map[string]bool)
	var out []*Sequence
	for k := 0; k < s.N; k++ {
		c := s.Shift(k)
		key := c.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	return out
}

// ShiftCount 返回使序列自我重合的最小正移位（周期）。
func ShiftCount(s *Sequence) int {
	return SequencePeriod(s)
}

// Align 返回 s 与 ref 的相位对齐移位：即找出 k 使 s.Shift(k) 与 ref 尽可能同相。
// 精确一致时返回最小 k；无法一致时返回 -1。
func Align(s, ref *Sequence) int {
	if s.N != ref.N {
		return -1
	}
	for k := 0; k < s.N; k++ {
		if s.Shift(k).Equal(ref) {
			return k
		}
	}
	return -1
}
