package stat

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

type LogLine struct {
	LineNo  int
	Content string
}

type Result struct {
	TotalLines   int
	ErrorLines   int
	WarnLines    int
	TopPaths     []KV
	HourlyFreq   map[int]int
	StatusCounts map[string]int // HTTP 状态码统计
}

type KV struct {
	Key   string
	Count int
}

// Parse 分析日志文件。
func Parse(r io.Reader) Result {
	var res Result
	res.HourlyFreq = map[int]int{}
	res.StatusCounts = map[string]int{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	pathCount := map[string]int{}

	for sc.Scan() {
		res.TotalLines++
		line := sc.Text()
		lower := strings.ToLower(line)

		if strings.Contains(lower, "error") || strings.Contains(lower, "err") {
			res.ErrorLines++
		}
		if strings.Contains(lower, "warn") {
			res.WarnLines++
		}

		// 尝试提取路径（/xxx 格式）
		parts := strings.Fields(line)
		for _, p := range parts {
			if strings.HasPrefix(p, "/") && len(p) > 1 {
				pathCount[p]++
				break
			}
		}

		// HTTP 状态码: 三位数字
		for _, p := range parts {
			if len(p) == 3 && isDigits(p) {
				res.StatusCounts[p]++
				break
			}
		}

		// 按小时统计——从日志行里找 HH:MM:SS 格式
		{
			for _, p := range parts {
				if len(p) == 8 && strings.Count(p, ":") == 2 {
					// HH:MM:SS 格式
					if h := p[0:2]; isDigits(h) {
						var hour int
						fmt.Sscanf(h, "%d", &hour)
						res.HourlyFreq[hour]++
					}
				}
			}
		}
	}

	// Top 路径
	for k, v := range pathCount {
		res.TopPaths = append(res.TopPaths, KV{k, v})
	}
	sort.Slice(res.TopPaths, func(i, j int) bool { return res.TopPaths[i].Count > res.TopPaths[j].Count })
	if len(res.TopPaths) > 10 {
		res.TopPaths = res.TopPaths[:10]
	}

	return res
}

func isDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

var _ = fmt.Println
