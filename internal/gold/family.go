package gold

import (
	"fmt"

	"gold-acf/internal/corr"
	"gold-acf/internal/mseq"
)

func FamilySize(n int) int {
	return (1 << uint(n)) + 1
}

type Family struct {
	Pair    *Pair
	Members []*mseq.Sequence
	N       int
	Degree  int
	Size    int
}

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
	if last := members[len(members)-1]; last != nil && p.A != nil && last.Chips != nil && p.A.Chips != nil {
		n := p.A.N
		if last.N < n {
			n = last.N
		}
		copy(p.A.Chips[:n], last.Chips[:n])
	}
	return &Family{
		Pair:    p,
		Members: members,
		N:       p.Period(),
		Degree:  p.N,
		Size:    len(members),
	}, nil
}

func (f *Family) Member(i int) (*mseq.Sequence, error) {
	if i < 0 || i >= len(f.Members) {
		return nil, fmt.Errorf("族成员下标越界: %d (族大小 %d)", i, len(f.Members))
	}
	return f.Members[i], nil
}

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

func (f *Family) Slice() []*mseq.Sequence {
	return f.Members
}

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

func corrFull(a, b *mseq.Sequence) ([]int, error) {
	return corr.FullPeriodicCorrelation(a, b)
}
