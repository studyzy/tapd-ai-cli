// Package cmd 中的 filter_coverage_test.go 验证 --filter 能透传到 list 与 count 接口
package cmd

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// countResponseHandler 记录查询参数并按请求路径返回计数或列表响应
func countResponseHandler(t *testing.T, captured *url.Values, countPath string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == countPath {
			*captured = r.URL.Query()
			_, _ = w.Write([]byte(`{"status":1,"data":{"count":7}}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":1,"data":[]}`))
	}
}

func TestCountWithFilters_MergesAndOverrides(t *testing.T) {
	resetFlags()
	var captured url.Values
	_, cleanup := setupMockServer(t, countResponseHandler(t, &captured, "/stories/count"))
	defer cleanup()

	count, err := countWithFilters(context.Background(), apiClient, "/stories/count",
		map[string]string{"workspace_id": "12345", "status": "open"},
		[]string{"owner=LIKE<foo>", "status=done"})
	if err != nil {
		t.Fatalf("countWithFilters failed: %v", err)
	}
	if count != 7 {
		t.Errorf("count = %d, want 7", count)
	}
	if got := captured.Get("owner"); got != "LIKE<foo>" {
		t.Errorf("owner = %q, want %q", got, "LIKE<foo>")
	}
	if got := captured.Get("status"); got != "done" {
		t.Errorf("status = %q, want %q (filter must override params)", got, "done")
	}
}

func TestMergeFilterParams_DoesNotMutate(t *testing.T) {
	params := map[string]string{"status": "open"}
	merged := mergeFilterParams(params, []string{"name=LIKE<foo>", "status=done"})
	if params["status"] != "open" {
		t.Errorf("original params mutated: %v", params)
	}
	if merged["name"] != "LIKE<foo>" || merged["status"] != "done" {
		t.Errorf("unexpected merged params: %v", merged)
	}
}

func TestRunStoryCount_PassesFilterToCountAPI(t *testing.T) {
	resetFlags()
	var captured url.Values
	_, cleanup := setupMockServer(t, countResponseHandler(t, &captured, "/stories/count"))
	defer cleanup()

	flagStatus = "open"
	flagFilter = []string{"owner=LIKE<foo>"}
	restore, reader := captureStdout(t)
	err := runStoryCount(nil, nil)
	restore()
	drainReader(reader)
	if err != nil {
		t.Fatalf("runStoryCount failed: %v", err)
	}
	if got := captured.Get("owner"); got != "LIKE<foo>" {
		t.Errorf("owner = %q, want filter value to reach /stories/count", got)
	}
}

func TestRunStoryList_FilterReachesCountAPI(t *testing.T) {
	resetFlags()
	var paths []string
	var countParams url.Values
	_, cleanup := setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch {
		case strings.HasSuffix(r.URL.Path, "/count"):
			countParams = r.URL.Query()
			_, _ = w.Write([]byte(`{"status":1,"data":{"count":7}}`))
		default:
			_, _ = w.Write([]byte(`{"status":1,"data":[]}`))
		}
	})
	defer cleanup()

	flagFilter = []string{"owner=LIKE<foo>"}
	restore, reader := captureStdout(t)
	err := runStoryList(nil, nil)
	restore()
	drainReader(reader)
	if err != nil {
		t.Fatalf("runStoryList failed: %v", err)
	}
	if got := countParams.Get("owner"); got != "LIKE<foo>" {
		t.Errorf("count request params = %v, want owner=LIKE<foo> so total/has_more honour --filter", countParams)
	}
}
