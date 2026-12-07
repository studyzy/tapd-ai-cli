// Package cmd 中的 review_fixes_test.go 覆盖评审后修正的行为：
// count 参数集、bug copy --current-user、参考卡体积、flag 状态隔离
package cmd

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// TestDropListOnlyParams_RemovesPagingOnly 分页/展示参数不应发给计数接口
func TestDropListOnlyParams_RemovesPagingOnly(t *testing.T) {
	params := map[string]string{"workspace_id": "1", "status": "open", "fields": "id,name", "order": "created desc", "page": "1", "limit": "10"}
	out := dropListOnlyParams(params)
	want := map[string]string{"workspace_id": "1", "status": "open"}
	if len(out) != len(want) {
		t.Fatalf("dropListOnlyParams = %v, want %v", out, want)
	}
	for k, v := range want {
		if out[k] != v {
			t.Errorf("%s = %q, want %q", k, out[k], v)
		}
	}
	if len(params) != 6 {
		t.Errorf("original params mutated: %v", params)
	}
}

// TestRunStoryList_CountOmitsPagingParams list 的 total 请求不应携带 fields/order/page/limit
func TestRunStoryList_CountOmitsPagingParams(t *testing.T) {
	resetFlags()
	var countParams url.Values
	_, cleanup := setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/count") {
			countParams = r.URL.Query()
		}
		if strings.HasSuffix(r.URL.Path, "/count") {
			_, _ = w.Write([]byte(`{"status":1,"data":{"count":3}}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":1,"data":[]}`))
	})
	defer cleanup()

	flagStatus = "open"
	flagFields = "id,name"
	restore, reader := captureStdout(t)
	err := runStoryList(nil, nil)
	restore()
	drainReader(reader)
	if err != nil {
		t.Fatalf("runStoryList failed: %v", err)
	}
	for _, k := range []string{"fields", "order", "page", "limit"} {
		if got := countParams.Get(k); got != "" {
			t.Errorf("count 请求不应携带 %s，实际 %q", k, got)
		}
	}
	if got := countParams.Get("status"); got != "open" {
		t.Errorf("status = %q, want %q", got, "open")
	}
}

// TestBugCopy_RestoresCurrentUserFlag 回归：--current-user 曾被 --sync-fields 替换而静默失效
func TestBugCopy_RestoresCurrentUserFlag(t *testing.T) {
	resetFlags()
	if bugCopyCmd.Flags().Lookup("current-user") == nil {
		t.Fatal("bug copy 缺少 --current-user flag")
	}
	if bugCopyCmd.Flags().Lookup("sync-fields") == nil {
		t.Fatal("bug copy 缺少 --sync-fields flag")
	}

	var captured url.Values
	_, cleanup := setupMockServer(t, captureParamsHandler(&captured, "Bug", "1001"))
	defer cleanup()

	flagBugCopySyncFields = "name,status"
	flagBugCopyCurrentUser = "zhangsan"

	restore, reader := captureStdout(t)
	err := runBugCopy(nil, []string{"1001"})
	restore()
	drainReader(reader)
	if err != nil {
		t.Fatalf("runBugCopy failed: %v", err)
	}
	assertParams(t, captured, map[string]string{
		"src_bug_id":   expandShortID("1001", "12345"),
		"sync_fields":  "name,status",
		"current_user": "zhangsan",
	})
}

// TestResetFlags_ClearsChanged 防止上一次测试 Set 过的 flag 被下一次当成用户显式输入
func TestResetFlags_ClearsChanged(t *testing.T) {
	if err := featureUpdateCmd.Flags().Set("owner", "dirty"); err != nil {
		t.Fatalf("set owner flag: %v", err)
	}
	resetFlags()
	if featureUpdateCmd.Flags().Lookup("owner").Changed {
		t.Error("resetFlags 应清除 flag 的 Changed 状态")
	}
	if flagFeatureOwner != "" {
		t.Errorf("flagFeatureOwner = %q, want empty", flagFeatureOwner)
	}
}

// TestParseFilters_SkipsInvalid 校验非法 filter 被跳过而不是导致请求异常
func TestParseFilters_SkipsInvalid(t *testing.T) {
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w
	got := parseFilters([]string{"a=1", "novalue", "=x", "b=2"})
	w.Close()
	os.Stderr = oldStderr
	_, _ = io.Copy(io.Discard, r)

	if len(got) != 2 || got["a"] != "1" || got["b"] != "2" {
		t.Errorf("parseFilters = %v, want only a and b", got)
	}
}
