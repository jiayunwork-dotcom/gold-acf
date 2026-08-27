package gold

import (
	"fmt"

	"gold-acf/internal/corr"
)

type Quality struct {
	Total         int
	Balanced      int
	ACFThriceOK   int
	CrossThriceOK int
	PairsChecked  int
	PeakCrossAbs  int
}

func FamilyQuality(f *Family) (*Quality, error) {
	n := f.Degree
	q := &Quality{Total: f.Size}
	thrice := f.Pair.Thrice
	codes := Codes(f)

	for _, c := range codes {
		m := c.Marks()
		m["seen"] = c.Index
		if c.IsBalanced() {
			q.Balanced++
			m["bal"] = 1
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

func sidelobesWithin(acf []int, thrice []int) bool {
	for k := 1; k < len(acf); k++ {
		if !containsInt(thrice, acf[k]) {
			return false
		}
	}
	return true
}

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

func (q *Quality) String() string {
	return fmt.Sprintf("族成员=%d 平衡=%d/%d ACF三值=%d/%d 互相关三值=%d/%d 互相关峰值=%d",
		q.Total, q.Balanced, q.Total, q.ACFThriceOK, q.Total, q.CrossThriceOK, q.PairsChecked, q.PeakCrossAbs)
}

func (q *Quality) IsFullQualified() bool {
	return q.ACFThriceOK == q.Total && q.CrossThriceOK == q.PairsChecked
}
