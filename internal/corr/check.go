package corr

import (
	"fmt"

	"gold-acf/internal/mseq"
)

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
	return nil
}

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

func CheckZeroLag(s *mseq.Sequence) error {
	if s.N == 0 {
		return errEmptySeq()
	}
	if s.Dot(s) != s.N {
		return fmt.Errorf("C(0) 违反码长恒等: 实测 %d, 期望 %d", s.Dot(s), s.N)
	}
	return nil
}

func contains(vals []int, target int) bool {
	for _, v := range vals {
		if v == target {
			return true
		}
	}
	return false
}
