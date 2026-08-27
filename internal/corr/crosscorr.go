package corr

import (
	"fmt"

	"gold-acf/internal/mseq"
)

type CrossProfile struct {
	NameA  string
	NameB  string
	N      int
	Values []int
}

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

func (c *CrossProfile) ValueSet() []int {
	return ValueSet(c.Values)
}

func (c *CrossProfile) MaxAbs() int {
	return maxAbs(c.Values)
}

func (c *CrossProfile) ZeroLag() int {
	if len(c.Values) == 0 {
		return 0
	}
	return c.Values[0]
}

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
