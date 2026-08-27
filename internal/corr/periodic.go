package corr

import (
	"gold-acf/internal/mseq"
)

func PeriodicCorrelation(a, b *mseq.Sequence, k int) (int, error) {
	if a.N != b.N {
		return 0, errLengthMismatch(a.N, b.N)
	}
	if a.N == 0 {
		return 0, errEmptySeq()
	}
	sum := 0
	for i := 0; i < a.N; i++ {
		sum += int(a.Chips[i]) * int(b.At(i+k))
	}
	return sum, nil
}

func FullPeriodicCorrelation(a, b *mseq.Sequence) ([]int, error) {
	if a.N != b.N {
		return nil, errLengthMismatch(a.N, b.N)
	}
	if a.N == 0 {
		return nil, errEmptySeq()
	}
	out := make([]int, a.N)
	for k := 0; k < a.N; k++ {
		v, err := PeriodicCorrelation(a, b, k)
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

func CorrelationMatrix(seqs []*mseq.Sequence) ([][]int, error) {
	m := len(seqs)
	mat := make([][]int, m)
	for i := 0; i < m; i++ {
		mat[i] = make([]int, m)
		for j := 0; j < m; j++ {
			if j < i {
				mat[i][j] = mat[j][i]
				continue
			}
			if i == j {
				mat[i][j] = seqs[i].N
				continue
			}
			full, err := FullPeriodicCorrelation(seqs[i], seqs[j])
			if err != nil {
				return nil, err
			}
			mat[i][j] = maxAbs(full)
		}
	}
	return mat, nil
}

func maxAbs(vals []int) int {
	if len(vals) == 0 {
		return 0
	}
	m := 0
	for _, v := range vals {
		if v < 0 {
			v = -v
		}
		if v > m {
			m = v
		}
	}
	return m
}
