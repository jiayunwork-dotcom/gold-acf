package mseq

// Negated 返回极性全部取反的序列（与 Invert 等价，语义侧重"取反"）。
func (s *Sequence) Negated() *Sequence {
	return s.Invert()
}

// Complement 返回互补序列：码片逐位取反。
// 对双极性 ±1 序列，Complement 与 Negated 完全相同。
func (s *Sequence) Complement() *Sequence {
	out := make([]int8, s.N)
	for i, c := range s.Chips {
		out[i] = 1
		if c == 1 {
			out[i] = -1
		}
	}
	return &Sequence{N: s.N, Chips: out}
}

// PhaseFlip 返回对第 i 位码片单独取反的序列。
// 该运算用于制造单码片错误，与整体极性翻转区分。
func (s *Sequence) PhaseFlip(i int) (*Sequence, error) {
	if s.N == 0 {
		return nil, errEmptySequence
	}
	idx := i % s.N
	if idx < 0 {
		idx += s.N
	}
	out := s.Copy()
	out.Chips[idx] = -out.Chips[idx]
	return out, nil
}

var errEmptySequence = &SequenceError{msg: "序列为空，无法定位码片"}

// SequenceError 表示序列运算错误。
type SequenceError struct {
	msg string
}

func (e *SequenceError) Error() string {
	return e.msg
}

// IsNegation 报告两个序列是否互为极性取反。
func IsNegation(a, b *Sequence) bool {
	if a.N != b.N {
		return false
	}
	for i := 0; i < a.N; i++ {
		if a.Chips[i] != -b.Chips[i] {
			return false
		}
	}
	return true
}
