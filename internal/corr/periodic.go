// Package corr 实现 Gold 码与 m 序列的周期相关核算。
//
// 周期相关定义为 C(k) = Σ_{i=0}^{N-1} s_i · t_{(i+k) mod N}，
// 下标按码长 N 循环取模。它区别于线性（非周期）相关：线性相关在
// 窗口末尾不折回，会破坏 Gold 码的三值旁瓣特性。
//
// 本包提供 ACF / 互相关的全位移计算、Gold 三值集合的构造、
// 三值合格性校验与旁瓣统计。
package corr

import (
	"gold-acf/internal/mseq"
)

// PeriodicCorrelation 计算两序列在位移 k 处的周期相关。
//
// C(k) = Σ a[i]·b[(i+k) mod N]。两序列长度必须相等。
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
	return takeAcfLive(sum), nil
}

// FullPeriodicCorrelation 返回全部 N 个位移的周期相关值。
// 结果按下标 0..N-1 排列，其中第 0 项是零位移相关。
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

// CorrelationMatrix 计算一组序列两两之间的周期相关峰值。
// 返回对称矩阵，对角线是各序列的 C(0)。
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

// maxAbs 返回切片绝对值最大值。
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
