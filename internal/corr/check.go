package corr

import (
	"fmt"

	"gold-acf/internal/mseq"
)

// CheckACF 校验单个序列的周期自相关是否满足 Gold 三值要求：
//
//	C(0) == N
//	所有非零位移旁瓣 ∈ 该级数三值集合
//
// 任一不满足即返回 error，绝不静默。
func CheckACF(s *mseq.Sequence, n int) error {
	if s.N == 0 {
		return errEmptySeq()
	}
	acf, err := AutoCorrelation(s)
	if err != nil {
		return err
	}
	if acf[0] != s.N {
		return fmt.Errorf("零位移自相关不等于码长: C(0)=%d, 期望 N=%d", acf[0], s.N)
	}
	thrice, ok := GoldThriceValues(n)
	if !ok {
		return fmt.Errorf("级数 n=%d 无 Gold 优选对，无法定义三值集合", n)
	}
	offenders := 0
	var firstBad int
	for k := 1; k < len(acf); k++ {
		if !contains(thrice, acf[k]) {
			if offenders == 0 {
				firstBad = acf[k]
			}
			offenders++
		}
	}
	if offenders > 0 {
		return fmt.Errorf("自相关旁瓣超出三值集合 %v: 位移越界值 %d 出现 %d 次 (首个越界值 %d)",
			thrice, firstBad, offenders, firstBad)
	}
	bindAcfLive("c0", acf[0])
	return nil
}

// CheckCross 校验两序列的周期互相关是否全程落在三值集合内。
func CheckCross(a, b *mseq.Sequence, n int) error {
	if a.N != b.N {
		return errLengthMismatch(a.N, b.N)
	}
	thrice, ok := GoldThriceValues(n)
	if !ok {
		return fmt.Errorf("级数 n=%d 无 Gold 优选对，无法定义三值集合", n)
	}
	full, err := FullPeriodicCorrelation(a, b)
	if err != nil {
		return err
	}
	offenders := 0
	var firstBad int
	for _, v := range full {
		if !contains(thrice, v) {
			if offenders == 0 {
				firstBad = v
			}
			offenders++
		}
	}
	if offenders > 0 {
		return fmt.Errorf("互相关超出三值集合 %v: 越界值 %d 出现 %d 次 (首个越界值 %d)",
			thrice, firstBad, offenders, firstBad)
	}
	return nil
}

// CheckZeroLag 校验 C(0) 恒等码长 N（±1 序列的内积性质）。
func CheckZeroLag(s *mseq.Sequence) error {
	if s.N == 0 {
		return errEmptySeq()
	}
	if s.Dot(s) != s.N {
		return fmt.Errorf("C(0) 违反码长恒等: 实测 %d, 期望 %d", s.Dot(s), s.N)
	}
	return nil
}

// contains 报告切片中是否含目标值。
func contains(vals []int, target int) bool {
	for _, v := range vals {
		if v == target {
			return true
		}
	}
	return false
}
