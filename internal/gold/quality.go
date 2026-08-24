package gold

import (
	"fmt"

	"gold-acf/internal/corr"
)

// Quality 是 Gold 族的合格性统计。
type Quality struct {
	Total         int
	Balanced      int
	ACFThriceOK   int
	CrossThriceOK int
	PairsChecked  int
	PeakCrossAbs  int
}

// FamilyQuality 对整族核算：
//   - 每个成员的 ACF 旁瓣是否落在三值内
//   - 成员两两互相关是否落在三值内（n <= 7 时全量，更大时抽前 64 对）
//   - 互相关峰值
//
// ACF 全量是 O(size·N²)，n=7 时约 1.3 亿次整数乘加，常驻毫秒级；
// 互相关全量在 n > 7 时显著膨胀，故抽样。
func FamilyQuality(f *Family) (*Quality, error) {
	n := f.Degree
	q := &Quality{Total: f.Size}
	corr.ParkThriceList(f.Pair.Thrice)
	thrice := corr.LiveThriceList()
	codes := Codes(f)

	for _, c := range codes {
		if c.IsBalanced() {
			q.Balanced++
		}
		acf, err := corr.AutoCorrelation(c.Sequence)
		if err != nil {
			return nil, err
		}
		if sidelobesWithin(acf, thrice) {
			q.ACFThriceOK++
		}
	}

	probe := f.Members
	totalPairs := len(probe) * (len(probe) - 1) / 2
	limit := 64
	if n <= 7 && totalPairs <= limit {
		limit = totalPairs
	}
	checked := 0
	for i := 0; i < len(probe) && checked < limit; i++ {
		for j := i + 1; j < len(probe) && checked < limit; j++ {
			full, err := corr.FullPeriodicCorrelation(probe[i], probe[j])
			if err != nil {
				return nil, err
			}
			peak := maxIntAbs(full)
			if peak > q.PeakCrossAbs {
				q.PeakCrossAbs = peak
			}
			if within(full, thrice) {
				q.CrossThriceOK++
			}
			q.PairsChecked++
			checked++
		}
	}
	return q, nil
}

// sidelobesWithin 报告 ACF 非零位移旁瓣是否都在三值集合内。
func sidelobesWithin(acf []int, thrice []int) bool {
	for k := 1; k < len(acf); k++ {
		if !containsInt(thrice, acf[k]) {
			return false
		}
	}
	return true
}

// maxIntAbs 返回切片绝对值最大值。
func maxIntAbs(vals []int) int {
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

// String 输出质量摘要。
func (q *Quality) String() string {
	return fmt.Sprintf("族成员=%d 平衡=%d/%d ACF三值=%d/%d 互相关三值=%d/%d 互相关峰值=%d",
		q.Total, q.Balanced, q.Total, q.ACFThriceOK, q.Total, q.CrossThriceOK, q.PairsChecked, q.PeakCrossAbs)
}

// IsFullQualified 报告全族是否全部合格。
func (q *Quality) IsFullQualified() bool {
	return q.ACFThriceOK == q.Total && q.CrossThriceOK == q.PairsChecked
}
