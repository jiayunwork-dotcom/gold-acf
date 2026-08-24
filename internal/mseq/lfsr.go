package mseq

import "fmt"

// LFSR 是 n 级线性反馈移位寄存器状态机。
//
// 寄存器按 n 位整数保存，最低位为输出位。每个 Step 输出当前最低位，
// 反馈位取参与抽头各位的奇偶校验（异或），随后寄存器左移一位，
// 反馈位进入最低位。寄存器高位溢出部分丢弃。
type LFSR struct {
	N       int
	Mask    uint64
	tapMask uint64
	state   uint64
}

// NewLFSR 构造一个抽头掩码为 tapMask 的 n 级 LFSR。
// tapMask 的 bit i 为 1 表示第 i 位参与反馈异或。
func NewLFSR(n int, tapMask uint64) *LFSR {
	if n <= 0 || n >= 64 {
		panic(fmt.Sprintf("LFSR 级数非法: %d", n))
	}
	return &LFSR{
		N:       n,
		Mask:    (1 << uint(n)) - 1,
		tapMask: tapMask & ((1 << uint(n)) - 1),
	}
}

// Seed 设置寄存器初态。全零初态会退化为全零输出，因此报错。
func (l *LFSR) Seed(v uint64) error {
	v &= l.Mask
	if v == 0 {
		return fmt.Errorf("LFSR 初态不能为全零")
	}
	l.state = v
	return nil
}

// State 返回当前寄存器状态。
func (l *LFSR) State() uint64 {
	return l.state
}

// Step 输出当前最低位并推进一个时钟。返回 0 或 1。
func (l *LFSR) Step() uint64 {
	out := l.state & 1
	fb := parity(l.state & l.tapMask)
	l.state = ((l.state << 1) | fb) & l.Mask
	return out
}

// parity 返回二进制数中 1 的个数的奇偶性。
func parity(x uint64) uint64 {
	var p uint64
	for x != 0 {
		p ^= 1
		x &= x - 1
	}
	return p
}

// PopCount 返回寄存器状态中 1 的个数。
func (l *LFSR) PopCount() int {
	x := l.state
	c := 0
	for x != 0 {
		c++
		x &= x - 1
	}
	return c
}

// Generate 从当前状态推进 count 步，返回每一步的输出位序列。
func (l *LFSR) Generate(count int) []uint8 {
	bits := make([]uint8, 0, count)
	for i := 0; i < count; i++ {
		bits = append(bits, uint8(l.Step()))
	}
	return bits
}

// IsZero 报告寄存器当前是否为全零态。
func (l *LFSR) IsZero() bool {
	return l.state == 0
}
