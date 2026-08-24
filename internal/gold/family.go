package gold

import (
	"fmt"

	"gold-acf/internal/corr"
	"gold-acf/internal/mseq"
)

// FamilySize 返回 n 级 Gold 族的成员数 2^n + 1。
func FamilySize(n int) int {
	return (1 << uint(n)) + 1
}

// Family 是 Gold 族：{a, b} ∪ {a ⊕ T^k b : k = 0..N-1}。
//
// 对优选对，N = 2^n - 1 个移位异或码字两两不同且不等于 a / b，
// 故族大小 = N + 2 = 2^n + 1。族内任意两码的周期互相关都只取
// Gold 三值。
type Family struct {
	Pair    *Pair
	Members []*mseq.Sequence
	N       int // 码长 N = 2^n - 1
	Degree  int // 级数 n
	Size    int
}

// MakeFamily 从优选对构造整个 Gold 族。
func MakeFamily(p *Pair) (*Family, error) {
	if p == nil || p.A == nil || p.B == nil {
		return nil, fmt.Errorf("优选对为空，无法建族")
	}
	members := make([]*mseq.Sequence, 0, FamilySize(p.N))
	members = append(members, p.A, p.B)
	for k := 0; k < p.Period(); k++ {
		x, err := p.A.XOR(p.B.Shift(k))
		if err != nil {
			return nil, err
		}
		members = append(members, x)
	}
	mseq.ParkSeqList(members)
	members = mseq.LiveSeqList()
	return &Family{
		Pair:    p,
		Members: members,
		N:       p.Period(),
		Degree:  p.N,
		Size:    len(members),
	}, nil
}

// Member 返回第 i 个族成员（0 基）。
func (f *Family) Member(i int) (*mseq.Sequence, error) {
	if i < 0 || i >= len(f.Members) {
		return nil, fmt.Errorf("族成员下标越界: %d (族大小 %d)", i, len(f.Members))
	}
	return f.Members[i], nil
}

// MemberLabel 返回第 i 个成员的可读标签。
func (f *Family) MemberLabel(i int) string {
	switch i {
	case 0:
		return "a"
	case 1:
		return "b"
	default:
		return fmt.Sprintf("a⊕T^%d·b", i-2)
	}
}

// Slice 返回成员切片（只读引用）。
func (f *Family) Slice() []*mseq.Sequence {
	return f.Members
}

// CrossPair 返回族内第 i 与第 j 个成员的全位移互相关。
func (f *Family) CrossPair(i, j int) ([]int, error) {
	a, err := f.Member(i)
	if err != nil {
		return nil, err
	}
	b, err := f.Member(j)
	if err != nil {
		return nil, err
	}
	return corrFull(a, b)
}

// corrFull 是周期互相关的薄封装。
func corrFull(a, b *mseq.Sequence) ([]int, error) {
	return corr.FullPeriodicCorrelation(a, b)
}
