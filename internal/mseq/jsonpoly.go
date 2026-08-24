package mseq

import (
	"encoding/json"
	"fmt"
)

// ParseJSONPoly 从 json.RawMessage 解析幂指数数组为 Polynomial。
//
// 支持两种输入：
//   - 数组：[7,3,0]
//   - 字符串："x^7+x^3+1"
//
// 数组为空或字段缺失时返回"多项式为空"错误。
func ParseJSONPoly(raw json.RawMessage) (*Polynomial, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("多项式为空")
	}
	trimmed := []byte(trimSpace(raw))
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("多项式为空")
	}
	switch trimmed[0] {
	case '[':
		var exps []int
		if err := json.Unmarshal(trimmed, &exps); err != nil {
			return nil, fmt.Errorf("多项式幂指数解析失败: %v", err)
		}
		return ParsePolynomial(exps)
	case '"':
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, fmt.Errorf("多项式字符串解析失败: %v", err)
		}
		return ParsePolynomialString(s)
	default:
		return nil, fmt.Errorf("多项式格式非法: 需要幂指数数组或多项式字符串")
	}
}

// trimSpace 去掉 JSON 片段首尾空白。
func trimSpace(raw []byte) string {
	i, j := 0, len(raw)
	for i < j && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r') {
		i++
	}
	for j > i && (raw[j-1] == ' ' || raw[j-1] == '\t' || raw[j-1] == '\n' || raw[j-1] == '\r') {
		j--
	}
	return string(raw[i:j])
}

// MarshalJSON 把多项式编码为幂指数数组。
func (p *Polynomial) MarshalJSON() ([]byte, error) {
	if p == nil {
		return []byte("null"), nil
	}
	return json.Marshal(p.Exponents)
}

// UnmarshalJSON 解析 JSON 里的多项式字段。
func (p *Polynomial) UnmarshalJSON(data []byte) error {
	q, err := ParseJSONPoly(data)
	if err != nil {
		return err
	}
	p.Degree = q.Degree
	p.Exponents = q.Exponents
	return nil
}
