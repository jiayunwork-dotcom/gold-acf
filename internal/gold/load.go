package gold

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// LoadConfig 从文件加载算例；路径为 "-" 时从标准输入读取。
func LoadConfig(path string) (*Config, error) {
	if path == "-" {
		return ReadConfig(os.Stdin)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取算例失败: %v", err)
	}
	return DecodeConfig(data)
}

// ReadConfig 从 reader 读取并解析算例 JSON。
func ReadConfig(r io.Reader) (*Config, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("读取算例失败: %v", err)
	}
	return DecodeConfig(data)
}

// Marshal 输出算例的规范 JSON 文本（缩进两空格）。
func (c *Config) Marshal() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// ValidateJSON 解析并执行完整校验，返回配置或错误。
// 与 Validate 不同，该入口把 JSON 语法错误与领域校验合并为一条链路。
func ValidateJSON(data []byte) (*Config, error) {
	c, err := DecodeConfig(data)
	if err != nil {
		return nil, fmt.Errorf("算例 JSON 非法: %v", err)
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}

// LoadOrStdin 统一入口：普通路径读文件，"-" 读标准输入。
func LoadOrStdin(path string) (*Config, error) {
	return LoadConfig(path)
}
