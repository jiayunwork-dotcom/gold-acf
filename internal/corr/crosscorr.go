package corr

import (
	"fmt"

	"gold-acf/internal/mseq"
)

// CrossProfile 是两个序列的周期互相关全位移画像。
type CrossProfile struct {
	NameA  string
	NameB  string
	N      int
	Values []int
}

// BuildCrossProfile 构造 a、b 两序列的互相关画像。
func BuildCrossProfile(nameA, nameB string, a, b *mseq.Sequence) (*CrossProfile, error) {
	if a.N != b.N {
		return nil, errLengthMismatch(a.N, b.N)
	}
	full, err := FullPeriodicCorrelation(a, b)
	if err != nil {
		return nil, err
	}
	return &CrossProfile{NameA: nameA, NameB: nameB, N: a.N, Values: full}, nil
}

// ValueSet 返回互相关去重取值集合（升序）。
func (c *CrossProfile) ValueSet() []int {
	return ValueSet(c.Values)
}

// MaxAbs 返回互相关绝对值峰值。
func (c *CrossProfile) MaxAbs() int {
	return maxAbs(c.Values)
}

// ZeroLag 返回零位移互相关。
func (c *CrossProfile) ZeroLag() int {
	if len(c.Values) == 0 {
		return 0
	}
	return c.Values[0]
}

// CrossMatrix 计算一族序列的两两互相关峰值，返回名称到数值的文本表。
func CrossMatrix(names []string, seqs []*mseq.Sequence) (string, error) {
	if len(names) != len(seqs) {
		return "", fmt.Errorf("名称与序列数量不一致: %d vs %d", len(names), len(seqs))
	}
	mat, err := CorrelationMatrix(seqs)
	if err != nil {
		return "", err
	}
	var b []byte
	for i := 0; i < len(names); i++ {
		row := fmt.Sprintf("%-8s", names[i])
		for j := 0; j < len(names); j++ {
			row += fmt.Sprintf(" %6d", mat[i][j])
		}
		b = append(b, row...)
		b = append(b, '\n')
	}
	return string(b), nil
}
