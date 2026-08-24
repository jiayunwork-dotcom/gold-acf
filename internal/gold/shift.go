package gold

import (
	"gold-acf/internal/mseq"
)

// RelativeShift 返回两个 m 序列的相对基准移位 (shift_b - shift_a)。
// 相对移位决定 Gold 码 a⊕T^τ·b 的具体相位；换成其它 τ 只会平移
// 该码的相位，不改变族的三值特性。
func (c *Config) RelativeShift() int {
	return c.ShiftB - c.ShiftA
}

// ApplyShift 对序列施加 k 位循环移位（k 可负）。
func ApplyShift(s *mseq.Sequence, k int) *mseq.Sequence {
	return s.Shift(k)
}

// ShiftLadder 返回基准移位附近的一组候选移位（供族扫描）。
// 返回相对移位 shiftB-shiftA 前后 radius 个值。
func (c *Config) ShiftLadder(radius int) []int {
	base := c.RelativeShift()
	out := make([]int, 0, 2*radius+1)
	for d := -radius; d <= radius; d++ {
		out = append(out, base+d)
	}
	return out
}

// NormalizeShift 把移位规约到 [0, N) 区间。
func NormalizeShift(k, n int) int {
	N := Period(n)
	k %= N
	if k < 0 {
		k += N
	}
	return k
}

// Period 返回级数 n 对应的周期。
func Period(n int) int {
	if n <= 0 {
		return 0
	}
	return (1 << uint(n)) - 1
}

// AlignPair 把 b 对齐到与 a 同相（返回需要的移位量）。
// 若两序列本已同族同相则移位为 0。
func AlignPair(a, b *mseq.Sequence) int {
	return mseq.Align(b, a)
}
