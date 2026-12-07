// Package cmd 中的 story.go 实现了需求管理命令
package cmd

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/studyzy/tapd-ai-cli/internal/output"
	"github.com/studyzy/tapd-sdk-go/model"
)

var (
	flagStatus              string
	flagOwner               string
	flagIterationID         string
	flagLimit               int
	flagPage                int
	flagName                string
	flagDescription         string
	flagDescFile            string
	flagPriority            string
	flagParentID            string
	flagLabel               string
	flagCC                  string
	flagDeveloper           string
	flagCategoryID          string
	flagBegin               string
	flagDue                 string
	flagModule              string
	flagResolution          string
	flagEffort              string
	flagCustomField         []string
	flagFields              string
	flagTemplatedID         string
	flagStoryWorkitemTypeID string
)

// storyCmd 是 story 父命令
var storyCmd = &cobra.Command{
	Use:   "story",
	Short: "需求管理",
}

var storyListCmd = &cobra.Command{
	Use:   "list",
	Short: "查询需求列表",
	RunE:  runStoryList,
}

var storyShowCmd = &cobra.Command{
	Use:   "show <story_id>",
	Short: "查看需求详情",
	Long:  "查看需求详情。<story_id> 支持 TAPD 长 ID，或 ≤9 位的短号（短号会按当前 workspace 自动展开）。",
	Args:  cobra.ExactArgs(1),
	RunE:  runStoryShow,
}

var storyCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建需求",
	Long: `创建需求，描述支持三种输入方式：
  1. --description <text>  直接传入描述文本
  2. --file <path>         从本地文件读取描述内容
  3. echo "..." | tapd story create --name <title>  通过 stdin 管道输入`,
	RunE: runStoryCreate,
}

var storyUpdateCmd = &cobra.Command{
	Use:   "update <story_id>",
	Short: "更新需求",
	Long: `更新需求。<story_id> 支持 TAPD 长 ID，或 ≤9 位的短号（短号会按当前 workspace 自动展开）。
描述支持三种输入方式：
  1. --description <text>  直接传入描述文本
  2. --file <path>         从本地文件读取描述内容
  3. echo "..." | tapd story update <story_id>  通过 stdin 管道输入`,
	Args: cobra.ExactArgs(1),
	RunE: runStoryUpdate,
}

var storyCountCmd = &cobra.Command{
	Use:   "count",
	Short: "查询需求数量",
	RunE:  runStoryCount,
}

var storyTodoCmd = &cobra.Command{
	Use:   "todo",
	Short: "查询当前用户待办需求",
	RunE:  runStoryTodo,
}

func init() {
	storyListCmd.Flags().StringVar(&flagStatus, "status", "", "按状态筛选（用 workflow status-map 查询可用值）")
	storyListCmd.Flags().StringVar(&flagOwner, "owner", "", "按处理人筛选")
	storyListCmd.Flags().StringVar(&flagIterationID, "iteration-id", "", "按迭代 ID 筛选")
	storyListCmd.Flags().StringVar(&flagName, "name", "", "按标题模糊匹配")
	storyListCmd.Flags().StringVar(&flagPriority, "priority", "", "按优先级筛选")
	storyListCmd.Flags().StringVar(&flagCategoryID, "category-id", "", "按需求分类 ID 筛选")
	storyListCmd.Flags().StringVar(&flagLabel, "label", "", "按标签筛选")
	storyListCmd.Flags().StringVar(&flagOrder, "order", "", "排序规则（如 \"created desc\"）")
	storyListCmd.Flags().StringVar(&flagFields, "fields", "", "自定义返回字段列表（逗号分隔，如 \"id,name,status,module\"）")
	storyListCmd.Flags().IntVar(&flagLimit, "limit", 10, "返回数量限制")
	storyListCmd.Flags().IntVar(&flagPage, "page", 1, "页码")

	storyCreateCmd.Flags().StringVar(&flagName, "name", "", "需求标题（必需）")
	storyCreateCmd.Flags().StringVar(&flagDescription, "description", "", "描述")
	storyCreateCmd.Flags().StringVar(&flagDescFile, "file", "", "从本地文件读取描述内容")
	storyCreateCmd.Flags().StringVar(&flagOwner, "owner", "", "处理人")
	storyCreateCmd.Flags().StringVar(&flagPriority, "priority", "", "优先级（High/Middle/Low/Nice To Have）")
	storyCreateCmd.Flags().StringVar(&flagIterationID, "iteration-id", "", "关联迭代 ID")
	storyCreateCmd.Flags().StringVar(&flagParentID, "parent-id", "", "父需求 ID（创建子需求时使用）")
	storyCreateCmd.Flags().StringVar(&flagDeveloper, "developer", "", "开发人员")
	storyCreateCmd.Flags().StringVar(&flagCC, "cc", "", "抄送人")
	storyCreateCmd.Flags().StringVar(&flagCategoryID, "category-id", "", "需求分类 ID")
	storyCreateCmd.Flags().StringVar(&flagBegin, "begin", "", "预计开始日期（格式：2006-01-02）")
	storyCreateCmd.Flags().StringVar(&flagDue, "due", "", "预计结束日期（格式：2006-01-02）")
	storyCreateCmd.Flags().StringVar(&flagLabel, "label", "", "标签（多个以竖线分隔）")
	storyCreateCmd.Flags().StringVar(&flagTemplatedID, "templated-id", "", "需求模板 ID（可用 story template list 查询）")
	storyCreateCmd.Flags().StringVar(&flagStoryWorkitemTypeID, "workitem-type-id", "", "需求类别 ID")
	storyCreateCmd.Flags().StringArrayVar(&flagCustomField, "custom-field", nil, "自定义字段（可重复，格式：key=value）")

	storyUpdateCmd.Flags().StringVar(&flagName, "name", "", "新标题")
	storyUpdateCmd.Flags().StringVar(&flagDescription, "description", "", "新描述")
	storyUpdateCmd.Flags().StringVar(&flagDescFile, "file", "", "从本地文件读取描述内容")
	storyUpdateCmd.Flags().StringVar(&flagStatus, "status", "", "新状态（用 workflow status-map 查询可用值）")
	storyUpdateCmd.Flags().StringVar(&flagOwner, "owner", "", "新处理人")
	storyUpdateCmd.Flags().StringVar(&flagPriority, "priority", "", "新优先级（High/Middle/Low/Nice To Have）")
	storyUpdateCmd.Flags().StringVar(&flagIterationID, "iteration-id", "", "新迭代 ID")
	storyUpdateCmd.Flags().StringVar(&flagDeveloper, "developer", "", "新开发人员")
	storyUpdateCmd.Flags().StringVar(&flagCC, "cc", "", "新抄送人")
	storyUpdateCmd.Flags().StringVar(&flagCurrentUser, "current-user", "", "变更人")
	storyUpdateCmd.Flags().StringVar(&flagCategoryID, "category-id", "", "新需求分类 ID")
	storyUpdateCmd.Flags().StringVar(&flagBegin, "begin", "", "新预计开始日期（格式：2006-01-02）")
	storyUpdateCmd.Flags().StringVar(&flagDue, "due", "", "新预计结束日期（格式：2006-01-02）")
	storyUpdateCmd.Flags().StringVar(&flagLabel, "label", "", "新标签（多个以竖线分隔）")
	storyUpdateCmd.Flags().StringVar(&flagModule, "module", "", "新模块")
	storyUpdateCmd.Flags().StringVar(&flagEffort, "effort", "", "新预估工时")
	storyUpdateCmd.Flags().StringArrayVar(&flagCustomField, "custom-field", nil, "自定义字段（可重复，格式：key=value）")

	storyListCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	storyCountCmd.Flags().StringVar(&flagStatus, "status", "", "按状态筛选（用 workflow status-map 查询可用值）")
	storyCountCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	storyTodoCmd.Flags().IntVar(&flagLimit, "limit", 10, "返回数量限制")
	storyTodoCmd.Flags().IntVar(&flagPage, "page", 1, "页码")

	storyCmd.AddCommand(storyListCmd, storyShowCmd, storyCreateCmd, storyUpdateCmd, storyCountCmd, storyTodoCmd)
	rootCmd.AddCommand(storyCmd)
}

func runStoryList(cmd *cobra.Command, args []string) error {
	fields := "id,name,status,owner,modified"
	if flagFields != "" {
		fields = flagFields
	}
	req := &model.ListStoriesRequest{
		WorkspaceID:   flagWorkspaceID,
		Name:          flagName,
		Status:        flagStatus,
		Owner:         flagOwner,
		IterationID:   flagIterationID,
		PriorityLabel: flagPriority,
		CategoryID:    flagCategoryID,
		Label:         flagLabel,
		Order:         flagOrder,
		Fields:        fields,
		Limit:         flagLimit,
		Page:          flagPage,
	}
	stories, err := listWithFilters[model.Story](cmdContext(cmd), apiClient, "/stories", req.ToParams(), flagFilter, "Story")
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}

	total, _ := countWithFilters(cmdContext(cmd), apiClient, "/stories/count", dropListOnlyParams(req.ToParams()), flagFilter)

	resp := &model.ListResponse{
		Items:   stories,
		Total:   total,
		Page:    flagPage,
		Limit:   flagLimit,
		HasMore: total > flagPage*flagLimit,
	}
	return output.PrintJSON(os.Stdout, resp, !flagPretty)
}

func runStoryShow(cmd *cobra.Command, args []string) error {
	// 短号自动展开为 TAPD 长 ID，向 SDK / printComments 传同一个展开后的 id
	id := expandShortID(args[0], flagWorkspaceID)
	story, err := apiClient.GetStory(context.Background(), flagWorkspaceID, id)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	story.Description = htmlToMarkdown(story.Description)
	if err := printDetail(story, "description"); err != nil {
		return err
	}
	printComments(flagWorkspaceID, "stories", id)
	return nil
}

func runStoryCreate(cmd *cobra.Command, args []string) error {
	if flagName == "" {
		output.PrintError(os.Stderr, "missing_parameter", "--name is required", "Usage: tapd story create --name <title>")
		os.Exit(output.ExitParamError)
		return nil
	}

	description, err := readDescription()
	if err != nil {
		output.PrintError(os.Stderr, "file_error", err.Error(), "Check that the file path is correct and readable")
		os.Exit(output.ExitParamError)
		return nil
	}

	req := &model.CreateStoryRequest{
		WorkspaceID:    flagWorkspaceID,
		Name:           flagName,
		Description:    description,
		Owner:          flagOwner,
		Creator:        ensureNick(),
		PriorityLabel:  flagPriority,
		IterationID:    flagIterationID,
		ParentID:       flagParentID,
		Developer:      flagDeveloper,
		CC:             flagCC,
		CategoryID:     flagCategoryID,
		Begin:          flagBegin,
		Due:            flagDue,
		Label:          flagLabel,
		TemplatedID:    flagTemplatedID,
		WorkitemTypeID: flagStoryWorkitemTypeID,
		CustomFields:   parseCustomFields(flagCustomField),
	}
	story, err := apiClient.CreateStory(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	return printSuccessResponse(story.ID, story.URL, "")
}

func runStoryUpdate(cmd *cobra.Command, args []string) error {
	description, err := readDescription()
	if err != nil {
		output.PrintError(os.Stderr, "file_error", err.Error(), "Check that the file path is correct and readable")
		os.Exit(output.ExitParamError)
		return nil
	}

	// 短号自动展开为 TAPD 长 ID
	id := expandShortID(args[0], flagWorkspaceID)
	req := &model.UpdateStoryRequest{
		WorkspaceID:   flagWorkspaceID,
		ID:            id,
		Name:          flagName,
		Description:   description,
		VStatus:       flagStatus,
		Owner:         flagOwner,
		PriorityLabel: flagPriority,
		IterationID:   flagIterationID,
		Developer:     flagDeveloper,
		CC:            flagCC,
		CurrentUser:   flagCurrentUser,
		CategoryID:    flagCategoryID,
		Begin:         flagBegin,
		Due:           flagDue,
		Label:         flagLabel,
		Module:        flagModule,
		Effort:        flagEffort,
		CustomFields:  parseCustomFields(flagCustomField),
	}
	story, err := apiClient.UpdateStory(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	return printSuccessResponse(story.ID, fmt.Sprintf("%s/%s/prong/stories/view/%s", apiClient.WebURL(), flagWorkspaceID, story.ID), "")
}

func runStoryCount(cmd *cobra.Command, args []string) error {
	req := &model.CountStoriesRequest{
		WorkspaceID: flagWorkspaceID,
		Status:      flagStatus,
	}
	count, err := countWithFilters(context.Background(), apiClient, "/stories/count", req.ToParams(), flagFilter)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}

func runStoryTodo(cmd *cobra.Command, args []string) error {
	req := &model.GetTodoRequest{
		WorkspaceID: flagWorkspaceID,
		EntityType:  "story",
		Limit:       flagLimit,
		Page:        flagPage,
	}
	stories, err := apiClient.GetTodoStories(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}

	resp := &model.ListResponse{
		Items: stories,
		Page:  flagPage,
		Limit: flagLimit,
	}
	return output.PrintJSON(os.Stdout, resp, !flagPretty)
}

// readDescription 从 --description、--file 或 stdin 读取描述内容
// 优先级：--description > --file > stdin
// TAPD API 的 description 字段期望 HTML 格式，因此自动将 Markdown 转换为 HTML
func readDescription() (string, error) {
	var content string
	if flagDescription != "" {
		content = flagDescription
	} else if flagDescFile != "" {
		data, err := os.ReadFile(flagDescFile)
		if err != nil {
			return "", err
		}
		content = string(data)
	} else {
		// 尝试从 stdin 读取（仅当 stdin 不是终端时）
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return "", err
			}
			content = string(data)
		}
	}
	if content != "" {
		content = resolveLocalImages(content)
		content = markdownToHTML(content)
	}
	return content, nil
}

// addOptionalParam 当值非空时添加到参数 map
func addOptionalParam(params map[string]string, key, value string) {
	if value != "" {
		params[key] = value
	}
}
