# mycli 架构设计文档

> 本文档记录项目整体架构决策，供后续开发迭代使用。

## 技术栈

| 组件 | 选型 | 用途 |
|------|------|------|
| CLI 框架 | cobra v1 | 命令解析、子命令树、Flag 管理 |
| 配置管理 | viper v1 | YAML 配置文件 + 环境变量 + Flag 绑定 |
| 日志 | slog（标准库） | 结构化日志，支持 debug/info/warn/error |
| 图片处理 | disintegration/imaging | 纯 Go，无 CGo，跨平台编译无障碍 |
| Markdown 转换 | yuin/goldmark | CommonMark 规范，可插件扩展 |
| YAML | gopkg.in/yaml.v3 | 官方推荐版本 |
| TOML | BurntSushi/toml | Go 社区事实标准 |

## 目录结构

```
mycli/
├── main.go                        # 入口，调用 cmd.Execute()
├── cmd/                           # Cobra 命令层（只做参数解析和调度）
│   ├── root.go                    # 根命令，初始化 Viper + slog，定义全局 Flag
│   ├── image.go                   # mycli image compress / convert
│   └── text.go                    # mycli text convert
├── internal/                      # 业务逻辑层（不依赖 CLI 框架）
│   ├── imgproc/                   # 图片处理（package imgproc）
│   │   ├── processor.go           # Processor 接口 + Options + 共享工具函数
│   │   ├── compress.go            # 质量压缩实现
│   │   └── convert.go             # 格式转换实现
│   ├── txtconv/                   # 文本转换（package txtconv）
│   │   ├── converter.go           # Converter 接口 + 工厂函数 NewConverter
│   │   ├── markup.go              # Markdown -> HTML
│   │   └── structured.go         # JSON / YAML / TOML 互转
│   └── common/                    # 跨功能共享工具（package common）
│       └── batch.go               # 并行批量处理（worker pool）
├── configs/
│   └── example.yaml               # 配置文件示例
└── doc/                           # 工程设计文档（本目录）
    ├── architecture.md            # 整体架构（本文件）
    ├── image-spec.md              # 图片功能规格
    └── text-spec.md               # 文本转换规格
```

## 分层原则

```
main.go
  └── cmd/（命令层）
        ├── 解析 Flag、校验参数
        ├── 构造 BatchOptions 调用 common.BatchProcess
        └── 调用 internal/* 业务包
              ├── internal/imgproc/（图片业务）
              ├── internal/txtconv/（文本业务）
              └── internal/common/（共享：并行批处理）
```

- **cmd/** 只感知 CLI，不包含任何业务逻辑
- **internal/** 只做业务，不 import cobra/viper
- **common/** 存放跨功能的共享基础设施

## 核心接口设计

### 图片处理器（策略模式）

```go
// internal/imgproc/processor.go
type Processor interface {
    Process(input, output string, opts Options) error
}

type Options struct {
    Quality   int    // JPEG 压缩质量 1-100
    Format    string // 目标格式：jpeg, png, gif, tiff, bmp
    MaxWidth  int    // 最大宽度，0 不限
    MaxHeight int    // 最大高度，0 不限
}
```

### 文本转换器（策略模式 + 工厂）

```go
// internal/txtconv/converter.go
type Converter interface {
    Convert(input []byte) ([]byte, error)
}

// 工厂：根据 from/to 返回对应实现
func NewConverter(from, to string) (Converter, error)
```

### 批量处理（worker pool）

```go
// internal/common/batch.go
type BatchOptions struct {
    Input      string
    Output     string
    Extensions []string // 扩展名白名单
    Workers    int      // 0 → runtime.NumCPU()
}

type BatchResult struct {
    Total, Success, Failed int
    Errors []error
}

func BatchProcess(opts BatchOptions, fn ProcessFunc) (*BatchResult, error)
```

## 并行批处理流程

```
文件扫描（filepath.Walk）
    │
    ▼ 所有符合条件的文件路径
有缓冲 channel（cap = 文件总数）
    │
    ├──▶ Worker 1 ──▶ ProcessFunc(in, out)
    ├──▶ Worker 2 ──▶ ProcessFunc(in, out)   → 结果写入 BatchResult（mutex 保护）
    └──▶ Worker N ──▶ ProcessFunc(in, out)
    │
    ▼ WaitGroup.Wait()
汇总报告（成功 X / 失败 Y）
```

- 单文件失败不中断整体，错误聚合在 `BatchResult.Errors`
- `Workers` 自动 clamp 到 `min(workers, 文件总数)`，避免过度创建 goroutine

## 全局 Flag

| Flag | 简写 | 默认值 | 说明 |
|------|------|--------|------|
| `--config` | — | — | 配置文件路径 |
| `--verbose` | `-v` | false | 输出 debug 级别日志 |
| `--workers` | `-w` | CPU 核心数 | 并行 worker 数量 |

## 扩展新功能的标准流程

1. 在 `internal/` 下新建包，实现对应接口（`Processor` 或 `Converter`）
2. 在 `cmd/` 下新建命令文件，注册 Cobra 子命令，调用 `common.BatchProcess`
3. 如需新配置项，在 `configs/example.yaml` 中补充
4. 在 `doc/` 下新建对应的 spec 文档

不需要改动任何现有代码，符合开闭原则。

## 配置文件加载优先级

`命令行 Flag` > `环境变量` > `配置文件（./.mycli.yaml 或 $HOME/.mycli.yaml）` > `默认值`
