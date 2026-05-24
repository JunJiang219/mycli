package txtconv

import "fmt"

// Converter 文本格式转换器接口
type Converter interface {
	Convert(input []byte) ([]byte, error)
}

// NewConverter 工厂函数：根据源格式和目标格式返回对应的转换器
func NewConverter(from, to string) (Converter, error) {
	key := from + "->" + to
	switch key {
	case "markdown->html":
		return &MarkdownToHTML{}, nil
	case "json->yaml", "json->toml",
		"yaml->json", "yaml->toml",
		"toml->json", "toml->yaml":
		return &StructuredConverter{from: from, to: to}, nil
	default:
		return nil, fmt.Errorf("不支持的转换：%s -> %s（支持：json/yaml/toml 互转，markdown -> html）", from, to)
	}
}

// ExtensionsForFormat 返回指定格式对应的文件扩展名列表，用于目录批量过滤
func ExtensionsForFormat(format string) []string {
	switch format {
	case "json":
		return []string{".json"}
	case "yaml":
		return []string{".yaml", ".yml"}
	case "toml":
		return []string{".toml"}
	case "markdown", "md":
		return []string{".md", ".markdown"}
	default:
		return nil
	}
}
