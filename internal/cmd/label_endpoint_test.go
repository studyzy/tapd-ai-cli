// Package cmd 中的 label_endpoint_test.go 锁定标签接口端点
package cmd

import (
	"net/http"
	"strings"
	"testing"
)

// 回归测试：label list 曾请求不存在的 /label_pools 端点（SDK 与官方文档均为 /label）
func TestRunLabelList_RequestsLabelEndpoint(t *testing.T) {
	resetFlags()
	var paths []string
	_, cleanup := setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if strings.HasSuffix(r.URL.Path, "/count") {
			w.Write([]byte(`{"status":1,"data":{"count":1}}`))
			return
		}
		w.Write([]byte(`{"status":1,"data":[{"LabelPool":{"id":"lbl001","name":"TestLabel"}}]}`))
	})
	defer cleanup()

	restore, reader := captureStdout(t)
	err := runLabelList(nil, nil)
	restore()
	drainReader(reader)

	if err != nil {
		t.Fatalf("runLabelList failed: %v", err)
	}
	if len(paths) == 0 {
		t.Fatal("期望发出请求，实际未发出")
	}
	// 首个请求必须是标签列表端点，避免白名单被扩充后失去回归保护
	if paths[0] != "/label" {
		t.Errorf("首个请求端点 = %q，期望 /label", paths[0])
	}
	for _, p := range paths {
		if p != "/label" && p != "/label/count" {
			t.Errorf("请求了未定义的端点 %q，期望 /label 或 /label/count", p)
		}
	}
}
