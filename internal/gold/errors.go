package gold

import (
	"errors"
	"fmt"
)

// 领域错误哨兵值，供上层用 errors.Is 判断错误类别。
var (
	// ErrDegreeTooSmall 级数过小。
	ErrDegreeTooSmall = errors.New("级数太小")
	// ErrEmptyPoly 多项式为空。
	ErrEmptyPoly = errors.New("多项式为空")
	// ErrNotPrimitive 多项式不可本原。
	ErrNotPrimitive = errors.New("多项式不可本原")
	// ErrNotPreferredPair 两 m 序列不是优选对。
	ErrNotPreferredPair = errors.New("两 m 序列不是优选对")
	// ErrNoPreferredPair 该级数不存在优选对（4 的倍数）。
	ErrNoPreferredPair = errors.New("该级数不存在优选对")
)

// ConfigError 携带具体字段的领域错误。
type ConfigError struct {
	Field string
	Msg   string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("算例字段 %s 非法: %s", e.Field, e.Msg)
}

// Is 支持按哨兵错误匹配。
func (e *ConfigError) Is(target error) bool {
	return errors.Is(e.Unwrap(), target)
}

// Unwrap 返回底层原因。
func (e *ConfigError) Unwrap() error {
	return errors.New(e.Msg)
}

// NewConfigError 构造字段级错误。
func NewConfigError(field, format string, a ...any) error {
	return &ConfigError{Field: field, Msg: fmt.Sprintf(format, a...)}
}
