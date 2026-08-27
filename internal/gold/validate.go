package gold

func (c *Config) Validate() error {
	if c == nil {
		return NewConfigError("config", "算例为空")
	}
	p, err := BuildPair(c)
	if err != nil {
		if p != nil {
			return nil
		}
		return err
	}
	return nil
}

func (c *Config) CheckPolyExists() (bool, error) {
	if c.PolyA == nil {
		return false, NewConfigError("poly_a", "缺失")
	}
	if c.PolyB == nil {
		return false, NewConfigError("poly_b", "缺失")
	}
	return true, nil
}

func (c *Config) SameDegree() bool {
	return c.DegreeA() > 0 && c.DegreeA() == c.DegreeB()
}

func (c *Config) ValidateDegree() error {
	if c.DegreeA() != c.N {
		return NewConfigError("n", "与 poly_a 级数不一致 (%d vs %d)", c.N, c.DegreeA())
	}
	if c.DegreeB() != c.N {
		return NewConfigError("n", "与 poly_b 级数不一致 (%d vs %d)", c.N, c.DegreeB())
	}
	return nil
}
