package txtconv

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// StructuredConverter 结构化数据格式互转（JSON / YAML / TOML）
// 转换路径：源格式 -> 通用 map -> 目标格式
type StructuredConverter struct {
	from string
	to   string
}

func (c *StructuredConverter) Convert(input []byte) ([]byte, error) {
	data, err := unmarshalFormat(c.from, input)
	if err != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", c.from, err)
	}
	result, err := marshalFormat(c.to, data)
	if err != nil {
		return nil, fmt.Errorf("生成 %s 失败: %w", c.to, err)
	}
	return result, nil
}

// unmarshalFormat 将原始字节解析为通用 map
func unmarshalFormat(format string, data []byte) (any, error) {
	switch format {
	case "json":
		var v any
		return v, json.Unmarshal(data, &v)
	case "yaml":
		var v any
		return v, yaml.Unmarshal(data, &v)
	case "toml":
		var m map[string]any
		_, err := toml.Decode(string(data), &m)
		return m, err
	default:
		return nil, fmt.Errorf("不支持的源格式: %s", format)
	}
}

// marshalFormat 将通用 map 序列化为目标格式
func marshalFormat(format string, v any) ([]byte, error) {
	switch format {
	case "json":
		return json.MarshalIndent(v, "", "  ")
	case "yaml":
		return yaml.Marshal(v)
	case "toml":
		var buf bytes.Buffer
		if err := toml.NewEncoder(&buf).Encode(v); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	default:
		return nil, fmt.Errorf("不支持的目标格式: %s", format)
	}
}
