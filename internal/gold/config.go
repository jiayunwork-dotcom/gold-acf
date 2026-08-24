// Package gold 实现 Gold 码族的构造、优选对判定与核算报表。
//
// 用户以 JSON 给出两个 m 序列本原多项式（可附循环移位与 LFSR 初态），
// 本包校验级数、本原性、优选对关系，生成 Gold 族（2^n+1 个码字），
// 并核算周期自相关旁瓣与互相关的三值合格性。
package gold

import (
	"encoding/json"

	"gold-acf/internal/mseq"
)

// Config 是一个 Gold 码核算算例。
//
// PolyA / PolyB 为两个 m 序列的本原多项式（幂指数数组或字符串），
// ShiftA / ShiftB 为各自基准循环移位，SeedA / SeedB 为 LFSR 初态
// （缺省 1）。N 必须与多项式级数一致。
type Config struct {
	Name   string            `json:"name"`
	N      int               `json:"n"`
	PolyA  *mseq.Polynomial  `json:"poly_a"`
	PolyB  *mseq.Polynomial  `json:"poly_b"`
	ShiftA int               `json:"shift_a,omitempty"`
	ShiftB int               `json:"shift_b,omitempty"`
	SeedA  uint64            `json:"seed_a,omitempty"`
	SeedB  uint64            `json:"seed_b,omitempty"`
	Notes  []string          `json:"notes,omitempty"`
}

// DecodeConfig 从字节流解析算例 JSON。
func DecodeConfig(data []byte) (*Config, error) {
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	c.applyDefaults()
	return &c, nil
}

// applyDefaults 填充缺省值：初态默认 1，移位默认 0。
func (c *Config) applyDefaults() {
	if c.SeedA == 0 {
		c.SeedA = 1
	}
	if c.SeedB == 0 {
		c.SeedB = 1
	}
}

// DegreeA 返回第一个多项式级数；缺失时为 0。
func (c *Config) DegreeA() int {
	if c.PolyA == nil {
		return 0
	}
	return c.PolyA.Degree
}

// DegreeB 返回第二个多项式级数；缺失时为 0。
func (c *Config) DegreeB() int {
	if c.PolyB == nil {
		return 0
	}
	return c.PolyB.Degree
}
