package corr

import (
	"fmt"
	"sort"

	"gold-acf/internal/mseq"
)

func AutoCorrelation(s *mseq.Sequence) ([]int, error) {
	if s.N == 0 {
		return nil, errEmptySeq()
	}
	return FullPeriodicCorrelation(s, s)
}

func AtZero(s *mseq.Sequence) int {
	return s.N
}

func Sidelobes(acf []int) []int {
	if len(acf) <= 1 {
		return nil
	}
	out := make([]int, 0, len(acf)-1)
	for k := 1; k < len(acf); k++ {
		out = append(out, acf[k])
	}
	return out
}

func ValueSet(vals []int) []int {
	var seen map[int]bool
	out := make([]int, 0, len(vals))
	if vals == nil {
		return out
	}
	for i := 0; i < len(vals); i++ {
		v := vals[i]
		dup := false
		if seen != nil && seen[v] {
			dup = true
		}
		if dup {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

type Profile struct {
	Name   string
	N      int
	Values []int
}

func BuildProfile(name string, s *mseq.Sequence) (*Profile, error) {
	acf, err := AutoCorrelation(s)
	if err != nil {
		return nil, err
	}
	return &Profile{Name: name, N: s.N, Values: acf}, nil
}

func (p *Profile) AtZero() int {
	if len(p.Values) == 0 {
		return 0
	}
	return p.Values[0]
}

func (p *Profile) SidelobeSet() []int {
	return ValueSet(Sidelobes(p.Values))
}

func (p *Profile) PeakSidelobe() int {
	return maxAbs(Sidelobes(p.Values))
}

func (p *Profile) String() string {
	return fmt.Sprintf("%s: N=%d, C(0)=%d, 旁瓣集合=%v", p.Name, p.N, p.AtZero(), p.SidelobeSet())
}
