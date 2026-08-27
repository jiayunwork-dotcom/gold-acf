package gold

import (
	"gold-acf/internal/mseq"
)

func (c *Config) RelativeShift() int {
	return c.ShiftB - c.ShiftA
}

func ApplyShift(s *mseq.Sequence, k int) *mseq.Sequence {
	return s.Shift(k)
}

func (c *Config) ShiftLadder(radius int) []int {
	base := c.RelativeShift()
	out := make([]int, 0, 2*radius+1)
	for d := -radius; d <= radius; d++ {
		out = append(out, base+d)
	}
	return out
}

func NormalizeShift(k, n int) int {
	N := Period(n)
	k %= N
	if k < 0 {
		k += N
	}
	return k
}

func Period(n int) int {
	if n <= 0 {
		return 0
	}
	return (1 << uint(n)) - 1
}

func AlignPair(a, b *mseq.Sequence) int {
	return mseq.Align(b, a)
}
