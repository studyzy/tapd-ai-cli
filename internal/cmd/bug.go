// Package cmd 中的 bug.go 实现了缺陷管理命令
package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/studyzy/tapd-ai-cli/internal/output"
	"github.com/studyzy/tapd-sdk-go/model"
)

var (
	flagSeverity     string
	flagTitle        string
	flagReporter     string
	flagCurrentOwner string
)

// bugCmd 是 bug 父命令
var bugCmd = &cobra.Command{
	Use:   "bug",
	Short: "缺陷管理",
}

var bugListCmd = &cobra.Command{
	Use:   "list",
	Short: "查询缺陷列表",
	RunE:  runBugList,
}

var bugShowCmd = &cobra.Command{
	Use:   "show <bug_id>",
	Short: "查看缺陷详情",
	Long:  "查看缺陷详情。<bug_id> 支持 TAPD 长 ID，或 ≤9 位的短号（短号会按当前 workspace 自动展开）。",
	Args:  cobra.ExactArgs(1),
	RunE:  runBugShow,
}

var bugCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建缺陷",
	Long: `创建缺陷，描述支持三种输入方式：
  1. --description <text>  直接传入描述文本
  2. --file <path>         从本地文件读取描述内容
  3. echo "..." | tapd bug create --title <title>  通过 stdin 管道输入`,
	RunE: runBugCreate,
}

var bugUpdateCmd = &cobra.Command{
	Use:   "update <bug_id>",
	Short: "更新缺陷",
	Long: `更新缺陷。<bug_id> 支持 TAPD 长 ID，或 ≤9 位的短号（短号会按当前 workspace 自动展开）。
描述支持三种输入方式：
  1. --description <text>  直接传入描述文本
  2. --file <path>         从本地文件读取描述内容
  3. echo "..." | tapd bug update <bug_id>  通过 stdin 管道输入`,
	Args: cobra.ExactArgs(1),
	RunE: runBugUpdate,
}

var bugCountCmd = &cobra.Command{
	Use:   "count",
	Short: "查询缺陷数量",
	RunE:  runBugCount,
}

var bugTodoCmd = &cobra.Command{
	Use:   "todo",
	Short: "查询当前用户待办缺陷",
	RunE:  runBugTodo,
}

func init() {
	bugListCmd.Flags().StringVar(&flagStatus, "status", "", "按状态筛选（用 workflow status-map 查询可用值）")
	bugListCmd.Flags().StringVar(&flagOwner, "owner", "", "按处理人筛选")
	bugListCmd.Flags().StringVar(&flagPriority, "priority", "", "按优先级筛选（urgent/high/medium/low/insignificant）")
	bugListCmd.Flags().StringVar(&flagSeverity, "severity", "", "按严重程度筛选（fatal/serious/normal/prompt/advice）")
	bugListCmd.Flags().StringVar(&flagTitle, "title", "", "按标题模糊匹配")
	bugListCmd.Flags().StringVar(&flagIterationID, "iteration-id", "", "按迭代 ID 筛选")
	bugListCmd.Flags().StringVar(&flagModule, "module", "", "按模块筛选")
	bugListCmd.Flags().StringVar(&flagLabel, "label", "", "按标签筛选")
	bugListCmd.Flags().StringVar(&flagReporter, "reporter", "", "按创建人筛选")
	bugListCmd.Flags().StringVar(&flagOrder, "order", "", "排序规则（如 \"created desc\"）")
	bugListCmd.Flags().StringVar(&flagFields, "fields", "", "自定义返回字段列表（逗号分隔，如 \"id,title,status,module\"）")
	bugListCmd.Flags().IntVar(&flagLimit, "limit", 10, "返回数量限制")
	bugListCmd.Flags().IntVar(&flagPage, "page", 1, "页码")

	bugCreateCmd.Flags().StringVar(&flagTitle, "title", "", "缺陷标题（必需）")
	bugCreateCmd.Flags().StringVar(&flagDescription, "description", "", "描述")
	bugCreateCmd.Flags().StringVar(&flagDescFile, "file", "", "从本地文件读取描述内容")
	bugCreateCmd.Flags().StringVar(&flagPriority, "priority", "", "优先级（urgent/high/medium/low/insignificant）")
	bugCreateCmd.Flags().StringVar(&flagSeverity, "severity", "", "严重程度（fatal/serious/normal/prompt/advice）")
	bugCreateCmd.Flags().StringVar(&flagCurrentOwner, "current-owner", "", "处理人")
	bugCreateCmd.Flags().StringVar(&flagCC, "cc", "", "抄送人")
	bugCreateCmd.Flags().StringVar(&flagIterationID, "iteration-id", "", "关联迭代 ID")
	bugCreateCmd.Flags().StringVar(&flagModule, "module", "", "模块")
	bugCreateCmd.Flags().StringVar(&flagLabel, "label", "", "标签（多个以竖线分隔）")
	bugCreateCmd.Flags().StringVar(&flagBegin, "begin", "", "预计开始日期（格式：2006-01-02）")
	bugCreateCmd.Flags().StringVar(&flagDue, "due", "", "预计结束日期（格式：2006-01-02）")
	bugCreateCmd.Flags().StringArrayVar(&flagCustomField, "custom-field", nil, "自定义字段（可重复，格式：key=value）")

	bugUpdateCmd.Flags().StringVar(&flagTitle, "title", "", "新标题")
	bugUpdateCmd.Flags().StringVar(&flagDescription, "description", "", "新描述")
	bugUpdateCmd.Flags().StringVar(&flagDescFile, "file", "", "从本地文件读取描述内容")
	bugUpdateCmd.Flags().StringVar(&flagStatus, "status", "", "新状态（用 workflow status-map 查询可用值）")
	bugUpdateCmd.Flags().StringVar(&flagPriority, "priority", "", "新优先级（urgent/high/medium/low/insignificant）")
	bugUpdateCmd.Flags().StringVar(&flagSeverity, "severity", "", "新严重程度（fatal/serious/normal/prompt/advice）")
	bugUpdateCmd.Flags().StringVar(&flagOwner, "owner", "", "新处理人（current_owner）")
	bugUpdateCmd.Flags().StringVar(&flagCC, "cc", "", "新抄送人")
	bugUpdateCmd.Flags().StringVar(&flagModule, "module", "", "新模块")
	bugUpdateCmd.Flags().StringVar(&flagLabel, "label", "", "新标签（多个以竖线分隔）")
	bugUpdateCmd.Flags().StringVar(&flagBegin, "begin", "", "新预计开始日期（格式：2006-01-02）")
	bugUpdateCmd.Flags().StringVar(&flagDue, "due", "", "新预计结束日期（格式：2006-01-02）")
	bugUpdateCmd.Flags().StringVar(&flagCurrentUser, "current-user", "", "变更人")
	bugUpdateCmd.Flags().StringVar(&flagResolution, "resolution", "", "解决方法")
	bugUpdateCmd.Flags().StringArrayVar(&flagCustomField, "custom-field", nil, "自定义字段（可重复，格式：key=value）")

	bugListCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	bugCountCmd.Flags().StringVar(&flagStatus, "status", "", "按状态筛选（用 workflow status-map 查询可用值）")
	bugCountCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	bugTodoCmd.Flags().IntVar(&flagLimit, "limit", 10, "返回数量限制")
	bugTodoCmd.Flags().IntVar(&flagPage, "page", 1, "页码")

	bugCmd.AddCommand(bugListCmd, bugShowCmd, bugCreateCmd, bugUpdateCmd, bugCountCmd, bugTodoCmd)
	rootCmd.AddCommand(bugCmd)
}

func runBugList(cmd *cobra.Command, args []string) error {
	fields := "id,title,status,current_owner,severity,modified"
	if flagFields != "" {
		fields = flagFields
	}
	req := &model.ListBugsRequest{
		WorkspaceID:   flagWorkspaceID,
		Title:         flagTitle,
		CurrentOwner:  flagOwner,
		PriorityLabel: flagPriority,
		Severity:      flagSeverity,
		Status:        flagStatus,
		IterationID:   flagIterationID,
		Module:        flagModule,
		Label:         flagLabel,
		Reporter:      flagReporter,
		Order:         flagOrder,
		Fields:        fields,
		Limit:         flagLimit,
		Page:          flagPage,
	}
	bugs, err := listWithFilters[model.Bug](cmdContext(cmd), apiClient, "/bugs", req.ToParams(), flagFilter, "Bug")
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}

	total, _ := countWithFilters(cmdContext(cmd), apiClient, "/bugs/count", dropListOnlyParams(req.ToParams()), flagFilter)

	resp := &model.ListResponse{
		Items:   bugs,
		Total:   total,
		Page:    flagPage,
		Limit:   flagLimit,
		HasMore: total > flagPage*flagLimit,
	}
	return output.PrintJSON(os.Stdout, resp, !flagPretty)
}

func runBugShow(cmd *cobra.Command, args []string) error {
	// 短号自动展开为 TAPD 长 ID，向 SDK / printComments 传同一个展开后的 id
	id := expandShortID(args[0], flagWorkspaceID)
	bug, err := apiClient.GetBug(context.Background(), flagWorkspaceID, id)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	bug.Description = htmlToMarkdown(bug.Description)
	if err := printDetail(bug, "description"); err != nil {
		return err
	}
	printComments(flagWorkspaceID, "bug", id)
	return nil
}

func runBugCreate(cmd *cobra.Command, args []string) error {
	if flagTitle == "" {
		output.PrintError(os.Stderr, "missing_parameter", "--title is required", "Usage: tapd bug create --title <title>")
		os.Exit(output.ExitParamError)
		return nil
	}

	description, err := readDescription()
	if err != nil {
		output.PrintError(os.Stderr, "file_error", err.Error(), "Check that the file path is correct and readable")
		os.Exit(output.ExitParamError)
		return nil
	}

	req := &model.CreateBugRequest{
		WorkspaceID:   flagWorkspaceID,
		Title:         flagTitle,
		Description:   description,
		Reporter:      ensureNick(),
		PriorityLabel: flagPriority,
		Severity:      flagSeverity,
		CurrentOwner:  flagCurrentOwner,
		CC:            flagCC,
		IterationID:   flagIterationID,
		Module:        flagModule,
		Label:         flagLabel,
		Begin:         flagBegin,
		Due:           flagDue,
		CustomFields:  parseCustomFields(flagCustomField),
	}
	bug, err := apiClient.CreateBug(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	return printSuccessResponse(bug.ID, bug.URL, "")
}

func runBugUpdate(cmd *cobra.Command, args []string) error {
	description, err := readDescription()
	if err != nil {
		output.PrintError(os.Stderr, "file_error", err.Error(), "Check that the file path is correct and readable")
		os.Exit(output.ExitParamError)
		return nil
	}

	// 短号自动展开为 TAPD 长 ID
	id := expandShortID(args[0], flagWorkspaceID)
	req := &model.UpdateBugRequest{
		WorkspaceID:   flagWorkspaceID,
		ID:            id,
		Title:         flagTitle,
		Description:   description,
		VStatus:       flagStatus,
		PriorityLabel: flagPriority,
		Severity:      flagSeverity,
		CurrentOwner:  flagOwner,
		CC:            flagCC,
		Module:        flagModule,
		Label:         flagLabel,
		Begin:         flagBegin,
		Due:           flagDue,
		CurrentUser:   flagCurrentUser,
		Resolution:    flagResolution,
		CustomFields:  parseCustomFields(flagCustomField),
	}
	bug, err := apiClient.UpdateBug(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}

	// 把服务端返回的"更新后实际状态/处理人"一并吐进成功输出：
	// TAPD 的 update 接口会回传更新后的工单对象，bug.Status / bug.CurrentOwner
	// 即服务端实际生效的值。调用方据此即可确认状态已落地，无需再 `bug show` 验一次（省 TAPD API）。
	// 若请求了 status 但返回值不符（workflow 拒绝该流转 / 缺 resolution 等），打 warning 提醒。
	if flagStatus != "" && bug.Status != "" && bug.Status != flagStatus {
		fmt.Fprintf(os.Stderr, "WARNING: 请求 status=%s，但服务端返回 status=%s（流转可能未生效，检查 workflow / resolution 等必填项）\n", flagStatus, bug.Status)
	}
	return output.PrintJSON(os.Stdout, map[string]interface{}{
		"success":        true,
		"id":             bug.ID,
		"url":            fmt.Sprintf("%s/%s/bugtrace/bugs/view/%s", apiClient.WebURL(), flagWorkspaceID, bug.ID),
		"current_status": bug.Status,
		"current_owner":  bug.CurrentOwner,
	}, !flagPretty)
}

func runBugCount(cmd *cobra.Command, args []string) error {
	req := &model.CountBugsRequest{
		WorkspaceID: flagWorkspaceID,
		Status:      flagStatus,
	}
	count, err := countWithFilters(context.Background(), apiClient, "/bugs/count", req.ToParams(), flagFilter)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}

func runBugTodo(cmd *cobra.Command, args []string) error {
	req := &model.GetTodoRequest{
		WorkspaceID: flagWorkspaceID,
		EntityType:  "bug",
		Limit:       flagLimit,
		Page:        flagPage,
	}
	bugs, err := apiClient.GetTodoBugs(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}

	resp := &model.ListResponse{
		Items: bugs,
		Page:  flagPage,
		Limit: flagLimit,
	}
	return output.PrintJSON(os.Stdout, resp, !flagPretty)
}
