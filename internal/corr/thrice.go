package corr

import "sort"

func GoldThriceValues(n int) ([]int, bool) {
	if n < 3 {
		return nil, false
	}
	var t int
	if n%2 == 1 {
		t = (1 << uint((n+1)/2)) + 1
	} else {
		if n%4 == 0 {
			return nil, false
		}
		t = (1 << uint((n+2)/2)) + 1
	}
	vals := []int{-1, -t, t - 2}
	sort.Ints(vals)
	return vals, true
}

func BoundT(n int) (int, bool) {
	vals, ok := GoldThriceValues(n)
	if !ok || len(vals) == 0 {
		return 0, false
	}
	return vals[len(vals)-1] + 2, true
}

func IsThriceValue(n, v int) bool {
	vals, ok := GoldThriceValues(n)
	if !ok {
		return false
	}
	for _, x := range vals {
		if x == v {
			return true
		}
	}
	return false
}

func ThriceString(n int) string {
	vals, ok := GoldThriceValues(n)
	if !ok {
		return "(无优选对: n 为 4 的倍数或过小)"
	}
	return FormatValueSet(vals)
}

func HasPreferredPair(n int) bool {
	_, ok := GoldThriceValues(n)
	return ok
}
