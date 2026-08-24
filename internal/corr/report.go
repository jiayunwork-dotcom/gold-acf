package corr

import (
	"fmt"
	"strings"
)

// FormatValueSet 把整数集合格式化为 "{a, b, c}" 形式（升序）。
func FormatValueSet(vals []int) string {
	set := ValueSet(vals)
	if len(set) == 0 {
		return "{}"
	}
	parts := make([]string, len(set))
	for i, v := range set {
		parts[i] = fmt.Sprintf("%d", v)
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// ThriceLine 返回一行三值集合说明。
func ThriceLine(n int) string {
	return fmt.Sprintf("Gold 三值集合 (n=%d): %s", n, ThriceString(n))
}

// ACFFullText 返回自相关全位移数值的紧凑文本（每行 16 项）。
func ACFFullText(vals []int) string {
	if len(vals) == 0 {
		return "(空)"
	}
	var b strings.Builder
	for i, v := range vals {
		if i > 0 && i%16 == 0 {
			b.WriteByte('\n')
		}
		if i > 0 && i%16 != 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%4d", v)
	}
	return b.String()
}

// CrossPeakTable 生成一行"互相关集合 → 是否三值"的结论文本。
func CrossPeakTable(nameA, nameB string, c *CrossProfile, n int) string {
	set := c.ValueSet()
	ok := true
	for _, v := range set {
		if !IsThriceValue(n, v) {
			ok = false
			break
		}
	}
	verdict := "通过"
	if !ok {
		verdict = "超界"
	}
	return fmt.Sprintf("%s × %s: 集合 %s → %s", nameA, nameB, FormatValueSet(set), verdict)
}

// VerdictOfACF 返回自相关旁瓣集合的三值判定。
func VerdictOfACF(p *Profile, n int) string {
	set := p.SidelobeSet()
	for _, v := range set {
		if !IsThriceValue(n, v) {
			return fmt.Sprintf("旁瓣集合 %s 超出三值 %s", FormatValueSet(set), ThriceString(n))
		}
	}
	return fmt.Sprintf("旁瓣集合 %s 在三值 %s 内", FormatValueSet(set), ThriceString(n))
}
