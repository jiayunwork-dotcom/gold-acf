package corr

import "sort"

// GoldThriceValues 返回 n 级 Gold 码的周期互相关三值集合。
//
// 三值由黄金对特性决定：
//   - n 奇数：  t = 2^((n+1)/2) + 1，三值为 {-1, -t, t-2}
//   - n 偶数：  t = 2^((n+2)/2) + 1，三值为 {-1, -t, t-2}
//     （此时要求 n 不是 4 的倍数）
//   - n 是 4 的倍数：不存在优选对，返回 ok=false。
//
// 三值集合把除零位移 ACF 外的所有旁瓣与互相关钉死在这三个整数上，
// 这是扩频序列优选对判定的判据。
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

// BoundT 返回三值集合中的非平凡峰值 t。
func BoundT(n int) (int, bool) {
	vals, ok := GoldThriceValues(n)
	if !ok || len(vals) == 0 {
		return 0, false
	}
	return vals[len(vals)-1] + 2, true
}

// IsThriceValue 报告 v 是否落在 n 级 Gold 三值集合内。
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

// ThriceString 返回三值集合的文本表示。
func ThriceString(n int) string {
	vals, ok := GoldThriceValues(n)
	if !ok {
		return "(无优选对: n 为 4 的倍数或过小)"
	}
	return FormatValueSet(vals)
}

// HasPreferredPair 报告级数 n 是否存在 Gold 优选对。
func HasPreferredPair(n int) bool {
	_, ok := GoldThriceValues(n)
	return ok
}
