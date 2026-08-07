package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"go-logstat/internal/stat"
)

func run() error {
	file := flag.String("f", "", "日志文件，默认标准输入")
	status := flag.Bool("status", false, "显示 HTTP 状态码分布")
	paths := flag.Bool("paths", false, "显示 Top 路径")
	hours := flag.Bool("hours", false, "显示按小时分布")
	flag.Parse()

	var r io.Reader = os.Stdin
	if *file != "" {
		f, err := os.Open(*file)
		if err != nil {
			return err
		}
		defer f.Close()
		r = f
	}

	res := stat.Parse(r)

	fmt.Printf("总行数: %d\n", res.TotalLines)
	fmt.Printf("错误行: %d\n", res.ErrorLines)
	fmt.Printf("警告行: %d\n", res.WarnLines)

	if *status && len(res.StatusCounts) > 0 {
		fmt.Println("\n状态码分布:")
		for k, v := range res.StatusCounts {
			fmt.Printf("  %s: %d\n", k, v)
		}
	}

	if *paths && len(res.TopPaths) > 0 {
		fmt.Println("\nTop 路径:")
		for _, kv := range res.TopPaths {
			fmt.Printf("  %s: %d\n", kv.Key, kv.Count)
		}
	}

	if *hours && len(res.HourlyFreq) > 0 {
		fmt.Println("\n按小时分布:")
		for h := 0; h < 24; h++ {
			if v, ok := res.HourlyFreq[h]; ok {
				bar := strings.Repeat("#", v)
				fmt.Printf("  %02d: %s (%d)\n", h, bar, v)
			}
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
