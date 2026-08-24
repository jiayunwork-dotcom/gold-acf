package gold

import (
	"fmt"

	"gold-acf/internal/mseq"
)

// Code 是族内单个 Gold 码字的封装。
type Code struct {
	Index    int
	Label    string
	Sequence *mseq.Sequence
}

// Balance 返回码字码片之和。
func (c *Code) Balance() int {
	return c.Sequence.Balance()
}

// IsBalanced 报告码字是否平衡（±1 个数之差为 ±1）。
// 平衡码在同步检测中不产生直流偏置。
func (c *Code) IsBalanced() bool {
	b := c.Sequence.Balance()
	return b == 1 || b == -1
}

// Imbalance 返回不平衡度 |Σ chips|。
func (c *Code) Imbalance() int {
	b := c.Balance()
	if b < 0 {
		return -b
	}
	return b
}

// Describe 返回码字摘要。
func (c *Code) Describe() string {
	state := "平衡"
	if !c.IsBalanced() {
		state = fmt.Sprintf("不平衡(±%d)", c.Imbalance())
	}
	return fmt.Sprintf("%s: N=%d, %s", c.Label, c.Sequence.N, state)
}

// Codes 把族成员批量封装为 Code 列表。
func Codes(f *Family) []*Code {
	out := make([]*Code, 0, len(f.Members))
	for i, s := range f.Members {
		out = append(out, &Code{
			Index:    i,
			Label:    f.MemberLabel(i),
			Sequence: s,
		})
	}
	return out
}

// BalancedCodes 返回族中所有平衡码字。
func BalancedCodes(f *Family) []*Code {
	var out []*Code
	for _, c := range Codes(f) {
		if c.IsBalanced() {
			out = append(out, c)
		}
	}
	return out
}

// CodeAt 返回第 i 个族成员封装。
func CodeAt(f *Family, i int) (*Code, error) {
	s, err := f.Member(i)
	if err != nil {
		return nil, err
	}
	return &Code{Index: i, Label: f.MemberLabel(i), Sequence: s}, nil
}
