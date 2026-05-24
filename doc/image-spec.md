# 图片处理功能规格

> 对应代码：`internal/imgproc/` + `cmd/image.go`

## 支持的格式

| 格式 | 读取 | 写入 | 扩展名 |
|------|------|------|--------|
| JPEG | ✅ | ✅ | `.jpg` `.jpeg` |
| PNG  | ✅ | ✅ | `.png` |
| GIF  | ✅ | ✅ | `.gif` |
| TIFF | ✅ | ✅ | `.tiff` `.tif` |
| BMP  | ✅ | ✅ | `.bmp` |
| WebP | — | — | 暂不支持（见后续路线） |

## 子命令：`image compress`

### 功能

- 调整 JPEG 压缩质量（`--quality`）
- PNG 使用最优压缩级别（`png.BestCompression`）
- 等比例缩放至最大尺寸（`--max-width` / `--max-height`），0 表示不限
- 自动修正 EXIF 方向（`imaging.AutoOrientation`）

### 参数

| Flag | 简写 | 默认值 | 说明 |
|------|------|--------|------|
| `--input` | `-i` | 必填 | 输入文件或目录 |
| `--output` | `-o` | 同输入路径 | 输出文件或目录 |
| `--quality` | `-q` | 85 | JPEG 质量 1-100 |
| `--max-width` | — | 0（不限） | 最大宽度（像素） |
| `--max-height` | — | 0（不限） | 最大高度（像素） |

### 示例

```bash
# 单文件压缩，质量 80
mycli image compress -i photo.jpg -o out.jpg -q 80

# 批量压缩整个目录，限制最大宽度 1920px
mycli image compress -i ./photos/ -o ./out/ -q 75 --max-width 1920

# 覆盖原文件（不指定 -o）
mycli image compress -i ./photos/ -q 80
```

## 子命令：`image convert`

### 功能

- 格式互转：JPEG / PNG / GIF / TIFF / BMP 任意互转
- 输出文件扩展名自动替换为目标格式
- 目录批量模式保留原有子目录结构

### 参数

| Flag | 简写 | 默认值 | 说明 |
|------|------|--------|------|
| `--input` | `-i` | 必填 | 输入文件或目录 |
| `--output` | `-o` | 同输入目录 | 输出文件或目录 |
| `--format` | `-f` | 必填 | 目标格式：jpeg / png / gif / tiff / bmp |

### 示例

```bash
# 单文件转换
mycli image convert -i logo.png -f jpeg

# 批量转换整个目录为 PNG
mycli image convert -i ./icons/ -o ./png-icons/ -f png
```

## 核心实现细节

### 质量压缩（compress.go）

1. `imaging.Open(input, imaging.AutoOrientation(true))` 读取并自动修正方向
2. 若设置最大尺寸，调用 `calcFitSize` 计算等比例目标尺寸，再 `imaging.Resize(..., imaging.Lanczos)`
3. `imaging.Save(img, output, imaging.JPEGQuality(q), imaging.PNGCompressionLevel(png.BestCompression))`

### 格式转换（convert.go）

1. 读取源图片
2. `resolveFormatPath` 将输出路径的扩展名替换为目标格式扩展名
3. `imaging.Save` 自动根据文件扩展名选择编解码器

## 后续扩展路线

| 计划 | 方案 |
|------|------|
| WebP 编码支持 | `github.com/chai2010/webp`（需 CGo + libwebp）或等待纯 Go 实现成熟 |
| AVIF 支持 | 等待 Go 生态成熟 |
| 水印功能 | 在 `imgproc` 包新增 `Watermarker` 实现 `Processor` 接口 |
| 批量重命名 | 新增 `RenameProcessor`，复用 `common.BatchProcess` |
