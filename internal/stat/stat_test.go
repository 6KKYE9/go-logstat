package stat

import (
	"strings"
	"testing"
)

func TestParseErrorCount(t *testing.T) {
	log := `2024-01-01 10:00:00 ERROR something broke
2024-01-01 10:01:00 INFO all good
2024-01-01 10:02:00 ERROR another error`
	r := Parse(strings.NewReader(log))
	if r.ErrorLines != 2 {
		t.Fatalf("应有 2 行 error，实际 %d", r.ErrorLines)
	}
}

func TestParseStatusCode(t *testing.T) {
	log := `GET /api 200 0.5ms
GET /page 404 1.2ms
POST /submit 500 3.0ms`
	r := Parse(strings.NewReader(log))
	if r.StatusCounts["200"] != 1 || r.StatusCounts["404"] != 1 || r.StatusCounts["500"] != 1 {
		t.Fatal("状态码统计不对")
	}
}

func TestParseTopPaths(t *testing.T) {
	log := `GET /api/users 200
GET /api/users 200
GET /api/health 200`
	r := Parse(strings.NewReader(log))
	if len(r.TopPaths) == 0 {
		t.Fatal("应该有路径统计")
	}
	if r.TopPaths[0].Key != "/api/users" {
		t.Fatalf("top 路径应为 /api/users，实际 %s", r.TopPaths[0].Key)
	}
}

func TestEmpty(t *testing.T) {
	r := Parse(strings.NewReader(""))
	if r.TotalLines != 0 {
		t.Fatal("空输入行数应为 0")
	}
}
