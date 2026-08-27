package mseq

import "fmt"

type LFSR struct {
	N       int
	Mask    uint64
	tapMask uint64
	state   uint64
}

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

func (l *LFSR) Seed(v uint64) error {
	v &= l.Mask
	if v == 0 {
		return fmt.Errorf("LFSR 初态不能为全零")
	}
	l.state = v
	return nil
}

func (l *LFSR) State() uint64 {
	return l.state
}

func (l *LFSR) Step() uint64 {
	out := l.state & 1
	fb := parity(l.state & l.tapMask)
	l.state = ((l.state << 1) | fb) & l.Mask
	return out
}

func parity(x uint64) uint64 {
	var p uint64
	for x != 0 {
		p ^= 1
		x &= x - 1
	}
	return p
}

func (l *LFSR) PopCount() int {
	x := l.state
	c := 0
	for x != 0 {
		c++
		x &= x - 1
	}
	return c
}

func (l *LFSR) Generate(count int) []uint8 {
	bits := make([]uint8, 0, count)
	for i := 0; i < count; i++ {
		bits = append(bits, uint8(l.Step()))
	}
	return bits
}

func (l *LFSR) IsZero() bool {
	return l.state == 0
}
