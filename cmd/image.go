package cmd

import (
	"runtime"

	"github.com/spf13/cobra"
	"mycli/internal/common"
	"mycli/internal/imgproc"
)

var imageCmd = &cobra.Command{
	Use:   "image",
	Short: "图片处理工具",
	Long:  `提供图片质量压缩和格式转换功能，支持单文件和目录批量并行处理。`,
}

var imageCompressCmd = &cobra.Command{
	Use:   "compress",
	Short: "压缩图片质量/尺寸",
	Example: `  mycli image compress -i photo.jpg -o out.jpg -q 80
  mycli image compress -i ./photos/ -o ./out/ -q 75 --max-width 1920`,
	RunE: runImageCompress,
}

var imageConvertCmd = &cobra.Command{
	Use:   "convert",
	Short: "转换图片格式",
	Example: `  mycli image convert -i logo.png -f jpeg
  mycli image convert -i ./icons/ -o ./out/ -f png`,
	RunE: runImageConvert,
}

func init() {
	rootCmd.AddCommand(imageCmd)
	imageCmd.AddCommand(imageCompressCmd)
	imageCmd.AddCommand(imageConvertCmd)

	// compress 子命令参数
	imageCompressCmd.Flags().StringP("input", "i", "", "输入文件或目录路径（必填）")
	imageCompressCmd.Flags().StringP("output", "o", "", "输出文件或目录路径（默认覆盖原文件）")
	imageCompressCmd.Flags().IntP("quality", "q", 85, "压缩质量 1-100，数字越小体积越小")
	imageCompressCmd.Flags().Int("max-width", 0, "最大宽度（像素），0 表示不限制")
	imageCompressCmd.Flags().Int("max-height", 0, "最大高度（像素），0 表示不限制")
	_ = imageCompressCmd.MarkFlagRequired("input")

	// convert 子命令参数
	imageConvertCmd.Flags().StringP("input", "i", "", "输入文件或目录路径（必填）")
	imageConvertCmd.Flags().StringP("output", "o", "", "输出文件或目录路径")
	imageConvertCmd.Flags().StringP("format", "f", "", "目标格式：jpeg, png, gif, tiff, bmp（必填）")
	_ = imageConvertCmd.MarkFlagRequired("input")
	_ = imageConvertCmd.MarkFlagRequired("format")
}

func runImageCompress(cmd *cobra.Command, _ []string) error {
	input, _ := cmd.Flags().GetString("input")
	output, _ := cmd.Flags().GetString("output")
	quality, _ := cmd.Flags().GetInt("quality")
	maxWidth, _ := cmd.Flags().GetInt("max-width")
	maxHeight, _ := cmd.Flags().GetInt("max-height")

	opts := imgproc.Options{
		Quality:   quality,
		MaxWidth:  maxWidth,
		MaxHeight: maxHeight,
	}
	result, err := common.BatchProcess(
		common.BatchOptions{
			Input:      input,
			Output:     output,
			Extensions: imgproc.SupportedExtensions,
			Workers:    getWorkers(cmd),
		},
		func(in, out string) error {
			return imgproc.NewCompressor().Process(in, out, opts)
		},
	)
	if err != nil {
		return err
	}
	printBatchResult(result)
	return nil
}

func runImageConvert(cmd *cobra.Command, _ []string) error {
	input, _ := cmd.Flags().GetString("input")
	output, _ := cmd.Flags().GetString("output")
	format, _ := cmd.Flags().GetString("format")

	opts := imgproc.Options{Format: format}
	result, err := common.BatchProcess(
		common.BatchOptions{
			Input:      input,
			Output:     output,
			Extensions: imgproc.SupportedExtensions,
			Workers:    getWorkers(cmd),
		},
		func(in, out string) error {
			return imgproc.NewConverter().Process(in, out, opts)
		},
	)
	if err != nil {
		return err
	}
	printBatchResult(result)
	return nil
}

// getWorkers 从根命令的持久 flag 读取 worker 数，0 则取 CPU 核心数
func getWorkers(cmd *cobra.Command) int {
	w, _ := cmd.Root().PersistentFlags().GetInt("workers")
	if w <= 0 {
		return runtime.NumCPU()
	}
	return w
}
