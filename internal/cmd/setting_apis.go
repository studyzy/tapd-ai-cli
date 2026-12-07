// Package cmd 中的 setting_apis.go 实现字段配置、工作日历、工作区扩展、用户度量、迭代模板与缺陷工作流等扩展命令
package cmd

import (
	"context"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/studyzy/tapd-ai-cli/internal/output"
	"github.com/studyzy/tapd-sdk-go/model"
)

var (
	// 字段配置及扩展命令的专属标志
	flagSettingEntryType         string
	flagSettingFieldType         string
	flagSettingMemo              string
	flagSettingOption            string
	flagSettingID                string
	flagSettingOptions           string
	flagSettingField             string
	flagSettingValue             string
	flagSettingAllOptions        string
	flagSettingSrcWorkspaceID    string
	flagSettingSrcWorkitemTypeID string
	flagSettingTargetWorkspaceID string
	flagSettingCompanyID         string
	flagSettingCategory          string
	flagSettingWithExtends       string
	flagSettingUser              string
	flagSettingNick              string
	flagSettingUserID            string
	flagSettingCanEdit           string
	flagSettingCreator           string
	flagSettingTemplateID        string
	flagSettingIterationID       string
	flagSettingCardID            string
	flagSettingContent           string
	flagSettingPlanAppID         string
	flagSettingWorkitemTypeID    string
	flagSettingViewConfID        string
	flagSettingSystem            string
	flagSettingSystemName        string
	flagSettingGroupKey          string
	flagSettingStepName          string
	flagSettingBlockType         string
	flagSettingShowFields        string
	flagSettingIDs               string
	flagSettingUsePriorityLabel  string
	flagSettingModifier          string
	flagSettingModified          string
	flagSettingCreated           string
	flagSettingPlanIDField       string
	flagSettingEntityType        string
	flagSettingEntityID          string
	flagSettingWorkflowType      string
	flagSettingWorkflowID        string
	flagSettingLimitText         string
	flagSettingPageText          string

	// 工作日历命令的专属标志
	flagCalendarType     string
	flagCalendarYear     string
	flagCalendarWeekdays []string
	flagCalendarHolidays []string
	flagCalendarWorkdays []string
)

// settingFailAPI 统一输出 API 错误并退出
func settingFailAPI(err error) error {
	apiError(err)
	return nil
}

// settingRequire 校验必需标志，pairs 按（标志名、值）成对传入
func settingRequire(usage string, pairs ...string) error {
	var missing []string
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] == "" {
			missing = append(missing, pairs[i])
		}
	}
	if len(missing) == 0 {
		return nil
	}
	msg := strings.Join(missing, ", ")
	if len(missing) > 1 {
		msg += " are required"
	} else {
		msg += " is required"
	}
	output.PrintError(os.Stderr, "missing_parameter", msg, "Usage: "+usage)
	os.Exit(output.ExitParamError)
	return nil
}

// settingJSON 输出 SDK 返回值，错误时统一处理
func settingJSON[T any](data T, err error) error {
	if err != nil {
		return settingFailAPI(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

// settingDone 处理只返回 error 的变更方法并输出成功响应
func settingDone(err error) error {
	if err != nil {
		return settingFailAPI(err)
	}
	return output.PrintJSON(os.Stdout, &model.SuccessResponse{Success: true}, !flagPretty)
}

// settingList 走 --filter 合并参数的列表接口
func settingList[T any](ctx context.Context, endpoint string, params map[string]string, key string) error {
	data, err := listWithFilters[T](ctx, apiClient, endpoint, params, flagFilter, key)
	if err != nil {
		return settingFailAPI(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

// settingCount 走 --filter 合并参数的计数接口
func settingCount(ctx context.Context, endpoint string, params map[string]string) error {
	count, err := countWithFilters(ctx, apiClient, endpoint, params, flagFilter)
	if err != nil {
		return settingFailAPI(err)
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}

// settingWorkspaceReq 构造仅含项目 ID 的请求
func settingWorkspaceReq() *model.WorkspaceIDRequest {
	return &model.WorkspaceIDRequest{WorkspaceID: flagWorkspaceID}
}

// settingOptionsReq 构造更新下拉候选值的请求
func settingOptionsReq() *model.UpdateSelectFieldOptionsRequest {
	return &model.UpdateSelectFieldOptionsRequest{WorkspaceID: flagWorkspaceID, ID: flagSettingID, Options: flagSettingOptions}
}

// settingRunUpdateOptions 校验通用候选值参数后执行变更
func settingRunUpdateOptions(usage string, fn func() error) error {
	if err := settingRequire(usage, "--id", flagSettingID, "--options", flagSettingOptions); err != nil {
		return err
	}
	return settingDone(fn())
}

// settingRun 校验必需标志后执行命令函数，pairs 按（标志名、值）成对传入
func settingRun(usage string, fn func() error, pairs ...string) error {
	if err := settingRequire(usage, pairs...); err != nil {
		return err
	}
	return fn()
}

// settingWorkflowReq 构造工作流请求，绑定全部可选参数
func settingWorkflowReq() *model.WorkflowRequest {
	return &model.WorkflowRequest{
		WorkspaceID: flagWorkspaceID, System: flagSettingSystem, WorkitemTypeID: flagSettingWorkitemTypeID,
		ID: flagSettingID, Name: flagName, Description: flagDescription, SystemName: flagSettingSystemName,
		Creator: flagSettingCreator, Created: flagSettingCreated, Limit: flagSettingLimitText,
		Page: flagSettingPageText, Type: flagSettingWorkflowType, GroupKey: flagSettingGroupKey, Fields: flagFields,
	}
}

var fieldSettingCmd = &cobra.Command{Use: "field-setting", Short: "字段配置管理"}                                                                        // fieldSettingCmd 是 field-setting 父命令
var fsAddCmd = &cobra.Command{Use: "add", Short: "创建自定义字段", RunE: runFsAdd}                                                                        // fsAddCmd 创建自定义字段
var fsUpdateBugOptionsCmd = &cobra.Command{Use: "update-bug-options", Short: "更新缺陷下拉字段候选值", RunE: runFsUpdateBugOptions}                           // fsUpdateBugOptionsCmd 更新缺陷下拉自定义字段候选值
var fsUpdateStoryOptionsCmd = &cobra.Command{Use: "update-story-options", Short: "更新需求下拉字段候选值", RunE: runFsUpdateStoryOptions}                     // fsUpdateStoryOptionsCmd 更新需求下拉自定义字段候选值
var fsUpdateCascadeOptionsCmd = &cobra.Command{Use: "update-cascade-options", Short: "更新级联字段候选值", RunE: runFsUpdateCascadeOptions}                 // fsUpdateCascadeOptionsCmd 更新级联自定义字段候选值
var fsUpdateOptionsCmd = &cobra.Command{Use: "update-options", Short: "更新下拉字段候选值（统一接口）", RunE: runFsUpdateOptions}                                 // fsUpdateOptionsCmd 更新下拉字段候选值（统一接口）
var fsUpdateBugSystemOptionsCmd = &cobra.Command{Use: "update-bug-system-options", Short: "更新缺陷系统下拉字段选项", RunE: runFsUpdateBugSystemOptions}       // fsUpdateBugSystemOptionsCmd 更新缺陷系统下拉字段选项
var fsCopyWorkitemTypeCmd = &cobra.Command{Use: "copy-workitem-type", Short: "复制需求类别配置", RunE: runFsCopyWorkitemType}                              // fsCopyWorkitemTypeCmd 复制需求类别配置
var fsCopyBugCmd = &cobra.Command{Use: "copy-bug", Short: "复制缺陷配置", RunE: runFsCopyBug}                                                            // fsCopyBugCmd 复制缺陷配置
var fsBugFieldsLabelCmd = &cobra.Command{Use: "bug-fields-label", Short: "获取缺陷字段中英文名", RunE: runFsBugFieldsLabel}                                  // fsBugFieldsLabelCmd 获取缺陷字段中英文名
var fsBugFieldsInfoCmd = &cobra.Command{Use: "bug-fields-info", Short: "获取缺陷字段及候选值", RunE: runFsBugFieldsInfo}                                     // fsBugFieldsInfoCmd 获取缺陷字段及候选值
var fsTaskFieldsInfoCmd = &cobra.Command{Use: "task-fields-info", Short: "获取任务字段及候选值", RunE: runFsTaskFieldsInfo}                                  // fsTaskFieldsInfoCmd 获取任务字段及候选值
var fsTCaseFieldsInfoCmd = &cobra.Command{Use: "tcase-fields-info", Short: "获取测试用例字段及候选值", RunE: runFsTCaseFieldsInfo}                             // fsTCaseFieldsInfoCmd 获取测试用例字段及候选值
var fsTestPlanFieldsInfoCmd = &cobra.Command{Use: "test-plan-fields-info", Short: "获取测试计划字段及候选值", RunE: runFsTestPlanFieldsInfo}                   // fsTestPlanFieldsInfoCmd 获取测试计划字段及候选值
var fsBugCustomFieldsCmd = &cobra.Command{Use: "bug-custom-fields", Short: "获取缺陷自定义字段配置", RunE: runFsBugCustomFields}                              // fsBugCustomFieldsCmd 获取缺陷自定义字段配置
var fsWorkspaceCustomFieldsCmd = &cobra.Command{Use: "workspace-custom-fields", Short: "获取项目自定义字段配置", RunE: runFsWorkspaceCustomFields}            // fsWorkspaceCustomFieldsCmd 获取项目自定义字段配置
var calendarCmd = &cobra.Command{Use: "calendar", Short: "工作日历管理"}                                                                                 // calendarCmd 是 calendar 父命令
var calEnableCmd = &cobra.Command{Use: "enable", Short: "设置启用工作日历", RunE: runCalEnable}                                                            // calEnableCmd 设置启用工作日历
var calGetCmd = &cobra.Command{Use: "get", Short: "获取自定义工作日历详情", RunE: runCalGet}                                                                  // calGetCmd 获取自定义工作日历详情
var calSetCmd = &cobra.Command{Use: "set", Short: "设置自定义工作日历", RunE: runCalSet}                                                                    // calSetCmd 设置自定义工作日历
var calSettingsCmd = &cobra.Command{Use: "settings", Short: "获取工作日历设置列表", RunE: runCalSettings}                                                    // calSettingsCmd 获取工作日历设置列表
var saWsCreateMiniProjectCmd = &cobra.Command{Use: "create-mini-project", Short: "新建空间", RunE: runSaWsCreateMiniProject}                           // saWsCreateMiniProjectCmd 新建空间
var saWsMiniProjectsCmd = &cobra.Command{Use: "mini-projects", Short: "获取用户参与的所有空间", RunE: runSaWsMiniProjects}                                    // saWsMiniProjectsCmd 获取用户参与的空间
var saWsCompanyProjectsCmd = &cobra.Command{Use: "company-projects", Short: "获取公司项目列表", RunE: runSaWsCompanyProjects}                              // saWsCompanyProjectsCmd 获取公司项目列表
var saWsUpdateInfoCmd = &cobra.Command{Use: "update-info", Short: "更新项目信息", RunE: runSaWsUpdateInfo}                                               // saWsUpdateInfoCmd 更新项目信息
var saUserPersonalSettingCmd = &cobra.Command{Use: "personal-setting", Short: "获取用户个人配置", RunE: runSaUserPersonalSetting}                          // saUserPersonalSettingCmd 获取用户个人配置
var saUserThirdMappingCmd = &cobra.Command{Use: "third-mapping", Short: "获取用户关联的第三方系统信息", RunE: runSaUserThirdMapping}                             // saUserThirdMappingCmd 获取用户第三方系统映射
var saUserLifeTimesCmd = &cobra.Command{Use: "life-times", Short: "获取状态流转时间", RunE: runSaUserLifeTimes}                                            // saUserLifeTimesCmd 获取状态流转时间
var saIterDashboardCmd = &cobra.Command{Use: "dashboard", Short: "获取迭代仪表盘自定义卡片内容", RunE: runSaIterDashboard}                                       // saIterDashboardCmd 获取迭代仪表盘自定义卡片内容
var saIterDashboardUpdateCmd = &cobra.Command{Use: "dashboard-update", Short: "修改迭代仪表盘自定义卡片内容", RunE: runSaIterDashboardUpdate}                    // saIterDashboardUpdateCmd 修改迭代仪表盘自定义卡片内容
var saIterTemplateListCmd = &cobra.Command{Use: "template-list", Short: "获取迭代模板列表", RunE: runSaIterTemplateList}                                   // saIterTemplateListCmd 获取迭代模板列表
var saIterTemplateFieldsCmd = &cobra.Command{Use: "template-fields", Short: "获取迭代模板字段配置", RunE: runSaIterTemplateFields}                           // saIterTemplateFieldsCmd 获取迭代模板字段配置
var saIterWorkitemTypesCmd = &cobra.Command{Use: "workitem-types", Short: "获取迭代类别列表", RunE: runSaIterWorkitemTypes}                                // saIterWorkitemTypesCmd 获取迭代类别列表
var saIterDefaultTemplateFieldsCmd = &cobra.Command{Use: "default-template-fields", Short: "获取迭代类别默认模板字段配置", RunE: runSaIterDefaultTemplateFields} // saIterDefaultTemplateFieldsCmd 获取迭代类别默认模板字段配置
var saIterPlanAppsCmd = &cobra.Command{Use: "plan-apps", Short: "获取计划应用列表", RunE: runSaIterPlanApps}                                               // saIterPlanAppsCmd 获取计划应用列表
var saIterPlanAppsCountCmd = &cobra.Command{Use: "plan-apps-count", Short: "获取计划应用数量", RunE: runSaIterPlanAppsCount}                               // saIterPlanAppsCountCmd 获取计划应用数量
var saTaskViewTasksCmd = &cobra.Command{Use: "view-tasks", Short: "获取视图对应的任务列表", RunE: runSaTaskViewTasks}                                         // saTaskViewTasksCmd 获取视图对应的任务列表
var saBugTemplateFieldsCmd = &cobra.Command{Use: "fields", Short: "获取缺陷模板字段", RunE: runSaBugTemplateFields}                                        // saBugTemplateFieldsCmd 获取缺陷模板字段
var saBugViewBugsCmd = &cobra.Command{Use: "view-bugs", Short: "获取视图对应的缺陷列表", RunE: runSaBugViewBugs}                                              // saBugViewBugsCmd 获取视图对应的缺陷列表
var saBugFilterToTokenCmd = &cobra.Command{Use: "filter-to-token", Short: "将缺陷过滤条件转换成 QueryToken", RunE: runSaBugFilterToToken}                    // saBugFilterToTokenCmd 将缺陷过滤条件转换成 QueryToken
var saBugIDsToTokenCmd = &cobra.Command{Use: "ids-to-token", Short: "将缺陷 ID 列表转换成 QueryToken", RunE: runSaBugIDsToToken}                           // saBugIDsToTokenCmd 将缺陷 ID 列表转换成 QueryToken
var saWfAllLastStepsCmd = &cobra.Command{Use: "all-last-steps", Short: "获取所有工作流的结束状态", RunE: runSaWfAllLastSteps}                                  // saWfAllLastStepsCmd 获取所有工作流的结束状态
var saWfStepMapCmd = &cobra.Command{Use: "step-map", Short: "获取工作流步骤映射", RunE: runSaWfStepMap}                                                     // saWfStepMapCmd 获取工作流步骤映射
var saWfAddBugStepCmd = &cobra.Command{Use: "add-bug-step", Short: "新增缺陷工作流步骤", RunE: runSaWfAddBugStep}                                           // saWfAddBugStepCmd 新增缺陷工作流步骤
// init 注册所有扩展命令组与子命令
func init() {
	initFsCommands()
	initCalCommands()
	initSaWorkspaceCommands()
	initSaUserCommands()
	initSaIterationCommands()
	initSaTaskCommands()
	initSaBugCommands()
	initSaWorkflowCommands()
	rootCmd.AddCommand(fieldSettingCmd, calendarCmd)
}

// initFsCommands 注册字段配置命令与标志
func initFsCommands() {
	fsAddCmd.Flags().StringVar(&flagSettingEntryType, "entry-type", "", "字段分类（story|bug|task|tcase，必需）")
	fsAddCmd.Flags().StringVar(&flagName, "name", "", "字段名称（必需）")
	fsAddCmd.Flags().StringVar(&flagSettingFieldType, "type", "", "字段类型（select|text|checkbox|radio|textarea|user_chooser|dateinput|datetime|float|integer|cascade_checkbox|cascade_radio|multi_select，必需）")
	fsAddCmd.Flags().StringVar(&flagSettingMemo, "memo", "", "字段备注")
	fsAddCmd.Flags().StringVar(&flagSettingOption, "option", "", "字段值选项（竖线分隔或 JSON 字符串）")
	for _, c := range []*cobra.Command{fsUpdateBugOptionsCmd, fsUpdateStoryOptionsCmd, fsUpdateCascadeOptionsCmd, fsUpdateOptionsCmd, fsUpdateBugSystemOptionsCmd} {
		c.Flags().StringVar(&flagSettingID, "id", "", "自定义字段配置 ID（必需）")
		c.Flags().StringVar(&flagSettingOptions, "options", "", "候选值（竖线分隔、JSON 或逗号分隔，必需）")
	}
	fsUpdateBugSystemOptionsCmd.Flags().StringVar(&flagSettingField, "field", "", "系统字段名（目前支持 bugtype，必需）")
	fsCopyWorkitemTypeCmd.Flags().StringVar(&flagSettingSrcWorkspaceID, "src-workspace-id", "", "源项目 ID（必需）")
	fsCopyWorkitemTypeCmd.Flags().StringVar(&flagSettingSrcWorkitemTypeID, "src-workitem-type-id", "", "源需求类型 ID（必需）")
	fsCopyWorkitemTypeCmd.Flags().StringVar(&flagSettingTargetWorkspaceID, "target-workspace-id", "", "目标项目 ID（默认取 --workspace-id）")
	fsCopyBugCmd.Flags().StringVar(&flagSettingSrcWorkspaceID, "src-workspace-id", "", "源项目 ID（必需）")
	fsCopyBugCmd.Flags().StringVar(&flagSettingTargetWorkspaceID, "target-workspace-id", "", "目标项目 ID（默认取 --workspace-id）")
	fsBugFieldsInfoCmd.Flags().StringVar(&flagSettingAllOptions, "all-options", "", "是否返回所有候选值")
	fsBugCustomFieldsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	fsWorkspaceCustomFieldsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	fieldSettingCmd.AddCommand(fsAddCmd, fsUpdateBugOptionsCmd, fsUpdateStoryOptionsCmd, fsUpdateCascadeOptionsCmd,
		fsUpdateOptionsCmd, fsUpdateBugSystemOptionsCmd, fsCopyWorkitemTypeCmd, fsCopyBugCmd,
		fsBugFieldsLabelCmd, fsBugFieldsInfoCmd, fsTaskFieldsInfoCmd, fsTCaseFieldsInfoCmd,
		fsTestPlanFieldsInfoCmd, fsBugCustomFieldsCmd, fsWorkspaceCustomFieldsCmd)
}

// initCalCommands 注册工作日历命令与标志
func initCalCommands() {
	calEnableCmd.Flags().StringVar(&flagCalendarType, "type", "", "启用类型（system|custom，必需）")
	calGetCmd.Flags().StringVar(&flagCalendarYear, "year", "", "年份（必需）")
	calSetCmd.Flags().StringVar(&flagCalendarYear, "year", "", "年份（必需）")
	calSetCmd.Flags().StringArrayVar(&flagCalendarWeekdays, "weekdays", nil, "一周内的工作日（1-7，可重复）")
	calSetCmd.Flags().StringArrayVar(&flagCalendarHolidays, "holidays", nil, "额外节假日 YYYY-MM-DD（可重复）")
	calSetCmd.Flags().StringArrayVar(&flagCalendarWorkdays, "workdays", nil, "额外工作日 YYYY-MM-DD（可重复）")
	calendarCmd.AddCommand(calEnableCmd, calGetCmd, calSetCmd, calSettingsCmd)
}

// initSaWorkspaceCommands 注册工作区扩展命令与标志
func initSaWorkspaceCommands() {
	saWsCreateMiniProjectCmd.Flags().StringVar(&flagSettingCompanyID, "company-id", "", "公司 ID（必需）")
	saWsCreateMiniProjectCmd.Flags().StringVar(&flagName, "name", "", "空间名称（必需）")
	saWsCreateMiniProjectCmd.Flags().StringVar(&flagSettingCreator, "creator", "", "创建人（必需）")
	saWsCreateMiniProjectCmd.Flags().StringVar(&flagDescription, "description", "", "空间描述")
	saWsCreateMiniProjectCmd.Flags().StringVar(&flagSettingTemplateID, "template-id", "", "模板 ID")
	saWsMiniProjectsCmd.Flags().StringVar(&flagSettingUser, "user", "", "用户名（必需）")
	saWsMiniProjectsCmd.Flags().StringVar(&flagSettingCompanyID, "company-id", "", "公司 ID（必需）")
	saWsMiniProjectsCmd.Flags().StringVar(&flagSettingCanEdit, "can-edit", "", "是否过滤有编辑权限的空间")
	saWsCompanyProjectsCmd.Flags().StringVar(&flagSettingCompanyID, "company-id", "", "公司 ID（必需）")
	saWsCompanyProjectsCmd.Flags().StringVar(&flagSettingCategory, "category", "", "项目类别")
	saWsCompanyProjectsCmd.Flags().StringVar(&flagSettingWithExtends, "with-extends", "", "是否返回扩展信息")
	saWsCompanyProjectsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	saWsUpdateInfoCmd.Flags().StringVar(&flagSettingField, "field", "", "字段名（description|begin_date|end_date|begin_end，必需）")
	saWsUpdateInfoCmd.Flags().StringVar(&flagSettingValue, "value", "", "字段值（必需）")
	workspaceCmd.AddCommand(saWsCreateMiniProjectCmd, saWsMiniProjectsCmd, saWsCompanyProjectsCmd, saWsUpdateInfoCmd)
}

// initSaUserCommands 注册用户与度量命令与标志
func initSaUserCommands() {
	saUserPersonalSettingCmd.Flags().StringVar(&flagSettingNick, "nick", "", "用户唯一标识（必需）")
	saUserPersonalSettingCmd.Flags().StringVar(&flagSettingCompanyID, "company-id", "", "公司 ID（默认取 --workspace-id）")
	saUserThirdMappingCmd.Flags().StringVar(&flagSettingUserID, "user-id", "", "用户 ID（必需）")
	saUserThirdMappingCmd.Flags().StringVar(&flagSettingCompanyID, "company-id", "", "公司 ID（默认取 --workspace-id）")
	saUserLifeTimesCmd.Flags().StringVar(&flagSettingEntityType, "entity-type", "", "对象类型（story|bug|task，必需）")
	saUserLifeTimesCmd.Flags().StringVar(&flagSettingEntityID, "entity-id", "", "实体 ID（必需）")
	saUserLifeTimesCmd.Flags().StringVar(&flagSettingCreated, "created", "", "创建时间")
	saUserLifeTimesCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
	saUserLifeTimesCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	saUserLifeTimesCmd.Flags().StringVar(&flagOrder, "order", "", "排序")
	saUserLifeTimesCmd.Flags().StringVar(&flagFields, "fields", "", "返回字段")
	saUserLifeTimesCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	userCmd.AddCommand(saUserPersonalSettingCmd, saUserThirdMappingCmd, saUserLifeTimesCmd)
}

// initSaIterationCommands 注册迭代模板与仪表盘命令与标志
func initSaIterationCommands() {
	for _, c := range []*cobra.Command{saIterDashboardCmd, saIterDashboardUpdateCmd} {
		c.Flags().StringVar(&flagSettingIterationID, "iteration-id", "", "迭代 ID（必需）")
	}
	saIterDashboardUpdateCmd.Flags().StringVar(&flagSettingCardID, "card-id", "", "卡片 ID（必需）")
	saIterDashboardUpdateCmd.Flags().StringVar(&flagSettingContent, "content", "", "卡片内容（必需）")
	saIterDashboardUpdateCmd.Flags().StringVar(&flagSettingPlanAppID, "plan-app-id", "", "计划应用 ID")
	saIterTemplateListCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	saIterTemplateFieldsCmd.Flags().StringVar(&flagSettingTemplateID, "template-id", "", "迭代模板 ID（必需）")
	saIterTemplateFieldsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	saIterWorkitemTypesCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	saIterDefaultTemplateFieldsCmd.Flags().StringVar(&flagSettingWorkitemTypeID, "workitem-type-id", "", "迭代类别 ID（必需）")
	saIterDefaultTemplateFieldsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	for _, c := range []*cobra.Command{saIterPlanAppsCmd, saIterPlanAppsCountCmd} {
		c.Flags().StringVar(&flagSettingID, "id", "", "计划应用 ID")
		c.Flags().StringVar(&flagName, "name", "", "标题")
		c.Flags().StringVar(&flagSettingPlanIDField, "plan-id-field", "", "业务对象关联字段")
		c.Flags().StringVar(&flagSettingCreator, "creator", "", "创建人")
		c.Flags().StringVar(&flagSettingCreated, "created", "", "创建时间")
		c.Flags().StringVar(&flagSettingModifier, "modifier", "", "最后修改人")
		c.Flags().StringVar(&flagSettingModified, "modified", "", "最后修改时间")
		c.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
		c.Flags().IntVar(&flagPage, "page", 1, "页码")
		c.Flags().StringVar(&flagOrder, "order", "", "排序规则")
		c.Flags().StringVar(&flagFields, "fields", "", "返回字段")
		c.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	}
	iterationCmd.AddCommand(saIterDashboardCmd, saIterDashboardUpdateCmd, saIterTemplateListCmd,
		saIterTemplateFieldsCmd, saIterWorkitemTypesCmd, saIterDefaultTemplateFieldsCmd,
		saIterPlanAppsCmd, saIterPlanAppsCountCmd)
}

// initSaTaskCommands 注册任务视图命令与标志
func initSaTaskCommands() {
	initViewFlags(saTaskViewTasksCmd)
	taskCmd.AddCommand(saTaskViewTasksCmd)
}

// initSaBugCommands 注册缺陷扩展命令与标志
func initSaBugCommands() {
	saBugTemplateFieldsCmd.Flags().StringVar(&flagSettingTemplateID, "template-id", "", "模板 ID（必需）")
	saBugTemplateFieldsCmd.Flags().StringVar(&flagSettingUsePriorityLabel, "use-priority-label", "", "是否替换为 priority_label（0|1）")
	saBugTemplateFieldsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	initViewFlags(saBugViewBugsCmd)
	saBugFilterToTokenCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	saBugFilterToTokenCmd.Flags().StringVar(&flagSettingBlockType, "block-type", "", "分组字段")
	saBugFilterToTokenCmd.Flags().StringVar(&flagSettingShowFields, "show-fields", "", "显示字段（逗号分隔）")
	saBugIDsToTokenCmd.Flags().StringVar(&flagSettingIDs, "ids", "", "缺陷 ID 列表（逗号分隔，必需）")
	bugTemplateCmd.AddCommand(saBugTemplateFieldsCmd)
	bugCmd.AddCommand(saBugViewBugsCmd, saBugFilterToTokenCmd, saBugIDsToTokenCmd)
}

// initSaWorkflowCommands 注册工作流扩展命令与标志
func initSaWorkflowCommands() {
	for _, c := range []*cobra.Command{saWfAllLastStepsCmd, saWfStepMapCmd} {
		c.Flags().StringVar(&flagSettingSystem, "system", "", "系统名（story|bug，必需）")
		c.Flags().StringVar(&flagSettingWorkitemTypeID, "workitem-type-id", "", "需求类别 ID")
		c.Flags().StringVar(&flagSettingID, "id", "", "工作流 ID")
		c.Flags().StringVar(&flagName, "name", "", "工作流名称")
		c.Flags().StringVar(&flagDescription, "description", "", "工作流描述")
		c.Flags().StringVar(&flagSettingSystemName, "system-name", "", "系统名称")
		c.Flags().StringVar(&flagSettingCreator, "creator", "", "创建人")
		c.Flags().StringVar(&flagSettingCreated, "created", "", "创建时间")
		c.Flags().StringVar(&flagSettingLimitText, "limit", "", "返回数量限制")
		c.Flags().StringVar(&flagSettingPageText, "page", "", "页码")
		c.Flags().StringVar(&flagSettingWorkflowType, "type", "", "工作流类型")
		c.Flags().StringVar(&flagSettingGroupKey, "group-key", "", "分组键（workitem_type_id|workflow_id）")
		c.Flags().StringVar(&flagFields, "fields", "", "返回字段")
	}
	saWfAddBugStepCmd.Flags().StringVar(&flagSettingWorkflowID, "workflow-id", "", "工作流 ID（必需）")
	saWfAddBugStepCmd.Flags().StringVar(&flagSettingStepName, "step-name", "", "步骤名称（必需）")
	workflowCmd.AddCommand(saWfAllLastStepsCmd, saWfStepMapCmd, saWfAddBugStepCmd)
}

// initViewFlags 注册视图类列表命令的共有标志
func initViewFlags(c *cobra.Command) {
	c.Flags().StringVar(&flagSettingViewConfID, "view-conf-id", "", "视图 ID（必需）")
	c.Flags().StringVar(&flagCurrentUser, "current-user", "", "当前登录用户")
	c.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
	c.Flags().IntVar(&flagPage, "page", 1, "页码")
	c.Flags().StringVar(&flagFields, "fields", "", "返回字段")
	c.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
}

// runFsAdd 创建自定义字段
func runFsAdd(cmd *cobra.Command, args []string) error {
	return settingRun("tapd field-setting add --entry-type <type> --name <name> --type <type>", func() error {
		result, err := apiClient.AddCustomFieldConfig(context.Background(), &model.AddCustomFieldConfigRequest{
			WorkspaceID: flagWorkspaceID, EntryType: flagSettingEntryType, Name: flagName,
			Type: flagSettingFieldType, Memo: flagSettingMemo, Option: flagSettingOption,
		})
		if err != nil {
			return settingFailAPI(err)
		}
		return printSuccessResponse(result.ID, "", flagWorkspaceID)
	}, "--entry-type", flagSettingEntryType, "--name", flagName, "--type", flagSettingFieldType)
}

// runFsUpdateBugOptions 更新缺陷下拉字段候选值
func runFsUpdateBugOptions(cmd *cobra.Command, args []string) error {
	return settingRunUpdateOptions("tapd field-setting update-bug-options --id <id> --options <options>", func() error {
		return apiClient.UpdateBugSelectFieldOptions(context.Background(), settingOptionsReq())
	})
}

// runFsUpdateStoryOptions 更新需求下拉字段候选值
func runFsUpdateStoryOptions(cmd *cobra.Command, args []string) error {
	return settingRunUpdateOptions("tapd field-setting update-story-options --id <id> --options <options>", func() error {
		return apiClient.UpdateStorySelectFieldOptions(context.Background(), settingOptionsReq())
	})
}

// runFsUpdateCascadeOptions 更新级联字段候选值
func runFsUpdateCascadeOptions(cmd *cobra.Command, args []string) error {
	return settingRunUpdateOptions("tapd field-setting update-cascade-options --id <id> --options <json>", func() error {
		return apiClient.UpdateCascadeFieldOptions(context.Background(), &model.UpdateCascadeFieldOptionsRequest{
			WorkspaceID: flagWorkspaceID, ID: flagSettingID, Options: flagSettingOptions,
		})
	})
}

// runFsUpdateOptions 更新下拉字段候选值（统一接口）
func runFsUpdateOptions(cmd *cobra.Command, args []string) error {
	return settingRunUpdateOptions("tapd field-setting update-options --id <id> --options <options>", func() error {
		return apiClient.UpdateSelectFieldOptions(context.Background(), &model.UpdateSelectFieldOptionsUnifiedRequest{
			WorkspaceID: flagWorkspaceID, ID: flagSettingID, Options: flagSettingOptions,
		})
	})
}

// runFsUpdateBugSystemOptions 更新缺陷系统下拉字段选项
func runFsUpdateBugSystemOptions(cmd *cobra.Command, args []string) error {
	return settingRun("tapd field-setting update-bug-system-options --field <field> --options <values>", func() error {
		options := make([]model.BugFieldOption, 0)
		for _, v := range strings.Split(flagSettingOptions, ",") {
			options = append(options, model.BugFieldOption{Value: strings.TrimSpace(v)})
		}
		return settingDone(apiClient.UpdateBugSystemSelectFieldOptions(context.Background(), &model.UpdateBugSystemSelectFieldOptionsRequest{
			WorkspaceID: flagWorkspaceID, Field: flagSettingField, Options: options,
		}))
	}, "--field", flagSettingField, "--options", flagSettingOptions)
}

// settingTargetWorkspaceID 获取目标项目 ID，未指定时回退到全局 --workspace-id
func settingTargetWorkspaceID() string {
	if flagSettingTargetWorkspaceID != "" {
		return flagSettingTargetWorkspaceID
	}
	return flagWorkspaceID
}

// runFsCopyWorkitemType 复制需求类别配置
func runFsCopyWorkitemType(cmd *cobra.Command, args []string) error {
	return settingRun("tapd field-setting copy-workitem-type --src-workspace-id <id> --src-workitem-type-id <id>", func() error {
		result, err := apiClient.CopyWorkitemTypeSetting(context.Background(), &model.CopyWorkitemTypeSettingRequest{
			SrcWorkspaceID: flagSettingSrcWorkspaceID, SrcWorkitemTypeID: flagSettingSrcWorkitemTypeID,
			WorkspaceID: settingTargetWorkspaceID(),
		})
		if err != nil {
			return settingFailAPI(err)
		}
		return printSuccessResponse(result.ID, "", settingTargetWorkspaceID())
	}, "--src-workspace-id", flagSettingSrcWorkspaceID, "--src-workitem-type-id", flagSettingSrcWorkitemTypeID)
}

// runFsCopyBug 复制缺陷配置
func runFsCopyBug(cmd *cobra.Command, args []string) error {
	return settingRun("tapd field-setting copy-bug --src-workspace-id <id>", func() error {
		return settingDone(apiClient.CopyBugSetting(context.Background(), &model.CopyBugSettingRequest{
			SrcWorkspaceID: flagSettingSrcWorkspaceID, TargetWorkspaceID: settingTargetWorkspaceID(),
		}))
	}, "--src-workspace-id", flagSettingSrcWorkspaceID)
}

// runFsBugFieldsLabel 获取缺陷字段中英文名
func runFsBugFieldsLabel(cmd *cobra.Command, args []string) error {
	return settingJSON(apiClient.GetBugFieldsLabel(context.Background(), settingWorkspaceReq()))
}

// runFsBugFieldsInfo 获取缺陷字段及候选值
func runFsBugFieldsInfo(cmd *cobra.Command, args []string) error {
	return settingJSON(apiClient.GetBugFieldsInfo(context.Background(), &model.GetBugFieldsInfoRequest{
		WorkspaceID: flagWorkspaceID, AllOptions: flagSettingAllOptions,
	}))
}

// runFsTaskFieldsInfo 获取任务字段及候选值
func runFsTaskFieldsInfo(cmd *cobra.Command, args []string) error {
	return settingJSON(apiClient.GetTaskFieldsInfo(context.Background(), settingWorkspaceReq()))
}

// runFsTCaseFieldsInfo 获取测试用例字段及候选值
func runFsTCaseFieldsInfo(cmd *cobra.Command, args []string) error {
	return settingJSON(apiClient.GetTCaseFieldsInfo(context.Background(), settingWorkspaceReq()))
}

// runFsTestPlanFieldsInfo 获取测试计划字段及候选值
func runFsTestPlanFieldsInfo(cmd *cobra.Command, args []string) error {
	return settingJSON(apiClient.GetTestPlanFieldsInfo(context.Background(), settingWorkspaceReq()))
}

// runFsBugCustomFields 获取缺陷自定义字段配置
func runFsBugCustomFields(cmd *cobra.Command, args []string) error {
	return settingList[model.CustomFieldConfig](cmdContext(cmd), "/bugs/custom_fields_settings", settingWorkspaceReq().ToParams(), "CustomFieldConfig")
}

// runFsWorkspaceCustomFields 获取项目自定义字段配置
func runFsWorkspaceCustomFields(cmd *cobra.Command, args []string) error {
	return settingList[model.CustomFieldConfig](cmdContext(cmd), "/workspaces/workspace_custom_field_settings",
		map[string]string{"workspace_id": flagWorkspaceID}, "CustomFieldConfig")
}

// runCalEnable 设置启用工作日历
func runCalEnable(cmd *cobra.Command, args []string) error {
	return settingRun("tapd calendar enable --type <system|custom>", func() error {
		return settingJSON(apiClient.EnableWorkCalendar(context.Background(), &model.EnableWorkCalendarRequest{
			WorkspaceID: flagWorkspaceID, Type: flagCalendarType,
		}))
	}, "--type", flagCalendarType)
}

// runCalGet 获取自定义工作日历详情
func runCalGet(cmd *cobra.Command, args []string) error {
	return settingRun("tapd calendar get --year <year>", func() error {
		return settingJSON(apiClient.GetCustomWorkCalendar(context.Background(), &model.GetCustomWorkCalendarRequest{
			WorkspaceID: flagWorkspaceID, Year: flagCalendarYear,
		}))
	}, "--year", flagCalendarYear)
}

// runCalSet 设置自定义工作日历
func runCalSet(cmd *cobra.Command, args []string) error {
	return settingRun("tapd calendar set --year <year>", func() error {
		return settingJSON(apiClient.SetCustomWorkCalendar(context.Background(), &model.SetCustomWorkCalendarRequest{
			WorkspaceID: flagWorkspaceID, Year: flagCalendarYear, Weekdays: flagCalendarWeekdays,
			Holidays: flagCalendarHolidays, Workdays: flagCalendarWorkdays,
		}))
	}, "--year", flagCalendarYear)
}

// runCalSettings 获取工作日历设置列表
func runCalSettings(cmd *cobra.Command, args []string) error {
	return settingJSON(apiClient.GetWorkCalendarSettings(context.Background(), flagWorkspaceID))
}

// runSaWsCreateMiniProject 新建空间
func runSaWsCreateMiniProject(cmd *cobra.Command, args []string) error {
	return settingRun("tapd workspace create-mini-project --company-id <id> --name <name> --creator <nick>", func() error {
		result, err := apiClient.CreateMiniProject(context.Background(), &model.CreateMiniProjectRequest{
			CompanyID: flagSettingCompanyID, Name: flagName, Creator: flagSettingCreator,
			Description: flagDescription, TemplateID: flagSettingTemplateID,
		})
		if err != nil {
			return settingFailAPI(err)
		}
		return printSuccessResponse(result.WorkspaceID, result.WorkspaceURL, result.WorkspaceID)
	}, "--company-id", flagSettingCompanyID, "--name", flagName, "--creator", flagSettingCreator)
}

// runSaWsMiniProjects 获取用户参与的空间
func runSaWsMiniProjects(cmd *cobra.Command, args []string) error {
	return settingRun("tapd workspace mini-projects --user <user> --company-id <id>", func() error {
		return settingJSON(apiClient.GetMiniProjectList(context.Background(), &model.GetMiniProjectListRequest{
			User: flagSettingUser, CompanyID: flagSettingCompanyID, CanEdit: flagSettingCanEdit,
		}))
	}, "--user", flagSettingUser, "--company-id", flagSettingCompanyID)
}

// runSaWsCompanyProjects 获取公司项目列表
func runSaWsCompanyProjects(cmd *cobra.Command, args []string) error {
	return settingRun("tapd workspace company-projects --company-id <id>", func() error {
		req := &model.ListCompanyProjectsRequest{
			CompanyID: flagSettingCompanyID, Category: flagSettingCategory, WithExtends: flagSettingWithExtends,
		}
		return settingList[model.Workspace](cmdContext(cmd), "/workspaces/projects", req.ToParams(), "Workspace")
	}, "--company-id", flagSettingCompanyID)
}

// runSaWsUpdateInfo 更新项目信息
func runSaWsUpdateInfo(cmd *cobra.Command, args []string) error {
	return settingRun("tapd workspace update-info --field <field> --value <value>", func() error {
		return settingJSON(apiClient.UpdateWorkspaceInfo(context.Background(), &model.UpdateWorkspaceInfoRequest{
			WorkspaceID: flagWorkspaceID, Field: flagSettingField, Value: flagSettingValue,
		}))
	}, "--field", flagSettingField, "--value", flagSettingValue)
}

// settingCompanyID 获取公司 ID，未指定时回退到全局 --workspace-id
func settingCompanyID() string {
	if flagSettingCompanyID != "" {
		return flagSettingCompanyID
	}
	return flagWorkspaceID
}

// runSaUserPersonalSetting 获取用户个人配置
func runSaUserPersonalSetting(cmd *cobra.Command, args []string) error {
	return settingRun("tapd user personal-setting --nick <nick>", func() error {
		return settingJSON(apiClient.GetPersonalSetting(context.Background(), &model.GetPersonalSettingRequest{
			WorkspaceID: settingCompanyID(), Nick: flagSettingNick,
		}))
	}, "--nick", flagSettingNick)
}

// runSaUserThirdMapping 获取用户第三方系统映射
func runSaUserThirdMapping(cmd *cobra.Command, args []string) error {
	return settingRun("tapd user third-mapping --user-id <id>", func() error {
		return settingJSON(apiClient.GetThirdUserMapping(context.Background(), &model.GetThirdUserMappingRequest{
			WorkspaceID: settingCompanyID(), UserID: flagSettingUserID,
		}))
	}, "--user-id", flagSettingUserID)
}

// runSaUserLifeTimes 获取状态流转时间
func runSaUserLifeTimes(cmd *cobra.Command, args []string) error {
	return settingRun("tapd user life-times --entity-type <type> --entity-id <id>", func() error {
		req := &model.GetLifeTimesRequest{
			WorkspaceID: flagWorkspaceID, EntityType: flagSettingEntityType, EntityID: flagSettingEntityID,
			Created: flagSettingCreated, Limit: flagLimit, Page: flagPage, Order: flagOrder, Fields: flagFields,
		}
		return settingList[model.LifeTime](cmdContext(cmd), "/life_times", req.ToParams(), "LifeTime")
	}, "--entity-type", flagSettingEntityType, "--entity-id", flagSettingEntityID)
}

// runSaIterDashboard 获取迭代仪表盘自定义卡片内容
func runSaIterDashboard(cmd *cobra.Command, args []string) error {
	return settingRun("tapd iteration dashboard --iteration-id <id>", func() error {
		return settingJSON(apiClient.GetCustomDashBoardContent(context.Background(), &model.GetCustomDashBoardContentRequest{
			WorkspaceID: flagWorkspaceID, IterationID: flagSettingIterationID,
		}))
	}, "--iteration-id", flagSettingIterationID)
}

// runSaIterDashboardUpdate 修改迭代仪表盘自定义卡片内容
func runSaIterDashboardUpdate(cmd *cobra.Command, args []string) error {
	return settingRun("tapd iteration dashboard-update --iteration-id <id> --card-id <id> --content <text>", func() error {
		id, err := apiClient.UpdateCustomDashBoardContent(context.Background(), &model.UpdateCustomDashBoardContentRequest{
			WorkspaceID: flagWorkspaceID, IterationID: flagSettingIterationID, CardID: flagSettingCardID,
			Content: flagSettingContent, PlanAppID: flagSettingPlanAppID,
		})
		if err != nil {
			return settingFailAPI(err)
		}
		return printSuccessResponse(id, "", flagWorkspaceID)
	}, "--iteration-id", flagSettingIterationID, "--card-id", flagSettingCardID, "--content", flagSettingContent)
}

// runSaIterTemplateList 获取迭代模板列表
func runSaIterTemplateList(cmd *cobra.Command, args []string) error {
	return settingList[model.WorkitemTemplate](cmdContext(cmd), "/iterations/template_list", settingWorkspaceReq().ToParams(), "WorkitemTemplate")
}

// runSaIterTemplateFields 获取迭代模板字段配置
func runSaIterTemplateFields(cmd *cobra.Command, args []string) error {
	return settingRun("tapd iteration template-fields --template-id <id>", func() error {
		req := &model.GetIterationTemplateFieldsRequest{WorkspaceID: flagWorkspaceID, TemplateID: flagSettingTemplateID}
		return settingList[model.WorkitemTemplateField](cmdContext(cmd), "/iterations/template_fields", req.ToParams(), "WorkitemTemplateField")
	}, "--template-id", flagSettingTemplateID)
}

// runSaIterWorkitemTypes 获取迭代类别列表
func runSaIterWorkitemTypes(cmd *cobra.Command, args []string) error {
	return settingList[model.WorkitemType](cmdContext(cmd), "/iterations/workitem_types", settingWorkspaceReq().ToParams(), "WorkitemType")
}

// runSaIterDefaultTemplateFields 获取迭代类别默认模板字段配置
func runSaIterDefaultTemplateFields(cmd *cobra.Command, args []string) error {
	return settingRun("tapd iteration default-template-fields --workitem-type-id <id>", func() error {
		req := &model.GetDefaultTemplateFieldsByWorkitemTypeIDRequest{
			WorkspaceID: flagWorkspaceID, WorkitemTypeID: flagSettingWorkitemTypeID,
		}
		return settingList[model.WorkitemTemplateField](cmdContext(cmd), "/iterations/default_template_fields_by_workitem_type_id", req.ToParams(), "WorkitemTemplateField")
	}, "--workitem-type-id", flagSettingWorkitemTypeID)
}

// settingPlanAppsReq 构造计划应用列表请求
func settingPlanAppsReq() *model.GetPlanAppsRequest {
	return &model.GetPlanAppsRequest{
		WorkspaceID: flagWorkspaceID, ID: flagSettingID, Name: flagName, PlanIDField: flagSettingPlanIDField,
		Creator: flagSettingCreator, Created: flagSettingCreated, Modifier: flagSettingModifier,
		Modified: flagSettingModified, Limit: flagLimit, Page: flagPage, Order: flagOrder, Fields: flagFields,
	}
}

// settingPlanAppsCountReq 构造计划应用计数请求
func settingPlanAppsCountReq() *model.CountPlanAppsRequest {
	return &model.CountPlanAppsRequest{
		WorkspaceID: flagWorkspaceID, ID: flagSettingID, Name: flagName, PlanIDField: flagSettingPlanIDField,
		Creator: flagSettingCreator, Created: flagSettingCreated, Modifier: flagSettingModifier,
		Modified: flagSettingModified, Limit: flagLimit, Page: flagPage, Order: flagOrder, Fields: flagFields,
	}
}

// runSaIterPlanApps 获取计划应用列表
func runSaIterPlanApps(cmd *cobra.Command, args []string) error {
	return settingList[model.PlanApp](cmdContext(cmd), "/plan_apps", settingPlanAppsReq().ToParams(), "PlanApp")
}

// runSaIterPlanAppsCount 获取计划应用数量
func runSaIterPlanAppsCount(cmd *cobra.Command, args []string) error {
	return settingCount(cmdContext(cmd), "/plan_apps/count", settingPlanAppsCountReq().ToParams())
}

// settingViewReq 构造视图类列表请求的共有参数
func settingViewReq() (string, string, int, int, string, string) {
	return flagWorkspaceID, flagSettingViewConfID, flagLimit, flagPage, flagFields, flagCurrentUser
}

// runSaTaskViewTasks 获取视图对应的任务列表
func runSaTaskViewTasks(cmd *cobra.Command, args []string) error {
	return settingRun("tapd task view-tasks --view-conf-id <id>", func() error {
		wsID, viewID, limit, page, fields, currentUser := settingViewReq()
		req := &model.GetTasksByViewConfIDRequest{
			WorkspaceID: wsID, ViewConfID: viewID, CurrentUser: currentUser,
			Limit: limit, Page: page, Fields: fields,
		}
		return settingList[model.Task](cmdContext(cmd), "/tasks/get_tasks_by_view_conf_id", req.ToParams(), "Task")
	}, "--view-conf-id", flagSettingViewConfID)
}

// runSaBugTemplateFields 获取缺陷模板字段
func runSaBugTemplateFields(cmd *cobra.Command, args []string) error {
	return settingRun("tapd bug template fields --template-id <id>", func() error {
		req := &model.GetDefaultBugTemplateRequest{
			WorkspaceID: flagWorkspaceID, TemplateID: flagSettingTemplateID, UsePriorityLabel: flagSettingUsePriorityLabel,
		}
		return settingList[model.WorkitemTemplateField](cmdContext(cmd), "/bugs/get_default_bug_template", req.ToParams(), "WorkitemTemplateField")
	}, "--template-id", flagSettingTemplateID)
}

// runSaBugViewBugs 获取视图对应的缺陷列表
func runSaBugViewBugs(cmd *cobra.Command, args []string) error {
	return settingRun("tapd bug view-bugs --view-conf-id <id>", func() error {
		wsID, viewID, limit, page, fields, currentUser := settingViewReq()
		req := &model.GetBugsByViewConfIDRequest{
			WorkspaceID: wsID, ViewConfID: viewID, CurrentUser: currentUser,
			Limit: limit, Page: page, Fields: fields,
		}
		return settingList[model.Bug](cmdContext(cmd), "/bugs/get_bugs_by_view_conf_id", req.ToParams(), "Bug")
	}, "--view-conf-id", flagSettingViewConfID)
}

// runSaBugFilterToToken 将缺陷过滤条件转换成 QueryToken
func runSaBugFilterToToken(cmd *cobra.Command, args []string) error {
	if len(flagFilter) == 0 {
		output.PrintError(os.Stderr, "missing_parameter", "--filter is required",
			"Usage: tapd bug filter-to-token --filter <field=value>")
		os.Exit(output.ExitParamError)
	}
	req := &model.FilterToQueryTokenRequest{
		WorkspaceID: flagWorkspaceID, Filters: parseFilters(flagFilter),
		BlockType: flagSettingBlockType, ShowFields: flagSettingShowFields,
	}
	return settingJSON(apiClient.BugFilterToQueryToken(context.Background(), req))
}

// runSaBugIDsToToken 将缺陷 ID 列表转换成 QueryToken
func runSaBugIDsToToken(cmd *cobra.Command, args []string) error {
	return settingRun("tapd bug ids-to-token --ids <ids>", func() error {
		return settingJSON(apiClient.BugIDsToQueryToken(context.Background(), &model.BugIDsToQueryTokenRequest{
			WorkspaceID: flagWorkspaceID, IDs: flagSettingIDs,
		}))
	}, "--ids", flagSettingIDs)
}

// runSaWfAllLastSteps 获取所有工作流的结束状态
func runSaWfAllLastSteps(cmd *cobra.Command, args []string) error {
	return settingRun("tapd workflow all-last-steps --system <story|bug>", func() error {
		return settingJSON(apiClient.GetWorkflowAllLastSteps(context.Background(), settingWorkflowReq()))
	}, "--system", flagSettingSystem)
}

// runSaWfStepMap 获取工作流步骤映射
func runSaWfStepMap(cmd *cobra.Command, args []string) error {
	return settingRun("tapd workflow step-map --system <story|bug> --workitem-type-id <id>", func() error {
		return settingJSON(apiClient.GetWorkflowStepMap(context.Background(), settingWorkflowReq()))
	}, "--system", flagSettingSystem, "--workitem-type-id", flagSettingWorkitemTypeID)
}

// runSaWfAddBugStep 新增缺陷工作流步骤
func runSaWfAddBugStep(cmd *cobra.Command, args []string) error {
	return settingRun("tapd workflow add-bug-step --workflow-id <id> --step-name <name>", func() error {
		return settingJSON(apiClient.AddNewStepForBug(context.Background(), &model.AddNewStepForBugRequest{
			WorkspaceID: flagWorkspaceID, WorkflowID: flagSettingWorkflowID, StepName: flagSettingStepName,
		}))
	}, "--workflow-id", flagSettingWorkflowID, "--step-name", flagSettingStepName)
}
