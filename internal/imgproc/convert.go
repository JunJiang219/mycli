package imgproc

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

// FormatConverter 图片格式转换器
type FormatConverter struct{}

// NewConverter 创建格式转换器
func NewConverter() Processor {
	return &FormatConverter{}
}

// Process 将图片转换为目标格式，输出路径的扩展名会自动替换为目标格式
func (c *FormatConverter) Process(input, output string, opts Options) error {
	img, err := imaging.Open(input, imaging.AutoOrientation(true))
	if err != nil {
		return fmt.Errorf("打开图片失败: %w", err)
	}

	// 按最大尺寸等比例缩放（与 compress 共用逻辑）
	if opts.MaxWidth > 0 || opts.MaxHeight > 0 {
		w, h := calcFitSize(img.Bounds().Dx(), img.Bounds().Dy(), opts.MaxWidth, opts.MaxHeight)
		img = imaging.Resize(img, w, h, imaging.Lanczos)
	}

	outPath := resolveFormatPath(input, output, opts.Format)
	return imaging.Save(img, outPath)
}

// resolveFormatPath 根据目标格式计算最终输出路径（替换扩展名）
// output 是 batch.go 传来的路径（保留了目录结构），只需替换扩展名即可
func resolveFormatPath(input, output, format string) string {
	if format == "" {
		if output != "" {
			return output
		}
		return input
	}

	ext := "." + strings.ToLower(format)
	if strings.ToLower(format) == "jpeg" {
		ext = ".jpg"
	}

	base := output
	if base == "" {
		base = input
	}
	return strings.TrimSuffix(base, filepath.Ext(base)) + ext
}
