package imgproc

// SupportedExtensions 支持处理的图片文件扩展名
var SupportedExtensions = []string{".jpg", ".jpeg", ".png", ".gif", ".tiff", ".tif", ".bmp"}

// Options 图片处理参数
type Options struct {
	Quality   int    // 压缩质量 1-100，主要影响 JPEG
	Format    string // 目标格式：jpeg, png, gif, tiff, bmp
	MaxWidth  int    // 最大宽度（像素），0 表示不限
	MaxHeight int    // 最大高度（像素），0 表示不限
}

// Processor 图片处理器接口，所有图片操作实现此接口
type Processor interface {
	Process(input, output string, opts Options) error
}

// calcFitSize 等比例缩放：在不超过最大宽高的前提下，找出最大可用尺寸
func calcFitSize(srcW, srcH, maxW, maxH int) (int, int) {
	if maxW == 0 {
		maxW = srcW
	}
	if maxH == 0 {
		maxH = srcH
	}
	ratioW := float64(maxW) / float64(srcW)
	ratioH := float64(maxH) / float64(srcH)
	ratio := ratioW
	if ratioH < ratioW {
		ratio = ratioH
	}
	return int(float64(srcW) * ratio), int(float64(srcH) * ratio)
}
