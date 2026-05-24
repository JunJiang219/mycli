package imgproc

import (
	"fmt"
	"image/png"

	"github.com/disintegration/imaging"
)

// Compressor 图片质量压缩器
type Compressor struct{}

// NewCompressor 创建质量压缩器
func NewCompressor() Processor {
	return &Compressor{}
}

// Process 对图片进行质量压缩，支持缩放和 JPEG 质量调整
func (c *Compressor) Process(input, output string, opts Options) error {
	img, err := imaging.Open(input, imaging.AutoOrientation(true))
	if err != nil {
		return fmt.Errorf("打开图片失败: %w", err)
	}

	// 按最大尺寸等比例缩放
	if opts.MaxWidth > 0 || opts.MaxHeight > 0 {
		w, h := calcFitSize(img.Bounds().Dx(), img.Bounds().Dy(), opts.MaxWidth, opts.MaxHeight)
		img = imaging.Resize(img, w, h, imaging.Lanczos)
	}

	quality := opts.Quality
	if quality <= 0 {
		quality = 85
	}

	return imaging.Save(img, output,
		imaging.JPEGQuality(quality),
		imaging.PNGCompressionLevel(png.BestCompression),
	)
}
