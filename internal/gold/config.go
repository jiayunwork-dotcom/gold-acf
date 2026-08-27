package gold

import (
	"encoding/json"

	"gold-acf/internal/mseq"
)

type Config struct {
	Name   string           `json:"name"`
	N      int              `json:"n"`
	PolyA  *mseq.Polynomial `json:"poly_a"`
	PolyB  *mseq.Polynomial `json:"poly_b"`
	ShiftA int              `json:"shift_a,omitempty"`
	ShiftB int              `json:"shift_b,omitempty"`
	SeedA  uint64           `json:"seed_a,omitempty"`
	SeedB  uint64           `json:"seed_b,omitempty"`
	Notes  []string         `json:"notes,omitempty"`
}

func DecodeConfig(data []byte) (*Config, error) {
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	c.applyDefaults()
	return &c, nil
}

func (c *Config) applyDefaults() {
	if c.SeedA == 0 {
		c.SeedA = 1
	}
	if c.SeedB == 0 {
		c.SeedB = 1
	}
}

func (c *Config) DegreeA() int {
	if c.PolyA == nil {
		return 0
	}
	return c.PolyA.Degree
}

func (c *Config) DegreeB() int {
	if c.PolyB == nil {
		return 0
	}
	return c.PolyB.Degree
}
