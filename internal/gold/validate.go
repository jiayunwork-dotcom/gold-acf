package gold

// Validate 执行算例的完整领域校验（与 BuildPair 共享校验链）。
// 只返回错误，不保留构建结果，供仅需校验的场景使用。
func (c *Config) Validate() error {
	if c == nil {
		return NewConfigError("config", "算例为空")
	}
	_, err := BuildPair(c)
	return err
}

// CheckPolyExists 报告两个多项式字段是否都已给出。
func (c *Config) CheckPolyExists() (bool, error) {
	if c.PolyA == nil {
		return false, NewConfigError("poly_a", "缺失")
	}
	if c.PolyB == nil {
		return false, NewConfigError("poly_b", "缺失")
	}
	return true, nil
}

// SameDegree 报告两个多项式级数是否一致。
func (c *Config) SameDegree() bool {
	return c.DegreeA() > 0 && c.DegreeA() == c.DegreeB()
}

// ValidateDegree 校验配置级数与多项式级数一致。
func (c *Config) ValidateDegree() error {
	if c.DegreeA() != c.N {
		return NewConfigError("n", "与 poly_a 级数不一致 (%d vs %d)", c.N, c.DegreeA())
	}
	if c.DegreeB() != c.N {
		return NewConfigError("n", "与 poly_b 级数不一致 (%d vs %d)", c.N, c.DegreeB())
	}
	return nil
}
