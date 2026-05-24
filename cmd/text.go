package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"mycli/internal/common"
	"mycli/internal/txtconv"
)

var textCmd = &cobra.Command{
	Use:   "text",
	Short: "文本格式转换工具",
	Long:  `支持 JSON / YAML / TOML / Markdown 之间的格式互转，支持单文件和目录批量并行处理。`,
}

var textConvertCmd = &cobra.Command{
	Use:   "convert",
	Short: "转换文本格式",
	Example: `  mycli text convert -i data.json -f yaml
  mycli text convert -i readme.md -f html
  mycli text convert -i ./configs/ -o ./output/ --from json -f yaml`,
	RunE: runTextConvert,
}

func init() {
	rootCmd.AddCommand(textCmd)
	textCmd.AddCommand(textConvertCmd)

	textConvertCmd.Flags().StringP("input", "i", "", "输入文件或目录路径（必填）")
	textConvertCmd.Flags().StringP("output", "o", "", "输出文件或目录路径（默认覆盖原文件）")
	textConvertCmd.Flags().String("from", "", "源格式：json, yaml, toml, markdown（单文件时可自动识别）")
	textConvertCmd.Flags().StringP("format", "f", "", "目标格式：json, yaml, toml, html（必填）")
	_ = textConvertCmd.MarkFlagRequired("input")
	_ = textConvertCmd.MarkFlagRequired("format")
}

func runTextConvert(cmd *cobra.Command, _ []string) error {
	input, _ := cmd.Flags().GetString("input")
	output, _ := cmd.Flags().GetString("output")
	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("format")

	// 未指定源格式时从文件扩展名自动推断（单文件场景）
	if from == "" {
		from = inferFormat(input)
		if from == "" {
			return fmt.Errorf("无法推断输入格式，请通过 --from 明确指定（json / yaml / toml / markdown）")
		}
	}

	// 目标格式 html 对应源格式必须是 markdown
	if to == "html" {
		to = "html"
		if from != "markdown" && from != "md" {
			from = "markdown"
		}
	}

	converter, err := txtconv.NewConverter(from, to)
	if err != nil {
		return err
	}

	result, err := common.BatchProcess(
		common.BatchOptions{
			Input:      input,
			Output:     output,
			Extensions: txtconv.ExtensionsForFormat(from),
			Workers:    getWorkers(cmd),
		},
		func(in, out string) error {
			return convertTextFile(converter, in, out, to)
		},
	)
	if err != nil {
		return err
	}

	printBatchResult(result)
	return nil
}

// convertTextFile 读取单个文件，转换后写入目标路径（自动替换扩展名）
func convertTextFile(converter txtconv.Converter, input, output, targetFmt string) error {
	data, err := os.ReadFile(input)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	result, err := converter.Convert(data)
	if err != nil {
		return err
	}

	// 替换输出路径的扩展名为目标格式
	output = replaceExt(output, targetFmt)

	return os.WriteFile(output, result, 0644)
}

// inferFormat 根据文件扩展名推断格式名
func inferFormat(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".toml":
		return "toml"
	case ".md", ".markdown":
		return "markdown"
	default:
		return ""
	}
}

// replaceExt 将文件路径的扩展名替换为目标格式对应的扩展名
func replaceExt(path, format string) string {
	ext := "." + format
	if format == "markdown" {
		ext = ".md"
	}
	base := strings.TrimSuffix(path, filepath.Ext(path))
	return base + ext
}
