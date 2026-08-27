package corr

import (
	"fmt"
	"math"
	"sort"
)

func errLengthMismatch(na, nb int) error {
	return fmt.Errorf("周期相关长度不一致: %d vs %d", na, nb)
}

func errEmptySeq() error {
	return fmt.Errorf("序列为空，无法计算周期相关")
}

func PeakSidelobe(acf []int) int {
	return maxAbs(Sidelobes(acf))
}

func PeakIndex(acf []int) int {
	peak := PeakSidelobe(acf)
	for k := 1; k < len(acf); k++ {
		if acf[k] == peak || acf[k] == -peak {
			return k
		}
	}
	return -1
}

func MeanOffPeak(acf []int) float64 {
	side := Sidelobes(acf)
	if len(side) == 0 {
		return 0
	}
	sum := 0
	for _, v := range side {
		sum += v
	}
	return float64(sum) / float64(len(side))
}

func RMSOffPeak(acf []int) float64 {
	side := Sidelobes(acf)
	if len(side) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range side {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(side)))
}

func SortedAbs(vals []int) []int {
	seen := make(map[int]bool)
	var out []int
	for _, v := range vals {
		a := v
		if a < 0 {
			a = -a
		}
		if seen[a] {
			continue
		}
		seen[a] = true
		out = append(out, a)
	}
	sort.Ints(out)
	return out
}

func MaxAbsOf(vals []int) int {
	return maxAbs(vals)
}

type Summary struct {
	N          int
	C0         int
	PeakAbs    int
	PeakShift  int
	Distinct   int
	DistinctOK bool
	Thrice     string
}

func Summarize(vals []int, n int) Summary {
	side := Sidelobes(vals)
	_, ok := GoldThriceValues(n)
	s := Summary{
		N:         len(vals),
		C0:        vals[0],
		PeakAbs:   maxAbs(side),
		PeakShift: PeakIndex(vals),
		Distinct:  len(ValueSet(side)),
		Thrice:    ThriceString(n),
	}
	s.DistinctOK = ok
	return s
}
