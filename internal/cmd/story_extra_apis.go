// Package cmd 中的 story_extra_apis.go 实现了 SDK story_extras.go 中其余需求扩展接口命令
package cmd

import (
	"context"
	"encoding/json"
	"os"

	"github.com/spf13/cobra"
	"github.com/studyzy/tapd-ai-cli/internal/output"
	"github.com/studyzy/tapd-sdk-go/model"
)

var (
	flagStoryExtraTcaseID          string // 测试用例 ID
	flagStoryExtraIncludeTestPlan  string // 是否包含测试计划
	flagStoryExtraBugID            string // 缺陷 ID
	flagStoryExtraRelatedID        string // 前后置关系终点需求 ID
	flagStoryExtraSrcField         string // 关系起点字段
	flagStoryExtraDstField         string // 关系终点字段
	flagStoryExtraTemplateID       string // 需求模板 ID
	flagStoryExtraUsePriorityLabel string // 是否将 priority 替换为 priority_label
	flagStoryExtraParentID         string // 父需求 ID
	flagStoryExtraWorkitemTypeID   string // 目标需求类别 ID
	flagStoryExtraViewConfID       string // 视图 ID
	flagStoryExtraStoryIDList      string // 批量操作的需求 ID 列表
	flagStoryExtraSecretScope      string // 保密状态
	flagStoryExtraAllowList        string // 保密白名单
	flagStoryExtraAddParticipant   string // 是否将参与人纳入保密范围
	flagStoryExtraOperationType    string // 保密信息操作模式
	flagStoryExtraBlockType        string // QueryToken 分组字段
	flagStoryExtraShowFields       string // QueryToken 显示字段
	flagStoryExtraIDs              string // 需求 ID 列表
	flagStoryExtraResetType        string // 并行工作流重置类型
	flagStoryExtraResetDst         string // 并行工作流重置目标
	flagStoryExtraStep             string // 并行工作流节点名
	flagStoryExtraCategoryID       string // 需求分类 ID
)

// storyTcaseAddCmd 创建需求与测试用例关联关系
var storyTcaseAddCmd = &cobra.Command{Use: "tcase-add", Short: "创建需求与测试用例关联关系", RunE: runStoryTcaseAdd}

// storyTcaseListCmd 查询需求与测试用例关联关系
var storyTcaseListCmd = &cobra.Command{Use: "tcase-list", Short: "查询需求与测试用例关联关系", RunE: runStoryTcaseList}

// storyBugRelationRemoveCmd 解除需求与缺陷的关联关系
var storyBugRelationRemoveCmd = &cobra.Command{Use: "bug-relation-remove", Short: "解除需求与缺陷的关联关系", RunE: runStoryBugRelationRemove}

// storyTimeRelationSaveCmd 批量新增或修改需求前后置关系
var storyTimeRelationSaveCmd = &cobra.Command{Use: "time-relation-save", Short: "新增或修改需求前后置关系", RunE: runStoryTimeRelationSave}

// storyDefaultTemplateCmd 获取需求默认模板字段
var storyDefaultTemplateCmd = &cobra.Command{Use: "default-template", Short: "获取需求模板字段", RunE: runStoryDefaultTemplate}

// storyStepsCmd 获取并行工作流需求节点信息
var storyStepsCmd = &cobra.Command{Use: "steps", Short: "获取并行工作流需求节点", RunE: runStorySteps}

// storyParentUpdateCmd 更新父需求
var storyParentUpdateCmd = &cobra.Command{Use: "parent-update", Short: "更新父需求", RunE: runStoryParentUpdate}

// storyWorkitemTypeChangeCmd 更新需求类别
var storyWorkitemTypeChangeCmd = &cobra.Command{Use: "workitem-type-change", Short: "更新需求类别", RunE: runStoryWorkitemTypeChange}

// storyByViewCmd 获取视图对应的需求列表
var storyByViewCmd = &cobra.Command{Use: "by-view", Short: "获取视图对应的需求列表", RunE: runStoryByView}

// storySecretInfoCmd 获取需求保密信息
var storySecretInfoCmd = &cobra.Command{Use: "secret-info", Short: "获取需求保密信息", RunE: runStorySecretInfo}

// storySecretsCmd 获取保密需求 ID 列表
var storySecretsCmd = &cobra.Command{Use: "secrets", Short: "获取保密需求 ID 列表", RunE: runStorySecrets}

// storySecretsCountCmd 获取保密需求数量
var storySecretsCountCmd = &cobra.Command{Use: "secrets-count", Short: "获取保密需求数量", RunE: runStorySecretsCount}

// storySecretsBatchUpdateCmd 批量修改需求保密信息
var storySecretsBatchUpdateCmd = &cobra.Command{Use: "secrets-batch-update", Short: "批量修改需求保密信息", RunE: runStorySecretsBatchUpdate}

// storyQueryTokenByFilterCmd 将需求过滤条件转换成 QueryToken
var storyQueryTokenByFilterCmd = &cobra.Command{Use: "query-token-by-filter", Short: "过滤条件转换成 QueryToken", RunE: runStoryQueryTokenByFilter}

// storyQueryTokenByIDsCmd 将需求 ID 列表转换成 QueryToken
var storyQueryTokenByIDsCmd = &cobra.Command{Use: "query-token-by-ids", Short: "需求 ID 转换成 QueryToken", RunE: runStoryQueryTokenByIDs}

// storyStepsResetCmd 重置并行工作流流程
var storyStepsResetCmd = &cobra.Command{Use: "steps-reset", Short: "重置并行工作流流程", RunE: runStoryStepsReset}

// storyStepStatusUpdateCmd 完成并行工作流进行中的节点
var storyStepStatusUpdateCmd = &cobra.Command{Use: "step-status-update", Short: "完成并行工作流节点", RunE: runStoryStepStatusUpdate}

// storyCountByCategoriesCmd 获取指定分类下需求数量
var storyCountByCategoriesCmd = &cobra.Command{Use: "count-by-categories", Short: "获取指定分类下需求数量", RunE: runStoryCountByCategories}

// init 注册全部需求扩展接口命令的标志并挂到已有的 story 父命令下
func init() {
	storyTcaseAddCmd.Flags().StringVar(&flagStoryID, "story-id", "", "需求 ID（必需）")
	storyTcaseAddCmd.Flags().StringVar(&flagStoryExtraTcaseID, "tcase-id", "", "测试用例 ID（多 ID 逗号分隔，最多 20 个，必需）")

	storyTcaseListCmd.Flags().StringVar(&flagStoryID, "story-id", "", "需求 ID（必需）")
	storyTcaseListCmd.Flags().StringVar(&flagStoryExtraIncludeTestPlan, "include-test-plan", "", "是否包含测试计划（0/1，默认 1）")
	storyTcaseListCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	storyBugRelationRemoveCmd.Flags().StringVar(&flagStoryID, "story-id", "", "需求 ID（必需）")
	storyBugRelationRemoveCmd.Flags().StringVar(&flagStoryExtraBugID, "bug-id", "", "缺陷 ID（必需）")
	storyBugRelationRemoveCmd.Flags().StringVar(&flagCurrentUser, "current-user", "", "操作人")

	storyTimeRelationSaveCmd.Flags().StringVar(&flagStoryID, "story-id", "", "起点需求 ID（必需）")
	storyTimeRelationSaveCmd.Flags().StringVar(&flagStoryExtraRelatedID, "related-id", "", "终点需求 ID（必需）")
	storyTimeRelationSaveCmd.Flags().StringVar(&flagStoryExtraSrcField, "src-field", "", "起点字段（begin/due）")
	storyTimeRelationSaveCmd.Flags().StringVar(&flagStoryExtraDstField, "dst-field", "", "终点字段（begin/due）")
	storyTimeRelationSaveCmd.Flags().StringVar(&flagCurrentUser, "current-user", "", "操作人 nick（默认取当前登录用户）")

	storyDefaultTemplateCmd.Flags().StringVar(&flagStoryExtraTemplateID, "template-id", "", "模板 ID（必需）")
	storyDefaultTemplateCmd.Flags().StringVar(&flagStoryExtraUsePriorityLabel, "use-priority-label", "", "是否将 priority 替换为 priority_label（0/1）")
	storyDefaultTemplateCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	storyStepsCmd.Flags().StringVar(&flagStoryID, "story-id", "", "需求 ID（必需）")
	storyStepsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	storyParentUpdateCmd.Flags().StringVar(&flagStoryID, "story-id", "", "需求 ID（必需）")
	storyParentUpdateCmd.Flags().StringVar(&flagStoryExtraParentID, "parent-id", "", "父需求 ID（必需）")

	storyWorkitemTypeChangeCmd.Flags().StringVar(&flagStoryID, "story-id", "", "需求 ID（必需）")
	storyWorkitemTypeChangeCmd.Flags().StringVar(&flagStoryExtraWorkitemTypeID, "workitem-type-id", "", "目标需求类别 ID（必需）")

	storyByViewCmd.Flags().StringVar(&flagStoryExtraViewConfID, "view-conf-id", "", "视图 ID（必需）")
	storyByViewCmd.Flags().StringVar(&flagCurrentUser, "current-user", "", "当前登录用户")
	storyByViewCmd.Flags().IntVar(&flagLimit, "limit", 0, "返回数量限制")
	storyByViewCmd.Flags().IntVar(&flagPage, "page", 0, "页码")
	storyByViewCmd.Flags().StringVar(&flagFields, "fields", "", "自定义返回字段列表（逗号分隔）")
	storyByViewCmd.Flags().StringArrayVar(&flagCustomField, "custom-field", nil, "基于视图的二次过滤字段（可重复，格式：key=value）")
	storyByViewCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	storySecretInfoCmd.Flags().StringVar(&flagStoryID, "story-id", "", "需求 ID（必需）")

	storySecretsCmd.Flags().IntVar(&flagLimit, "limit", 0, "返回数量限制（默认 30，最大 200）")
	storySecretsCmd.Flags().IntVar(&flagPage, "page", 0, "页码")
	storySecretsCmd.Flags().StringVar(&flagOrder, "order", "", "排序规则")
	storySecretsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	storySecretsCountCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	storySecretsBatchUpdateCmd.Flags().StringVar(&flagStoryExtraStoryIDList, "story-id-list", "", "需求 ID 列表（用 | 分隔，必需）")
	storySecretsBatchUpdateCmd.Flags().StringVar(&flagStoryExtraSecretScope, "secret-scope", "", "保密状态（public/secret，必需）")
	storySecretsBatchUpdateCmd.Flags().StringVar(&flagStoryExtraAllowList, "allow-list", "", "保密白名单（用 ; 分隔）")
	storySecretsBatchUpdateCmd.Flags().StringVar(&flagStoryExtraAddParticipant, "add-participant-fields", "", "是否将参与人纳入保密范围（true/false）")
	storySecretsBatchUpdateCmd.Flags().StringVar(&flagStoryExtraOperationType, "operation-type", "", "操作模式（0:覆盖/1:新增/2:删除）")
	storySecretsBatchUpdateCmd.Flags().StringVar(&flagCurrentUser, "current-user", "", "操作人 nick（默认取当前登录用户）")

	storyQueryTokenByFilterCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, "过滤条件（可重复，格式：field=value）")
	storyQueryTokenByFilterCmd.Flags().StringVar(&flagStoryExtraBlockType, "block-type", "", "分组字段")
	storyQueryTokenByFilterCmd.Flags().StringVar(&flagStoryExtraShowFields, "show-fields", "", "显示字段（逗号分隔）")

	storyQueryTokenByIDsCmd.Flags().StringVar(&flagStoryExtraIDs, "ids", "", "需求 ID 列表（逗号分隔，必需）")

	storyStepsResetCmd.Flags().StringVar(&flagStoryID, "story-id", "", "需求 ID（必需）")
	storyStepsResetCmd.Flags().StringVar(&flagStoryExtraResetType, "reset-type", "", "重置类型（status/step，必需）")
	storyStepsResetCmd.Flags().StringVar(&flagStoryExtraResetDst, "reset-dst", "", "需启用的状态或节点（必需）")

	storyStepStatusUpdateCmd.Flags().StringVar(&flagStoryID, "story-id", "", "需求 ID（必需）")
	storyStepStatusUpdateCmd.Flags().StringVar(&flagStoryExtraStep, "step", "", "当前进行中的节点（必需）")

	storyCountByCategoriesCmd.Flags().StringVar(&flagStoryExtraCategoryID, "category-id", "", "需求分类 ID（支持多 ID 逗号分隔）")
	storyCountByCategoriesCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	storyCmd.AddCommand(storyTcaseAddCmd, storyTcaseListCmd, storyBugRelationRemoveCmd,
		storyTimeRelationSaveCmd, storyDefaultTemplateCmd, storyStepsCmd,
		storyParentUpdateCmd, storyWorkitemTypeChangeCmd, storyByViewCmd,
		storySecretInfoCmd, storySecretsCmd, storySecretsCountCmd,
		storySecretsBatchUpdateCmd, storyQueryTokenByFilterCmd, storyQueryTokenByIDsCmd,
		storyStepsResetCmd, storyStepStatusUpdateCmd, storyCountByCategoriesCmd)
}

// storyExtraAPIError 输出 SDK 调用失败的错误并以 API 错误码退出
func storyExtraAPIError(err error) {
	output.PrintError(os.Stderr, "api_error", err.Error(), "")
	os.Exit(output.ExitAPIError)
}

// storyExtraRequire 校验必需标志，缺失时输出参数错误并以参数错误码退出
func storyExtraRequire(ok bool, message, usage string) {
	if ok {
		return
	}
	output.PrintError(os.Stderr, "missing_parameter", message, "Usage: "+usage)
	os.Exit(output.ExitParamError)
}

// runStoryTcaseAdd 调用 AddStoryTcase 创建需求与测试用例关联关系
func runStoryTcaseAdd(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "" && flagStoryExtraTcaseID != "",
		"--story-id and --tcase-id are required", "tapd story tcase-add --story-id <id> --tcase-id <ids>")
	req := &model.AddStoryTcaseRequest{
		WorkspaceID: flagWorkspaceID,
		StoryID:     flagStoryID,
		TcaseID:     flagStoryExtraTcaseID,
	}
	ids, err := apiClient.AddStoryTcase(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, ids, !flagPretty)
}

// runStoryTcaseList 调用 GetStoryTcase 查询需求与测试用例关联关系
func runStoryTcaseList(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "", "--story-id is required", "tapd story tcase-list --story-id <id>")
	req := &model.GetStoryTcaseRequest{
		WorkspaceID:     flagWorkspaceID,
		StoryID:         flagStoryID,
		IncludeTestPlan: flagStoryExtraIncludeTestPlan,
	}
	relations, err := listWithFilters[model.TestPlanStoryTcaseRelation](cmdContext(cmd), apiClient,
		"/stories/get_story_tcase", req.ToParams(), flagFilter, "TestPlanStoryTcaseRelation")
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, relations, !flagPretty)
}

// runStoryBugRelationRemove 调用 RemoveStoryBugRelations 解除需求与缺陷关联
func runStoryBugRelationRemove(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "" && flagStoryExtraBugID != "",
		"--story-id and --bug-id are required", "tapd story bug-relation-remove --story-id <id> --bug-id <id>")
	req := &model.RemoveStoryBugRelationsRequest{
		WorkspaceID: flagWorkspaceID,
		StoryID:     flagStoryID,
		BugID:       flagStoryExtraBugID,
		CurrentUser: flagCurrentUser,
	}
	ok, err := apiClient.RemoveStoryBugRelations(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, &model.SuccessResponse{Success: ok}, !flagPretty)
}

// runStoryTimeRelationSave 调用 SaveTimeRelations 新增或修改需求前后置关系
func runStoryTimeRelationSave(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "" && flagStoryExtraRelatedID != "",
		"--story-id and --related-id are required",
		"tapd story time-relation-save --story-id <id> --related-id <id>")
	req := &model.SaveTimeRelationsRequest{
		WorkspaceID: flagWorkspaceID,
		CurrentUser: requireCurrentUser("tapd story time-relation-save --story-id <id> --related-id <id>"),
		Relations: []model.SaveTimeRelationItem{{
			WorkitemID:    flagStoryID,
			DstWorkitemID: flagStoryExtraRelatedID,
			SrcField:      flagStoryExtraSrcField,
			DstField:      flagStoryExtraDstField,
		}},
	}
	ok, err := apiClient.SaveTimeRelations(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, &model.SuccessResponse{Success: ok}, !flagPretty)
}

// runStoryDefaultTemplate 调用 GetDefaultStoryTemplate 对应接口查询需求模板字段
func runStoryDefaultTemplate(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryExtraTemplateID != "", "--template-id is required",
		"tapd story default-template --template-id <id>")
	req := &model.GetDefaultStoryTemplateRequest{
		WorkspaceID:      flagWorkspaceID,
		TemplateID:       flagStoryExtraTemplateID,
		UsePriorityLabel: flagStoryExtraUsePriorityLabel,
	}
	fields, err := listWithFilters[model.WorkitemTemplateField](cmdContext(cmd), apiClient,
		"/stories/get_default_story_template", req.ToParams(), flagFilter, "WorkitemTemplateField")
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, fields, !flagPretty)
}

// runStorySteps 调用 GetStorySteps 对应接口查询并行工作流需求节点
func runStorySteps(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "", "--story-id is required", "tapd story steps --story-id <id>")
	req := &model.GetStoryStepsRequest{WorkspaceID: flagWorkspaceID, StoryID: flagStoryID}
	steps, err := listWithFilters[model.WorkitemStepInfo](cmdContext(cmd), apiClient,
		"/stories/get_story_step_list", req.ToParams(), flagFilter, "WorkitemStepInfo")
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, steps, !flagPretty)
}

// runStoryParentUpdate 调用 UpdateStoryParent 更新父需求
func runStoryParentUpdate(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "" && flagStoryExtraParentID != "",
		"--story-id and --parent-id are required", "tapd story parent-update --story-id <id> --parent-id <id>")
	req := &model.UpdateStoryParentRequest{
		WorkspaceID: flagWorkspaceID,
		StoryID:     flagStoryID,
		ParentID:    flagStoryExtraParentID,
	}
	story, err := apiClient.UpdateStoryParent(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return printSuccessResponse(story.ID, "", flagWorkspaceID)
}

// runStoryWorkitemTypeChange 调用 ChangeWorkitemType 更新需求类别
func runStoryWorkitemTypeChange(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "" && flagStoryExtraWorkitemTypeID != "",
		"--story-id and --workitem-type-id are required",
		"tapd story workitem-type-change --story-id <id> --workitem-type-id <id>")
	req := &model.ChangeWorkitemTypeRequest{
		WorkspaceID:    flagWorkspaceID,
		StoryID:        flagStoryID,
		WorkitemTypeID: flagStoryExtraWorkitemTypeID,
	}
	story, err := apiClient.ChangeWorkitemType(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return printSuccessResponse(story.ID, "", flagWorkspaceID)
}

// runStoryByView 调用 GetStoriesByViewConfID 对应接口查询视图需求列表
func runStoryByView(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryExtraViewConfID != "", "--view-conf-id is required",
		"tapd story by-view --view-conf-id <id>")
	req := &model.GetStoriesByViewConfIDRequest{
		WorkspaceID:  flagWorkspaceID,
		ViewConfID:   flagStoryExtraViewConfID,
		CurrentUser:  flagCurrentUser,
		Limit:        flagLimit,
		Page:         flagPage,
		Fields:       flagFields,
		CustomFields: parseCustomFields(flagCustomField),
	}
	stories, err := listWithFilters[model.Story](cmdContext(cmd), apiClient,
		"/stories/get_stories_by_view_conf_id", req.ToParams(), flagFilter, "Story")
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, stories, !flagPretty)
}

// runStorySecretInfo 调用 GetSecretInfo 获取需求保密信息
func runStorySecretInfo(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "", "--story-id is required", "tapd story secret-info --story-id <id>")
	req := &model.GetSecretInfoRequest{WorkspaceID: flagWorkspaceID, StoryID: flagStoryID}
	info, err := apiClient.GetSecretInfo(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, info, !flagPretty)
}

// runStorySecrets 调用 GetSecretStories 获取保密需求 ID 列表，并透传 --filter 额外参数
func runStorySecrets(cmd *cobra.Command, args []string) error {
	req := &model.GetSecretStoriesRequest{
		WorkspaceID: flagWorkspaceID,
		Limit:       flagLimit,
		Page:        flagPage,
		Order:       flagOrder,
	}
	data, err := doGetAny(cmdContext(cmd), apiClient, "/secret_stories", req.ToParams(), flagFilter)
	if err != nil {
		storyExtraAPIError(err)
	}
	result := &model.SecretStoriesList{}
	if err := json.Unmarshal(data, result); err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, result, !flagPretty)
}

// runStorySecretsCount 调用 CountSecretStories 对应计数接口查询保密需求数量
func runStorySecretsCount(cmd *cobra.Command, args []string) error {
	req := &model.CountSecretStoriesRequest{WorkspaceID: flagWorkspaceID}
	count, err := countWithFilters(context.Background(), apiClient, "/secret_stories/count", req.ToParams(), flagFilter)
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}

// runStorySecretsBatchUpdate 调用 BatchUpdateSecretInfo 批量修改需求保密信息
func runStorySecretsBatchUpdate(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryExtraStoryIDList != "" && flagStoryExtraSecretScope != "",
		"--story-id-list and --secret-scope are required",
		"tapd story secrets-batch-update --story-id-list <ids> --secret-scope <scope>")
	req := &model.BatchUpdateSecretInfoRequest{
		WorkspaceID:          flagWorkspaceID,
		StoryIDList:          flagStoryExtraStoryIDList,
		SecretScope:          flagStoryExtraSecretScope,
		AllowList:            flagStoryExtraAllowList,
		AddParticipantFields: flagStoryExtraAddParticipant,
		OperationType:        flagStoryExtraOperationType,
		CurrentUser:          requireCurrentUser("tapd story secrets-batch-update --story-id-list <ids> --secret-scope <scope>"),
	}
	result, err := apiClient.BatchUpdateSecretInfo(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, result, !flagPretty)
}

// runStoryQueryTokenByFilter 调用 StoryFilterToQueryToken 将过滤条件转换成 QueryToken
func runStoryQueryTokenByFilter(cmd *cobra.Command, args []string) error {
	req := &model.FilterToQueryTokenRequest{
		WorkspaceID: flagWorkspaceID,
		Filters:     parseFilters(flagFilter),
		BlockType:   flagStoryExtraBlockType,
		ShowFields:  flagStoryExtraShowFields,
	}
	result, err := apiClient.StoryFilterToQueryToken(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, result, !flagPretty)
}

// runStoryQueryTokenByIDs 调用 StoryIDsToQueryToken 将需求 ID 列表转换成 QueryToken
func runStoryQueryTokenByIDs(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryExtraIDs != "", "--ids is required", "tapd story query-token-by-ids --ids <ids>")
	req := &model.IDsToQueryTokenRequest{WorkspaceID: flagWorkspaceID, IDs: flagStoryExtraIDs}
	result, err := apiClient.StoryIDsToQueryToken(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, result, !flagPretty)
}

// runStoryStepsReset 调用 ResetWorkitemSteps 重置并行工作流流程
func runStoryStepsReset(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "" && flagStoryExtraResetType != "" && flagStoryExtraResetDst != "",
		"--story-id, --reset-type and --reset-dst are required",
		"tapd story steps-reset --story-id <id> --reset-type <type> --reset-dst <value>")
	req := &model.ResetWorkitemStepsRequest{
		WorkspaceID: flagWorkspaceID,
		StoryID:     flagStoryID,
		ResetType:   flagStoryExtraResetType,
		ResetDst:    flagStoryExtraResetDst,
	}
	story, err := apiClient.ResetWorkitemSteps(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return printSuccessResponse(story.ID, "", flagWorkspaceID)
}

// runStoryStepStatusUpdate 调用 UpdateStoryStepStatus 完成并行工作流节点
func runStoryStepStatusUpdate(cmd *cobra.Command, args []string) error {
	storyExtraRequire(flagStoryID != "" && flagStoryExtraStep != "",
		"--story-id and --step are required", "tapd story step-status-update --story-id <id> --step <step>")
	req := &model.UpdateStoryStepStatusRequest{
		WorkspaceID: flagWorkspaceID,
		StoryID:     flagStoryID,
		Step:        flagStoryExtraStep,
	}
	story, err := apiClient.UpdateStoryStepStatus(context.Background(), req)
	if err != nil {
		storyExtraAPIError(err)
	}
	return printSuccessResponse(story.ID, "", flagWorkspaceID)
}

// runStoryCountByCategories 调用 CountStoriesByCategories 获取指定分类下需求数量，并透传 --filter
func runStoryCountByCategories(cmd *cobra.Command, args []string) error {
	req := &model.CountStoriesByCategoriesRequest{
		WorkspaceID: flagWorkspaceID,
		CategoryID:  flagStoryExtraCategoryID,
	}
	count, err := countWithFilters(cmdContext(cmd), apiClient, "/stories/count_by_categories", req.ToParams(), flagFilter)
	if err != nil {
		storyExtraAPIError(err)
	}
	return output.PrintJSON(os.Stdout, map[string]int{"count": count}, !flagPretty)
}
