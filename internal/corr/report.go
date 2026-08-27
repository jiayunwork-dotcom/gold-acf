package corr

import (
	"fmt"
	"strings"
)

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

func ThriceLine(n int) string {
	return fmt.Sprintf("Gold 三值集合 (n=%d): %s", n, ThriceString(n))
}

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

func VerdictOfACF(p *Profile, n int) string {
	set := p.SidelobeSet()
	for _, v := range set {
		if !IsThriceValue(n, v) {
			return fmt.Sprintf("旁瓣集合 %s 超出三值 %s", FormatValueSet(set), ThriceString(n))
		}
	}
	return fmt.Sprintf("旁瓣集合 %s 在三值 %s 内", FormatValueSet(set), ThriceString(n))
}
