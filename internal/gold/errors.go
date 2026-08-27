package gold

import (
	"errors"
	"fmt"
)

var (
	ErrDegreeTooSmall   = errors.New("级数太小")
	ErrEmptyPoly        = errors.New("多项式为空")
	ErrNotPrimitive     = errors.New("多项式不可本原")
	ErrNotPreferredPair = errors.New("两 m 序列不是优选对")
	ErrNoPreferredPair  = errors.New("该级数不存在优选对")
)

type ConfigError struct {
	Field string
	Msg   string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("算例字段 %s 非法: %s", e.Field, e.Msg)
}

func (e *ConfigError) Is(target error) bool {
	return errors.Is(e.Unwrap(), target)
}

func (e *ConfigError) Unwrap() error {
	return errors.New(e.Msg)
}

func NewConfigError(field, format string, a ...any) error {
	return &ConfigError{Field: field, Msg: fmt.Sprintf(format, a...)}
}
