# 文本格式转换功能规格

> 对应代码：`internal/txtconv/` + `cmd/text.go`

## 支持的转换路径

| 源格式 | 目标格式 | 状态 |
|--------|----------|------|
| JSON | YAML | ✅ |
| JSON | TOML | ✅ |
| YAML | JSON | ✅ |
| YAML | TOML | ✅ |
| TOML | JSON | ✅ |
| TOML | YAML | ✅ |
| Markdown | HTML | ✅ |

## 子命令：`text convert`

### 参数

| Flag | 简写 | 默认值 | 说明 |
|------|------|--------|------|
| `--input` | `-i` | 必填 | 输入文件或目录 |
| `--output` | `-o` | 同输入路径 | 输出文件或目录 |
| `--from` | — | 自动推断 | 源格式（单文件时可从扩展名自动识别） |
| `--format` | `-f` | 必填 | 目标格式 |

### 格式自动识别规则（`--from` 省略时）

| 扩展名 | 识别为 |
|--------|--------|
| `.json` | json |
| `.yaml` `.yml` | yaml |
| `.toml` | toml |
| `.md` `.markdown` | markdown |

目录批量模式必须显式指定 `--from`，因为无法从目录名推断格式。

### 示例

```bash
# 单文件，自动识别源格式
mycli text convert -i data.json -f yaml

# Markdown 转 HTML
mycli text convert -i readme.md -f html

# 批量转换目录（必须指定 --from）
mycli text convert -i ./configs/ -o ./output/ --from json -f yaml

# 指定输出目录，8 个 worker 并行
mycli text convert -i ./configs/ -o ./output/ --from yaml -f json -w 8
```

## 核心实现细节

### 接口与工厂（converter.go）

- `Converter` 接口只有一个方法：`Convert([]byte) ([]byte, error)`
- `NewConverter(from, to string)` 工厂函数负责选择实现，新增转换路径只需在 switch 中加 case

### 结构化数据互转（structured.go）

转换采用**两段式**：源格式 → `any`（通用 map）→ 目标格式

```
JSON bytes  ──unmarshal──▶  any  ──marshal──▶  YAML bytes
YAML bytes  ──unmarshal──▶  any  ──marshal──▶  TOML bytes
...
```

- JSON：标准库 `encoding/json`
- YAML：`gopkg.in/yaml.v3`
- TOML：`github.com/BurntSushi/toml`

### Markdown 转 HTML（markup.go）

- 使用 `github.com/yuin/goldmark`，符合 CommonMark 规范
- 输出为 HTML 片段（无 `<html><body>` 包装），适合嵌入使用
- goldmark 支持插件扩展（GFM 表格、语法高亮等），后续可按需开启

### 输出文件路径处理

- 输出文件扩展名由 `replaceExt(path, format)` 自动替换
- 例：`data.json` 转 yaml → 输出 `data.yaml`

## 注意事项

1. **TOML 不支持顶层数组**：TOML 规范要求根节点必须是 map，因此 JSON/YAML 中顶层为数组的文件无法转为 TOML
2. **数值类型精度**：JSON 数字经 `any` 中转时默认解析为 `float64`，转 TOML/YAML 时会保留小数点
3. **Markdown 输出为片段**：如需完整 HTML 页面，可在 cmd 层包裹 `<html>` 模板

## 后续扩展路线

| 计划 | 说明 |
|------|------|
| CSV ↔ JSON | 新增 `CSVConverter` 实现 `Converter` 接口 |
| XML ↔ JSON | 同上 |
| Markdown → PDF | 可借助外部工具（pandoc）或 go-pdf 库 |
| 编码转换（UTF-8 ↔ GBK） | 新增 `EncodingConverter`，使用 `golang.org/x/text/encoding` |
| GFM 扩展（表格/任务列表） | goldmark 启用 `extension.GFM` 插件 |
