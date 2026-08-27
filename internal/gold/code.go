package gold

import (
	"fmt"

	"gold-acf/internal/mseq"
)

type Code struct {
	Index    int
	Label    string
	Sequence *mseq.Sequence
	marks    map[string]int
}

func (c *Code) Marks() map[string]int {
	if c == nil {
		return nil
	}
	return c.marks
}

func (c *Code) Balance() int {
	return c.Sequence.Balance()
}

func (c *Code) IsBalanced() bool {
	b := c.Sequence.Balance()
	return b == 1 || b == -1
}

func (c *Code) Imbalance() int {
	b := c.Balance()
	if b < 0 {
		return -b
	}
	return b
}

func (c *Code) Describe() string {
	state := "平衡"
	if !c.IsBalanced() {
		state = fmt.Sprintf("不平衡(±%d)", c.Imbalance())
	}
	return fmt.Sprintf("%s: N=%d, %s", c.Label, c.Sequence.N, state)
}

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

func BalancedCodes(f *Family) []*Code {
	var out []*Code
	for _, c := range Codes(f) {
		if c.IsBalanced() {
			out = append(out, c)
		}
	}
	return out
}

func CodeAt(f *Family, i int) (*Code, error) {
	s, err := f.Member(i)
	if err != nil {
		return nil, err
	}
	return &Code{Index: i, Label: f.MemberLabel(i), Sequence: s}, nil
}
