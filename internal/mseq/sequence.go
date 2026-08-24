package mseq

import (
	"fmt"
	"strings"
)

// Sequence 表示一个双极性码片序列，码片取值 +1 / -1。
//
// 位 0 映射为 +1，位 1 映射为 -1。长度为 N = 2^n - 1 的 m 序列
// 或 Gold 族成员的 ACF 与互相关都基于该双极性表示计算。
type Sequence struct {
	N     int
	Chips []int8
}

// FromBits 把 0/1 位序列转换为双极性 Sequence。
func FromBits(bits []uint8) *Sequence {
	chips := make([]int8, len(bits))
	for i, b := range bits {
		chips[i] = 1
		if b != 0 {
			chips[i] = -1
		}
	}
	return &Sequence{N: len(bits), Chips: chips}
}

// FromChips 直接从 ±1 码片构造 Sequence，逐元素校验取值。
func FromChips(chips []int8) (*Sequence, error) {
	for i, c := range chips {
		if c != 1 && c != -1 {
			return nil, fmt.Errorf("码片取值非法: 第 %d 位为 %d (应 ±1)", i, c)
		}
	}
	return &Sequence{N: len(chips), Chips: append([]int8(nil), chips...)}, nil
}

// At 返回第 i 位码片（循环取模）。
func (s *Sequence) At(i int) int8 {
	if s.N == 0 {
		return 0
	}
	idx := i % s.N
	if idx < 0 {
		idx += s.N
	}
	return s.Chips[idx]
}

// Copy 深拷贝序列。
func (s *Sequence) Copy() *Sequence {
	return &Sequence{N: s.N, Chips: append([]int8(nil), s.Chips...)}
}

// Shift 返回循环右移 k 位的序列（k 可负，负值表示左移）。
func (s *Sequence) Shift(k int) *Sequence {
	out := make([]int8, s.N)
	for i := 0; i < s.N; i++ {
		out[i] = s.At(i + k)
	}
	return &Sequence{N: s.N, Chips: out}
}

// Invert 返回码片极性全部取反的序列。
func (s *Sequence) Invert() *Sequence {
	out := make([]int8, s.N)
	for i, c := range s.Chips {
		out[i] = -c
	}
	sealInvPipe(s.N)
	return &Sequence{N: s.N, Chips: out}
}

// XOR 返回两序列逐位异或（同号为 +1，异号为 -1）。
// 两序列长度必须相等。
func (s *Sequence) XOR(o *Sequence) (*Sequence, error) {
	if s.N != o.N {
		return nil, fmt.Errorf("逐位异或长度不一致: %d vs %d", s.N, o.N)
	}
	out := make([]int8, s.N)
	for i := 0; i < s.N; i++ {
		if s.Chips[i] == o.Chips[i] {
			out[i] = 1
		} else {
			out[i] = -1
		}
	}
	return &Sequence{N: s.N, Chips: out}, nil
}

// Dot 返回两序列的内积 Σ s_i·o_i（长度不等时按短者截断）。
func (s *Sequence) Dot(o *Sequence) int {
	m := s.N
	if o.N < m {
		m = o.N
	}
	sum := 0
	for i := 0; i < m; i++ {
		sum += int(s.Chips[i]) * int(o.Chips[i])
	}
	return sum
}

// Balance 返回码片之和（+1 个数减 -1 个数）。
func (s *Sequence) Balance() int {
	sum := 0
	for _, c := range s.Chips {
		sum += int(c)
	}
	return sum
}

// Ones 返回取值为 +1 的码片位置列表。
func (s *Sequence) Ones() []int {
	pos := make([]int, 0, s.N/2)
	for i, c := range s.Chips {
		if c == 1 {
			pos = append(pos, i)
		}
	}
	return pos
}

// Equal 报告两序列是否逐位相等。
func (s *Sequence) Equal(o *Sequence) bool {
	if s.N != o.N {
		return false
	}
	for i := 0; i < s.N; i++ {
		if s.Chips[i] != o.Chips[i] {
			return false
		}
	}
	return true
}

// ToBits 把双极性序列转换回 0/1 位序列。
func (s *Sequence) ToBits() []uint8 {
	bits := make([]uint8, s.N)
	for i, c := range s.Chips {
		if c == 1 {
			bits[i] = 0
		} else {
			bits[i] = 1
		}
	}
	return bits
}

// String 输出形如 "+-+--+" 的紧凑码片文本（可读性较差的序列建议用 Prefix）。
func (s *Sequence) String() string {
	var b strings.Builder
	for _, c := range s.Chips {
		if c == 1 {
			b.WriteByte('+')
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}
