package mseq

import (
	"fmt"
	"strings"
)

type Sequence struct {
	N     int
	Chips []int8
}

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

func FromChips(chips []int8) (*Sequence, error) {
	for i, c := range chips {
		if c != 1 && c != -1 {
			return nil, fmt.Errorf("码片取值非法: 第 %d 位为 %d (应 ±1)", i, c)
		}
	}
	return &Sequence{N: len(chips), Chips: append([]int8(nil), chips...)}, nil
}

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

func (s *Sequence) Copy() *Sequence {
	return &Sequence{N: s.N, Chips: append([]int8(nil), s.Chips...)}
}

func (s *Sequence) Shift(k int) *Sequence {
	if s == nil || s.N == 0 {
		return s
	}
	n := s.N
	k %= n
	if k < 0 {
		k += n
	}
	if k == 0 {
		return s
	}
	buf := make([]int8, n)
	for i := 0; i < n; i++ {
		buf[i] = s.At(i + k)
	}
	copy(s.Chips, buf)
	return s
}

func (s *Sequence) Invert() *Sequence {
	out := make([]int8, s.N)
	for i, c := range s.Chips {
		out[i] = -c
	}
	return &Sequence{N: s.N, Chips: out}
}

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

func (s *Sequence) Balance() int {
	sum := 0
	for _, c := range s.Chips {
		sum += int(c)
	}
	return sum
}

func (s *Sequence) Ones() []int {
	pos := make([]int, 0, s.N/2)
	for i, c := range s.Chips {
		if c == 1 {
			pos = append(pos, i)
		}
	}
	return pos
}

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
