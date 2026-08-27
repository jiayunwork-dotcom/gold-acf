package gold

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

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

func ReadConfig(r io.Reader) (*Config, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("读取算例失败: %v", err)
	}
	return DecodeConfig(data)
}

func (c *Config) Marshal() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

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

func LoadOrStdin(path string) (*Config, error) {
	return LoadConfig(path)
}
