# mycli

基于 Go 开发的多功能终端工具，支持图片处理、文本格式转换，批量处理自动并行。

## 快速开始

```bash
go build -o mycli .
```

## 功能一览

### 图片压缩

```bash
# 单文件，压缩质量 80
mycli image compress -i photo.jpg -o out.jpg -q 80

# 批量压缩目录，最大宽度 1920px，8 个并行 worker
mycli image compress -i ./photos/ -o ./out/ -q 75 --max-width 1920 -w 8
```

### 图片格式转换

```bash
# 单文件 PNG 转 JPEG
mycli image convert -i logo.png -f jpeg

# 批量转换整个目录为 PNG
mycli image convert -i ./icons/ -o ./png-icons/ -f png
```

### 文本格式转换

```bash
# JSON 转 YAML（自动识别源格式）
mycli text convert -i data.json -f yaml

# Markdown 转 HTML
mycli text convert -i readme.md -f html

# 批量转换目录（需显式指定 --from）
mycli text convert -i ./configs/ -o ./output/ --from json -f yaml
```

## 全局选项

| 选项 | 说明 |
|------|------|
| `-w, --workers N` | 并行 worker 数量，默认为 CPU 核心数 |
| `-v, --verbose` | 输出详细日志（debug 级别） |
| `--config FILE` | 指定配置文件路径 |

## 配置文件

将 `configs/example.yaml` 复制到 `$HOME/.mycli.yaml` 或项目目录下的 `.mycli.yaml`：

```yaml
workers: 0        # 0 = 自动取 CPU 核心数
image:
  compress:
    quality: 85
```

优先级：命令行 Flag > 环境变量 > 配置文件 > 默认值

## 项目结构

```
mycli/
├── cmd/              # CLI 命令层
├── internal/
│   ├── imgproc/      # 图片处理业务逻辑
│   ├── txtconv/      # 文本转换业务逻辑
│   └── common/       # 并行批处理工具
├── configs/          # 配置文件示例
└── doc/              # 架构与功能规格文档
```

详细设计见 [doc/architecture.md](doc/architecture.md)。
