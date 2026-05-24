package cmd

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"mycli/internal/common"
)

var (
	cfgFile string
	verbose bool
)

var rootCmd = &cobra.Command{
	Use:   "mycli",
	Short: "一个多功能的终端工具",
	Long:  `mycli 是一个可扩展的终端工具，支持图片处理、文本格式转换等功能。`,
}

// Execute 是 CLI 的总入口
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig, initLogger)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "配置文件路径（默认读取 $HOME/.mycli.yaml）")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "输出详细日志")
	rootCmd.PersistentFlags().IntP("workers", "w", 0, "并行 worker 数量（默认为 CPU 核心数）")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err == nil {
			viper.AddConfigPath(home)
		}
		viper.AddConfigPath(".")
		viper.SetConfigName(".mycli")
		viper.SetConfigType("yaml")
	}
	viper.AutomaticEnv()
	// 配置文件不存在时静默忽略
	_ = viper.ReadInConfig()
}

func initLogger() {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	slog.SetDefault(slog.New(handler))
}

// printBatchResult 打印批量处理的汇总结果
func printBatchResult(result *common.BatchResult) {
	if result.Total <= 1 {
		if result.Failed > 0 {
			slog.Error("处理失败", "error", result.Errors[0])
		} else {
			slog.Info("处理完成")
		}
		return
	}

	fmt.Printf("处理完成：共 %d 个文件，成功 %d 个，失败 %d 个\n",
		result.Total, result.Success, result.Failed)
	for _, err := range result.Errors {
		slog.Error("文件处理失败", "error", err)
	}
}
