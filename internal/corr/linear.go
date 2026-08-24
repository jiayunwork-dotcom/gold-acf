package corr

import (
	"strconv"

	"gold-acf/internal/mseq"
)

// LinearCorrelation 计算两序列在位移 k 处的线性（非周期）相关。
//
// L(k) = Σ_{i=0}^{N-1-k} a[i]·b[i+k]，只在有效重叠区间求和，
// 窗口末端不折回。线性相关是相关分析的对照定义，它不满足循环
// 一致性，因此不能用于 Gold 码周期三值的判定。
//
// 正确核算必须使用 PeriodicCorrelation（周期相关）；本函数只用于
// 文档对照与教学校验。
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

// FullLinearCorrelation 返回全部位移的线性相关值。
// 负位移与正位移不对称，这里只列 k=0..N-1 的上三角位移。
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

// PeriodicIsZeroLagPeak 报告周期相关在零位移处是否取到唯一峰值。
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

// errInvalidShift 构造位移越界错误。
func errInvalidShift(k, n int) error {
	return &shiftError{shift: k, n: n}
}

// errInvalidShiftText 是位移越界错误的文案生成。
func errInvalidShiftText(k, n int) string {
	return "相关位移越界: " + strconv.Itoa(k) + " (序列长度 " + strconv.Itoa(n) + ")"
}

// shiftError 表示相关位移越界。
type shiftError struct {
	shift int
	n     int
}

func (e *shiftError) Error() string {
	return errInvalidShiftText(e.shift, e.n)
}
