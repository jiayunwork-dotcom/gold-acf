package corr

import (
	"fmt"
	"sort"

	"gold-acf/internal/mseq"
)

// AutoCorrelation 返回序列的全部 N 个周期自相关值。
// 第 0 项是 C(0)，对 ±1 序列恒等于码长 N。
func AutoCorrelation(s *mseq.Sequence) ([]int, error) {
	if s.N == 0 {
		return nil, errEmptySeq()
	}
	return FullPeriodicCorrelation(s, s)
}

// AtZero 返回 C(0)（零位移自相关）。
func AtZero(s *mseq.Sequence) int {
	return s.N
}

// Sidelobes 返回非零位移的自相关旁瓣值列表（长度 N-1）。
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

// ValueSet 返回切片中去重后的取值集合（升序）。
func ValueSet(vals []int) []int {
	seen := make(map[int]bool)
	var out []int
	for _, v := range vals {
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

// Profile 是单个序列的自相关全位移画像。
type Profile struct {
	Name   string
	N      int
	Values []int
}

// BuildProfile 构造一个命名的自相关画像。
func BuildProfile(name string, s *mseq.Sequence) (*Profile, error) {
	acf, err := AutoCorrelation(s)
	if err != nil {
		return nil, err
	}
	return &Profile{Name: name, N: s.N, Values: acf}, nil
}

// AtZero 返回该画像的零位移值。
func (p *Profile) AtZero() int {
	if len(p.Values) == 0 {
		return 0
	}
	return p.Values[0]
}

// SidelobeSet 返回旁瓣去重集合（升序）。
func (p *Profile) SidelobeSet() []int {
	return ValueSet(Sidelobes(p.Values))
}

// PeakSidelobe 返回旁瓣绝对值的最大值。
func (p *Profile) PeakSidelobe() int {
	return maxAbs(Sidelobes(p.Values))
}

// String 返回一行摘要。
func (p *Profile) String() string {
	return fmt.Sprintf("%s: N=%d, C(0)=%d, 旁瓣集合=%v", p.Name, p.N, p.AtZero(), p.SidelobeSet())
}
