// Package cmd 中的 sdk_param_coverage_test.go 确保 SDK 已定义的请求参数能被 CLI flag 传递到 API
package cmd

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// captureParamsHandler 记录每次请求的表单/查询参数，并按 wrapperKey 返回单条数据
func captureParamsHandler(captured *url.Values, wrapperKey, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Method == http.MethodPost {
			*captured = r.PostForm
		} else {
			*captured = r.URL.Query()
		}
		w.Write([]byte(`{"status":1,"data":{"` + wrapperKey + `":{"id":"` + id + `","name":"test"}}}`))
	}
}

// assertParams 校验 flag 值是否真的以指定 API 参数名提交
func assertParams(t *testing.T, captured url.Values, want map[string]string) {
	t.Helper()
	for k, v := range want {
		if got := captured.Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
}

func TestRunStoryCreate_PassesTemplatedID(t *testing.T) {
	resetFlags()
	var captured url.Values
	_, cleanup := setupMockServer(t, captureParamsHandler(&captured, "Story", "10001"))
	defer cleanup()

	flagName = "模板需求"
	flagTemplatedID = "1010104801000090889"
	flagStoryWorkitemTypeID = "1150000000000000001"

	restore, reader := captureStdout(t)
	err := runStoryCreate(nil, nil)
	restore()
	drainReader(reader)

	if err != nil {
		t.Fatalf("runStoryCreate failed: %v", err)
	}
	assertParams(t, captured, map[string]string{
		"templated_id":     "1010104801000090889",
		"workitem_type_id": "1150000000000000001",
	})
}

func TestRunStoryUpdate_PassesModuleAndEffort(t *testing.T) {
	resetFlags()
	var captured url.Values
	_, cleanup := setupMockServer(t, captureParamsHandler(&captured, "Story", "10001"))
	defer cleanup()

	flagModule = "支付模块"
	flagEffort = "5"

	restore, reader := captureStdout(t)
	err := runStoryUpdate(nil, []string{"10001"})
	restore()
	drainReader(reader)

	if err != nil {
		t.Fatalf("runStoryUpdate failed: %v", err)
	}
	assertParams(t, captured, map[string]string{"module": "支付模块", "effort": "5"})
}

// task create 的 --priority 只应写入 priority_label；曾新增的 --priority-value 与它等价，已移除
func TestRunTaskCreate_PassesPriorityLabelOnly(t *testing.T) {
	resetFlags()
	var captured url.Values
	_, cleanup := setupMockServer(t, captureParamsHandler(&captured, "Task", "30001"))
	defer cleanup()

	flagName = "任务"
	flagPriority = "High"

	restore, reader := captureStdout(t)
	err := runTaskCreate(nil, nil)
	restore()
	drainReader(reader)

	if err != nil {
		t.Fatalf("runTaskCreate failed: %v", err)
	}
	assertParams(t, captured, map[string]string{"priority_label": "High"})
	if got := captured.Get("priority"); got != "" {
		t.Errorf("priority = %q, want empty (task create 不应再发送 priority)", got)
	}
	if taskCreateCmd.Flags().Lookup("priority-value") != nil {
		t.Error("task create 不应再注册 --priority-value")
	}
}

func TestRunTCaseCreate_PassesCategoryAndCustomField(t *testing.T) {
	resetFlags()
	var captured url.Values
	_, cleanup := setupMockServer(t, captureParamsHandler(&captured, "Tcase", "50001"))
	defer cleanup()

	flagName = "用例"
	flagTCaseCategoryID = "cat_tcase_1"
	flagCustomField = []string{"custom_field_3=v3"}

	restore, reader := captureStdout(t)
	err := runTCaseCreate(nil, nil)
	restore()
	drainReader(reader)

	if err != nil {
		t.Fatalf("runTCaseCreate failed: %v", err)
	}
	assertParams(t, captured, map[string]string{
		"category_id":    "cat_tcase_1",
		"custom_field_3": "v3",
	})
}

func TestRunTCaseUpdate_PassesTypeAndCategory(t *testing.T) {
	resetFlags()
	var captured url.Values
	_, cleanup := setupMockServer(t, captureParamsHandler(&captured, "Tcase", "50001"))
	defer cleanup()

	flagTCaseCategoryID = "cat_upd"
	flagTCaseType = "performance"

	restore, reader := captureStdout(t)
	err := runTCaseUpdate(nil, []string{"50001"})
	restore()
	drainReader(reader)

	if err != nil {
		t.Fatalf("runTCaseUpdate failed: %v", err)
	}
	assertParams(t, captured, map[string]string{"category_id": "cat_upd", "type": "performance"})
}

func TestRunIterationUpdate_PassesCustomField(t *testing.T) {
	resetFlags()
	var captured url.Values
	_, cleanup := setupMockServer(t, captureParamsHandler(&captured, "Iteration", "60001"))
	defer cleanup()

	flagCurrentUser = "operator"
	flagIterationCustomField = []string{"custom_field_2=iv2"}

	restore, reader := captureStdout(t)
	err := runIterationUpdate(nil, []string{"60001"})
	restore()
	drainReader(reader)

	if err != nil {
		t.Fatalf("runIterationUpdate failed: %v", err)
	}
	assertParams(t, captured, map[string]string{"custom_field_2": "iv2"})
}

// 回归测试：feature update 曾注册 --owner 但未写入请求
func TestFeatureUpdateFlag_IsBoundToRequest(t *testing.T) {
	resetFlags()
	flag := featureUpdateCmd.Flags().Lookup("owner")
	if flag == nil {
		t.Fatal("feature update 缺少 --owner flag")
	}
	if !strings.Contains(flag.Usage, "负责人") {
		t.Errorf("unexpected usage: %q", flag.Usage)
	}

	resetFlags()
	var captured url.Values
	_, cleanup := setupMockServer(t, captureParamsHandler(&captured, "Feature", "70001"))
	defer cleanup()

	if err := featureUpdateCmd.Flags().Set("owner", "new_owner"); err != nil {
		t.Fatalf("set owner flag: %v", err)
	}

	restore, reader := captureStdout(t)
	err := runFeatureUpdate(nil, []string{"70001"})
	restore()
	drainReader(reader)

	if err != nil {
		t.Fatalf("runFeatureUpdate failed: %v", err)
	}
	assertParams(t, captured, map[string]string{"owner": "new_owner"})
}
