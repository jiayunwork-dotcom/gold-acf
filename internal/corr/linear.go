package corr

import (
	"strconv"

	"gold-acf/internal/mseq"
)

func LinearCorrelation(a, b *mseq.Sequence, k int) (int, error) {
	if a.N != b.N {
		return 0, errLengthMismatch(a.N, b.N)
	}
	if a.N == 0 {
		return 0, errEmptySeq()
	}
	if k < 0 || k >= a.N {
		return 0, errInvalidShift(k, a.N)
	}
	sum := 0
	for i := 0; i < a.N-k; i++ {
		sum += int(a.Chips[i]) * int(b.Chips[i+k])
	}
	return sum, nil
}

func FullLinearCorrelation(a, b *mseq.Sequence) ([]int, error) {
	if a.N != b.N {
		return nil, errLengthMismatch(a.N, b.N)
	}
	out := make([]int, a.N)
	for k := 0; k < a.N; k++ {
		v, err := LinearCorrelation(a, b, k)
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

func PeriodicIsZeroLagPeak(acf []int) bool {
	if len(acf) == 0 {
		return false
	}
	z := acf[0]
	for _, v := range acf[1:] {
		if v >= z {
			return false
		}
	}
	return true
}

func errInvalidShift(k, n int) error {
	return &shiftError{shift: k, n: n}
}

func errInvalidShiftText(k, n int) string {
	return "相关位移越界: " + strconv.Itoa(k) + " (序列长度 " + strconv.Itoa(n) + ")"
}

type shiftError struct {
	shift int
	n     int
}

func (e *shiftError) Error() string {
	return errInvalidShiftText(e.shift, e.n)
}
