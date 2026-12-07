// Package cmd 中的 new_cmds_error_test.go 验证新命令在 API 失败时以 API 错误码退出。
// runXxx 出错会打印 JSON 错误并调用 os.Exit(4)，这里在子进程里执行以避免终止测试进程。
package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/studyzy/tapd-ai-cli/internal/output"
	tapd "github.com/studyzy/tapd-sdk-go"
)

// apiErrorChildEnv 指定子进程中要执行的新命令
const apiErrorChildEnv = "TAPD_TEST_API_ERROR_CHILD"

// apiErrorChildCommands 列出需要在 API 失败时退出的新命令入口
var apiErrorChildCommands = map[string]func() error{
	"mini-item-list":     func() error { return runMiniItemList(nil, nil) },
	"mini-item-count":    func() error { return runMiniItemCount(nil, nil) },
	"mini-item-show":     func() error { return runMiniItemShow(nil, []string{"m1"}) },
	"tcase-categories":   func() error { return runTCaseCategories(nil, nil) },
	"board-list":         func() error { return runBoardList(nil, nil) },
	"storage-query":      func() error { flagStorageDocument = "doc"; return runStorageQuery(nil, nil) },
	"setting-bug-fields": func() error { return runFsBugCustomFields(nil, nil) },
	"story-by-view":      func() error { flagStoryExtraViewConfID = "v1"; return runStoryByView(nil, nil) },
	"third-relation-list": func() error {
		flagThirdRelationTapdID, flagThirdRelationTapdType = "s1", "story"
		return runThirdRelationList(nil, nil)
	},
	"program-bind-entities": func() error {
		flagProgramAction, flagProgramEntityType, flagProgramEntityIDs = "bind", "story", "1"
		return runProgramBindEntities(nil, nil)
	},
}

// apiErrorChildFuncs 是子进程中可执行的额外入口；必须在 TestMain 执行前注册，
// 因此统一在包初始化阶段注册。
var apiErrorChildFuncs = map[string]func(){
	"require-current-user": func() {
		apiClient = tapd.NewClientWithBaseURL("http://127.0.0.1:1", "http://127.0.0.1:1", "", "", "")
		flagCurrentUser = ""
		requireCurrentUser("tapd bug copy <bug_id>")
	},
}

// TestMain 在子进程模式下执行指定入口，用于断言 os.Exit 的退出码
func TestMain(m *testing.M) {
	if name := os.Getenv(apiErrorChildEnv); name != "" {
		if fn, ok := apiErrorChildFuncs[name]; ok {
			fn()
			return
		}
		// 子进程不加载真实配置，直接指向不可达地址，验证错误路径以 ExitAPIError 退出
		if fn, ok := apiErrorChildCommands[name]; ok {
			apiClient = tapd.NewClientWithBaseURL("http://127.0.0.1:1", "http://127.0.0.1:1", "test-token", "", "")
			flagWorkspaceID = "12345"
			_ = fn()
			return
		}
	}
	os.Exit(m.Run())
}

// apiErrorExitCode 在子进程中运行命令，返回退出码与 stderr
func apiErrorExitCode(t *testing.T, name string) (int, string) {
	t.Helper()
	return exitChild(t, name, true)
}

// runExitChild 在子进程中执行 apiErrorChildFuncs 中的入口，返回退出码与 stderr
func runExitChild(t *testing.T, name string) (int, string) {
	t.Helper()
	return exitChild(t, name, false)
}

// exitChild 启动子进程执行指定入口并收集退出码
func exitChild(t *testing.T, name string, _ bool) (int, string) {
	t.Helper()
	if testing.Short() {
		t.Skip("子进程测试在 -short 下跳过")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), apiErrorChildEnv+"="+name)
	out, err := cmd.Output()
	if err == nil {
		return 0, string(out)
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("unexpected error: %v", err)
	}
	return exitErr.ExitCode(), string(exitErr.Stderr)
}

// TestNewCommands_ExitWithAPIError API 失败时新命令必须以 ExitAPIError 退出，而不是静默成功
func TestNewCommands_ExitWithAPIError(t *testing.T) {
	if testing.Short() {
		t.Skip("子进程测试在 -short 下跳过")
	}
	for name := range apiErrorChildCommands {
		t.Run(name, func(t *testing.T) {
			code, stderr := apiErrorExitCode(t, name)
			if code != output.ExitAPIError {
				t.Fatalf("exit code = %d, want %d (stderr: %s)", code, output.ExitAPIError, strings.TrimSpace(stderr))
			}
			var payload map[string]string
			if err := json.Unmarshal([]byte(strings.TrimSpace(stderr)), &payload); err != nil {
				t.Fatalf("stderr is not JSON error: %q", stderr)
			}
			if payload["error"] != "api_error" {
				t.Errorf("error = %q, want api_error", payload["error"])
			}
		})
	}
}
