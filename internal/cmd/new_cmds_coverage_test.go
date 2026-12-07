// Package cmd 中的 new_cmds_coverage_test.go 为新命令（mini-item / board / storage / 测试计划扩展）
// 补充成功路径测试，确保新增的 API 封装能正确发出请求并输出响应。
package cmd

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// newCmdFixture 按请求方法与路径返回预设响应，并记录最后一次请求
type newCmdFixture struct {
	t        *testing.T
	routes   map[string]string
	lastPath string
	lastForm url.Values
}

// handler 返回 mock server 的处理器；路径未声明时返回空数组，测试期间不输出错误
func (f *newCmdFixture) handler(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	f.lastPath = r.URL.Path
	f.lastForm = r.PostForm
	if r.Method == http.MethodGet && len(r.URL.Query()) > 0 {
		f.lastForm = r.URL.Query()
	}
	if body, ok := f.routes[r.Method+" "+r.URL.Path]; ok {
		_, _ = w.Write([]byte(body))
		return
	}
	// 让 SDK 的空响应也能成功解析，避免未知路径导致的失败输出干扰测试定位
	switch {
	case r.Method == http.MethodGet:
		_, _ = w.Write([]byte(`{"status":1,"data":[]}`))
	default:
		_, _ = w.Write([]byte(`{"status":1,"data":{}}`))
	}
}

// run 执行命令并吞掉 stdout
func runNewCmd(t *testing.T, fn func() error) error {
	t.Helper()
	restore, reader := captureStdout(t)
	err := fn()
	restore()
	_, _ = io.Copy(io.Discard, reader)
	return err
}

// runNewCmdLogged 在测试失败时带出请求路径，便于定位 mock 未覆盖的接口
func runNewCmdLogged(t *testing.T, f *newCmdFixture, fn func() error) {
	t.Helper()
	restore, reader := captureStdout(t)
	err := fn()
	restore()
	_, _ = io.Copy(io.Discard, reader)
	if err != nil {
		t.Errorf("command failed at %q: %v", f.lastPath, err)
	}
}

// setupNewCmds 注册 mock server，默认对未声明的路径返回空列表
func setupNewCmds(t *testing.T, routes map[string]string) *newCmdFixture {
	t.Helper()
	f := &newCmdFixture{t: t, routes: routes}
	_, cleanup := setupMockServer(t, f.handler)
	t.Cleanup(cleanup)
	return f
}

const okCount = `{"status":1,"data":{"count":4}}`

func TestMiniItem_SuccessPaths(t *testing.T) {
	cases := []struct {
		name   string
		route  string
		body   string
		setup  func()
		run    func() error
		method string
		path   string
	}{
		{"list", "GET /mini_items", `{"status":1,"data":[{"MiniItem":{"id":"m1","name":"a"}}]}`, func() { flagName = "a" }, func() error { return runMiniItemList(nil, nil) }, http.MethodGet, "/mini_items"},
		{"show", "GET /mini_items", `{"status":1,"data":[{"MiniItem":{"id":"m1"}}]}`, func() { flagName = "" }, func() error { return runMiniItemShow(nil, []string{"m1"}) }, http.MethodGet, "/mini_items"},
		{"create", "POST /mini_items", `{"status":1,"data":{"MiniItem":{"id":"m2"}}}`, func() { flagName = "新建" }, func() error { return runMiniItemCreate(nil, nil) }, http.MethodPost, "/mini_items"},
		{"update", "POST /mini_items", `{"status":1,"data":{"MiniItem":{"id":"m1"}}}`, func() { flagName = "改名" }, func() error { return runMiniItemUpdate(nil, []string{"m1"}) }, http.MethodPost, "/mini_items"},
		{"count", "GET /mini_items/count", okCount, func() {}, func() error { return runMiniItemCount(nil, nil) }, http.MethodGet, "/mini_items/count"},
		{"removed", "GET /mini_items/get_removed_mini_items", `{"status":1,"data":[{"RemovedMiniItem":{"id":"m3"}}]}`, func() {}, func() error { return runMiniItemRemoved(nil, nil) }, http.MethodGet, "/mini_items/get_removed_mini_items"},
		{"fields", "GET /mini_items/custom_fields_settings", `{"status":1,"data":[{"CustomFieldConfig":{"id":"f1"}}]}`, func() {}, func() error { return runMiniItemFields(nil, nil) }, http.MethodGet, "/mini_items/custom_fields_settings"},
		{"labels", "GET /mini_items/get_fields_label", `{"status":1,"data":{"标题":"name"}}`, func() {}, func() error { return runMiniItemLabels(nil, nil) }, http.MethodGet, "/mini_items/get_fields_label"},
		{"linked-stories", "GET /mini_items/get_link_stories", `{"status":1,"data":[{"story_id":"s1"}]}`, func() { flagMiniItemMiniItemID = "m1" }, func() error { return runMiniItemLinkedStories(nil, nil) }, http.MethodGet, "/mini_items/get_link_stories"},
		{"related-bugs", "GET /mini_items/get_related_bugs", `{"status":1,"data":[{"bug_id":"b1"}]}`, func() { flagMiniItemMiniItemID = "m1" }, func() error { return runMiniItemRelatedBugs(nil, nil) }, http.MethodGet, "/mini_items/get_related_bugs"},
		{"relation-create", "POST /mini_items/create_mini_item_relation", `{"status":1,"data":{"success":true}}`, func() {
			flagMiniItemTargetType, flagMiniItemSourceID, flagMiniItemTargetID = "story", "s1", "m1"
		}, func() error { return runMiniItemRelationCreate(nil, nil) }, http.MethodPost, "/mini_items/create_mini_item_relation"},
		{"relation-remove", "POST /mini_items/remove_mini_item_relation", `{"status":1,"data":{"success":true}}`, func() {
			flagMiniItemMiniItemID, flagMiniItemTargetType, flagMiniItemTargetID = "m1", "story", "s1"
		}, func() error { return runMiniItemRelationRemove(nil, nil) }, http.MethodPost, "/mini_items/remove_mini_item_relation"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resetFlags()
			f := setupNewCmds(t, map[string]string{tc.route: tc.body})
			tc.setup()
			if err := runNewCmd(t, tc.run); err != nil {
				t.Fatalf("%s failed: %v", tc.name, err)
			}
			if f.lastPath != tc.path {
				t.Errorf("requested %q, want %q", f.lastPath, tc.path)
			}
		})
	}
}

func TestMiniItemCategory_SuccessPaths(t *testing.T) {
	resetFlags()
	f := setupNewCmds(t, map[string]string{
		"GET /mini_item_categories":       `{"status":1,"data":[{"Category":{"id":"c1"}}]}`,
		"POST /mini_item_categories":      `{"status":1,"data":{"Category":{"id":"c2"}}}`,
		"GET /mini_item_categories/count": okCount,
	})
	if err := runNewCmd(t, func() error { return runMiniItemCategoryList(nil, nil) }); err != nil {
		t.Fatalf("category list: %v", err)
	}
	flagName = "分组"
	if err := runNewCmd(t, func() error { return runMiniItemCategoryCreate(nil, nil) }); err != nil {
		t.Fatalf("category create: %v", err)
	}
	flagName = "新分组"
	if err := runNewCmd(t, func() error { return runMiniItemCategoryUpdate(nil, []string{"c2"}) }); err != nil {
		t.Fatalf("category update: %v", err)
	}
	if err := runNewCmd(t, func() error { return runMiniItemCategoryCount(nil, nil) }); err != nil {
		t.Fatalf("category count: %v", err)
	}
	if f.lastPath != "/mini_item_categories/count" {
		t.Errorf("last request %q, want count endpoint", f.lastPath)
	}
}

func TestMiniItemChanges_SuccessPaths(t *testing.T) {
	resetFlags()
	f := setupNewCmds(t, map[string]string{
		"GET /mini_item_changes":       `{"status":1,"data":[{"WorkitemChange":{"id":"ch1"}}]}`,
		"GET /mini_item_changes/count": okCount,
	})
	if err := runNewCmd(t, func() error { return runMiniItemChanges(nil, nil) }); err != nil {
		t.Fatalf("changes: %v", err)
	}
	if err := runNewCmd(t, func() error { return runMiniItemChangesCount(nil, nil) }); err != nil {
		t.Fatalf("changes count: %v", err)
	}
	if f.lastPath != "/mini_item_changes/count" {
		t.Errorf("last request %q, want changes count endpoint", f.lastPath)
	}
}

func TestBoard_SuccessPaths(t *testing.T) {
	resetFlags()
	f := setupNewCmds(t, map[string]string{
		"POST /board_cards":   `{"status":1,"data":[{"BoardCard":{"id":"b1"}}]}`,
		"GET /board_cards":    `{"status":1,"data":[{"BoardCard":{"id":"b1"}}]}`,
		"GET /board_cards/b1": `{"status":1,"data":[{"BoardCard":{"id":"b1"}}]}`,
		"GET /board_columns":  `{"status":1,"data":[{"Column":{"id":"col1"}}]}`,
	})
	flagName, flagBoardID, flagBoardColumnID = "卡片", "1", "2"
	if err := runNewCmd(t, func() error { return runBoardCreate(nil, nil) }); err != nil {
		t.Fatalf("board create: %v", err)
	}
	if f.lastPath != "/board_cards" {
		t.Errorf("create path = %q", f.lastPath)
	}
	if err := runNewCmd(t, func() error { return runBoardList(nil, nil) }); err != nil {
		t.Fatalf("board list: %v", err)
	}
	flagID = "b1"
	flagName = ""
	if err := runNewCmd(t, func() error { return runBoardUpdate(nil, nil) }); err != nil {
		t.Fatalf("board update: %v", err)
	}
	if err := runNewCmd(t, func() error { return runBoardColumns(nil, nil) }); err != nil {
		t.Fatalf("board columns: %v", err)
	}
	if f.lastPath != "/board_columns" {
		t.Errorf("columns path = %q", f.lastPath)
	}
}

func TestStorage_SuccessPaths(t *testing.T) {
	resetFlags()
	f := setupNewCmds(t, map[string]string{
		"POST /open_app_storage/save":   `{"status":1,"data":{"ok":true}}`,
		"POST /open_app_storage/query":  `{"status":1,"data":[{"a":1}]}`,
		"POST /open_app_storage/update": `{"status":1,"data":{"ok":true}}`,
		"POST /open_app_storage/delete": `{"status":1,"data":{"ok":true}}`,
	})
	flagStorageDocument = "doc"
	flagStorageData = `{"k":"v"}`
	flagStorageCondition = `{"k":"v"}`
	for name, fn := range map[string]func() error{
		"save":   func() error { return runStorageSave(nil, nil) },
		"query":  func() error { return runStorageQuery(nil, nil) },
		"update": func() error { return runStorageUpdate(nil, nil) },
		"delete": func() error { return runStorageDelete(nil, nil) },
	} {
		if err := runNewCmd(t, fn); err != nil {
			t.Fatalf("storage %s: %v", name, err)
		}
		if f.lastPath != "/open_app_storage/"+name {
			t.Errorf("storage %s path = %q", name, f.lastPath)
		}
	}
}

func TestStoryExtraAPIs_SuccessPaths(t *testing.T) {
	resetFlags()
	f := setupNewCmds(t, map[string]string{
		"GET /stories/get_stories_by_view_conf_id": `{"status":1,"data":[{"Story":{"id":"s1"}}]}`,
		"GET /stories/get_secret_info":             `{"status":1,"data":{"SecretInfo":{}}}`,
		"GET /secret_stories":                      `{"status":1,"data":{"StoryList":[]}}`,
		"GET /secret_stories/count":                okCount,
		"GET /stories/get_story_tcase":             `{"status":1,"data":[{"TestPlanStoryTcaseRelation":{"id":"r1"}}]}`,
		"GET /stories/get_story_step_list":         `{"status":1,"data":[{"WorkitemStepInfo":{"id":"step1"}}]}`,
		"GET /stories/count_by_categories":         okCount,
	})
	flagStoryExtraViewConfID = "view1"
	if err := runNewCmd(t, func() error { return runStoryByView(nil, nil) }); err != nil {
		t.Fatalf("by-view: %v", err)
	}
	flagStoryID = "s1"
	if err := runNewCmd(t, func() error { return runStorySecretInfo(nil, nil) }); err != nil {
		t.Fatalf("secret-info: %v", err)
	}
	if err := runNewCmd(t, func() error { return runStorySecrets(nil, nil) }); err != nil {
		t.Fatalf("secrets: %v", err)
	}
	if err := runNewCmd(t, func() error { return runStorySecretsCount(nil, nil) }); err != nil {
		t.Fatalf("secrets count: %v", err)
	}
	if err := runNewCmd(t, func() error { return runStoryCountByCategories(nil, nil) }); err != nil {
		t.Fatalf("count by categories: %v", err)
	}
	if f.lastPath != "/stories/count_by_categories" {
		t.Errorf("last path = %q", f.lastPath)
	}
}

func TestSettingAPIs_SuccessPaths(t *testing.T) {
	resetFlags()
	f := setupNewCmds(t, map[string]string{
		"GET /bugs/custom_fields_settings":   `{"status":1,"data":[{"CustomFieldConfig":{"id":"f1"}}]}`,
		"GET /iterations/template_list":      `{"status":1,"data":[{"WorkitemTemplate":{"id":"t1"}}]}`,
		"GET /bugs/get_default_bug_template": `{"status":1,"data":[{"WorkitemTemplateField":{"id":"f2"}}]}`,
		"POST /bugs/filter_to_query_token":   `{"status":1,"data":{"queryToken":"q"}}`,
		"POST /bugs/ids_to_query_token":      `{"status":1,"data":{"queryToken":"q"}}`,
	})
	if err := runNewCmd(t, func() error { return runFsBugCustomFields(nil, nil) }); err != nil {
		t.Fatalf("bug custom fields: %v", err)
	}
	if err := runNewCmd(t, func() error { return runSaIterTemplateList(nil, nil) }); err != nil {
		t.Fatalf("iteration template list: %v", err)
	}
	flagSettingTemplateID = "tpl1"
	if err := runNewCmd(t, func() error { return runSaBugTemplateFields(nil, nil) }); err != nil {
		t.Fatalf("bug template fields: %v", err)
	}
	flagFilter = []string{"status=EQ<new>"}
	if err := runNewCmd(t, func() error { return runSaBugFilterToToken(nil, nil) }); err != nil {
		t.Fatalf("bug filter-to-token: %v", err)
	}
	if f.lastPath != "/bugs/filter_to_query_token" {
		t.Errorf("last path = %q", f.lastPath)
	}
	flagSettingIDs = "1,2"
	if err := runNewCmd(t, func() error { return runSaBugIDsToToken(nil, nil) }); err != nil {
		t.Fatalf("bug ids-to-token: %v", err)
	}
}

func TestThirdRelation_SuccessPaths(t *testing.T) {
	resetFlags()
	f := setupNewCmds(t, map[string]string{
		"POST /third_relations":   `{"status":1,"data":{"ThirdRelations":{"id":"tr1"}}}`,
		"GET /third_relations":    `{"status":1,"data":[{"ThirdRelations":{"id":"tr1"}}]}`,
		"DELETE /third_relations": `{"status":1,"data":{"result":true}}`,
	})
	flagThirdRelationSourceProjectID, flagThirdRelationSourceID = "p1", "build1"
	flagThirdRelationTapdID, flagThirdRelationTapdType = "s1", "story"
	flagThirdRelationOperator = "zhangsan"
	if err := runNewCmd(t, func() error { return runThirdRelationAdd(nil, nil) }); err != nil {
		t.Fatalf("third-relation add: %v", err)
	}
	if f.lastPath != "/third_relations" {
		t.Errorf("add path = %q", f.lastPath)
	}
	if err := runNewCmd(t, func() error { return runThirdRelationList(nil, nil) }); err != nil {
		t.Fatalf("third-relation list: %v", err)
	}
	flagThirdRelationID = "tr1"
	if err := runNewCmd(t, func() error { return runThirdRelationDelete(nil, nil) }); err != nil {
		t.Fatalf("third-relation delete: %v", err)
	}
}

// renderSpecText 渲染参考卡文本（printSpecOutput 写入 os.File，用临时文件代替 os.Stdout）
func renderSpecText(t *testing.T) string {
	t.Helper()
	coreLines, addedLines, advancedLines := buildSpecLines(rootCmd)
	tmp, err := os.CreateTemp(t.TempDir(), "help-*.txt")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	printSpecOutput(tmp, rootCmd, coreLines, addedLines, advancedLines)
	_ = tmp.Close()
	raw, err := os.ReadFile(tmp.Name())
	if err != nil {
		t.Fatalf("read help output: %v", err)
	}
	return string(raw)
}

// TestHelp_ThreeSections 参考卡分为 核心命令 → 新增子命令 → 高级命令，新增能力只往后追加
func TestHelp_ThreeSections(t *testing.T) {
	coreLines, addedLines, advancedLines := buildSpecLines(rootCmd)
	if len(coreLines) == 0 || len(addedLines) == 0 || len(advancedLines) == 0 {
		t.Fatalf("三个区域都应非空：core=%d added=%d advanced=%d", len(coreLines), len(addedLines), len(advancedLines))
	}
	for _, l := range coreLines {
		if !isCoreCommand(l.group, l.leafName) {
			t.Errorf("%q 不属于核心命令，不应出现在核心区", l.text)
		}
	}
	for _, l := range addedLines {
		if !isListedGroup(l.group) || isCoreCommand(l.group, l.leafName) {
			t.Errorf("%q 不属于新增子命令区", l.text)
		}
	}
	for _, l := range advancedLines {
		if isListedGroup(l.group) {
			t.Errorf("%q 属于既有分组，不应出现在高级命令区", l.text)
		}
	}

	out := renderSpecText(t)
	const addedHeader = "# ─── 新增子命令 ───"
	const header = "# ─── 高级命令 ───"
	addedIdx := strings.Index(out, addedHeader)
	idx := strings.Index(out, header)
	if addedIdx < 0 || idx < 0 || addedIdx > idx {
		t.Fatalf("分区标题顺序错误: added=%d advanced=%d", addedIdx, idx)
	}
	head, mid, tail := out[:addedIdx], out[addedIdx+len(addedHeader):idx], out[idx+len(header):]

	// 既有分组的新子命令排在核心命令之后、高级命令之前
	for _, cmd := range []string{"tapd story by-view", "tapd story secrets"} {
		if !strings.Contains(mid, cmd) {
			t.Errorf("新增子命令 %q 应排在新增子命令区", cmd)
		}
		if strings.Contains(head, cmd) {
			t.Errorf("新增子命令 %q 不应混入核心命令区", cmd)
		}
		if strings.Contains(tail, cmd) {
			t.Errorf("新增子命令 %q 不应出现在高级命令区", cmd)
		}
	}
	// 高级命令标题之后必须逐行列出高级分组（例如 board、mini-item），不能只有标题
	for _, cmd := range []string{"tapd board ", "tapd mini-item ", "tapd baseline "} {
		if !strings.Contains(tail, cmd) {
			t.Errorf("高级命令标题之后缺少 %q", cmd)
		}
	}
	// 核心命令不能被推到子命令之后
	if i, j := strings.Index(head, "tapd story list"), strings.Index(mid, "tapd story by-view"); i < 0 || j < 0 || i > len(head)-1 {
		t.Errorf("核心命令 tapd story list 应在核心区，tapd story by-view 应在新增子命令区（core=%d added=%d）", i, j)
	}
}
