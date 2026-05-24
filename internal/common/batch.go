package common

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// ProcessFunc 单文件处理函数，接收输入和输出路径
type ProcessFunc func(inputPath, outputPath string) error

// BatchOptions 批量处理参数
type BatchOptions struct {
	Input      string   // 输入路径（文件或目录）
	Output     string   // 输出路径（文件或目录）
	Extensions []string // 要处理的扩展名白名单，为空则处理所有文件
	Workers    int      // 并发 worker 数，0 表示使用 CPU 核心数
}

// BatchResult 批量处理结果汇总
type BatchResult struct {
	Total   int
	Success int
	Failed  int
	Errors  []error
}

type fileTask struct {
	input  string
	output string
}

// BatchProcess 统一批量处理入口：自动判断单文件/目录模式，目录模式下启动 worker pool 并行处理
func BatchProcess(opts BatchOptions, fn ProcessFunc) (*BatchResult, error) {
	if opts.Workers <= 0 {
		opts.Workers = runtime.NumCPU()
	}

	info, err := os.Stat(opts.Input)
	if err != nil {
		return nil, fmt.Errorf("读取输入路径失败: %w", err)
	}

	if !info.IsDir() {
		return processSingleFile(opts, fn)
	}
	return processBatchDir(opts, fn)
}

// processSingleFile 单文件处理模式
func processSingleFile(opts BatchOptions, fn ProcessFunc) (*BatchResult, error) {
	output := opts.Output
	if output == "" {
		output = opts.Input
	}

	// 若 output 指向已存在的目录，自动拼接文件名
	if info, err := os.Stat(output); err == nil && info.IsDir() {
		output = filepath.Join(output, filepath.Base(opts.Input))
	}

	// 确保输出目录存在
	if dir := filepath.Dir(output); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("创建输出目录失败: %w", err)
		}
	}

	result := &BatchResult{Total: 1}
	slog.Debug("处理文件", "input", opts.Input, "output", output)

	if err := fn(opts.Input, output); err != nil {
		result.Failed = 1
		result.Errors = []error{fmt.Errorf("%s: %w", opts.Input, err)}
	} else {
		result.Success = 1
	}
	return result, nil
}

// processBatchDir 目录批量模式：扫描文件 -> channel 分发任务 -> worker pool 并行处理
func processBatchDir(opts BatchOptions, fn ProcessFunc) (*BatchResult, error) {
	tasks, err := scanDir(opts.Input, opts.Output, opts.Extensions)
	if err != nil {
		return nil, fmt.Errorf("扫描目录失败: %w", err)
	}

	if len(tasks) == 0 {
		slog.Warn("未找到可处理的文件", "input", opts.Input)
		return &BatchResult{}, nil
	}

	// 将所有任务放入有缓冲 channel，避免生产者阻塞
	taskCh := make(chan fileTask, len(tasks))
	for _, t := range tasks {
		taskCh <- t
	}
	close(taskCh)

	result := &BatchResult{Total: len(tasks)}
	var mu sync.Mutex
	var wg sync.WaitGroup

	workers := min(opts.Workers, len(tasks))
	slog.Debug("启动并行处理", "workers", workers, "total", len(tasks))

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range taskCh {
				slog.Debug("处理文件", "input", task.input, "output", task.output)
				err := fn(task.input, task.output)
				mu.Lock()
				if err != nil {
					result.Failed++
					result.Errors = append(result.Errors, fmt.Errorf("%s: %w", task.input, err))
				} else {
					result.Success++
				}
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	return result, nil
}

// scanDir 递归扫描目录，生成文件任务列表，并预先创建输出子目录
func scanDir(input, output string, extensions []string) ([]fileTask, error) {
	extSet := make(map[string]struct{}, len(extensions))
	for _, ext := range extensions {
		extSet[ext] = struct{}{}
	}

	var tasks []fileTask
	err := filepath.Walk(input, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		// 扩展名过滤
		if len(extSet) > 0 {
			if _, ok := extSet[filepath.Ext(path)]; !ok {
				return nil
			}
		}

		rel, err := filepath.Rel(input, path)
		if err != nil {
			return err
		}

		outPath := path
		if output != "" {
			outPath = filepath.Join(output, rel)
			// 预先创建输出子目录
			if dir := filepath.Dir(outPath); dir != "." {
				if mkErr := os.MkdirAll(dir, 0755); mkErr != nil {
					return fmt.Errorf("创建输出目录失败: %w", mkErr)
				}
			}
		}

		tasks = append(tasks, fileTask{input: path, output: outPath})
		return nil
	})
	return tasks, err
}

// min 返回两个整数中的较小值（Go 1.21+ 内置，这里显式定义以兼容）
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
