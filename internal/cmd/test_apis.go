// Package cmd 中的 test_apis.go 实现了测试执行、看板、公共存储、Wiki 附属资源等扩展命令
package cmd

import (
	"encoding/json"
	"os"

	"github.com/spf13/cobra"
	"github.com/studyzy/tapd-ai-cli/internal/output"
	"github.com/studyzy/tapd-sdk-go/model"
)

var ( // 新增命令专用标志
	flagID                   string // flagID 是新增命令共用的通用 --id 标志
	flagTestApiTestPlanID    string // flagTestApiTestPlanID 是测试计划 ID 标志
	flagTestApiPlanID        string // flagTestApiPlanID 是关联关系中的测试计划 ID 标志
	flagTestApiTCaseID       string // flagTestApiTCaseID 是单个测试用例 ID 标志
	flagTestApiTCaseIDs      string // flagTestApiTCaseIDs 是多个测试用例 ID 标志
	flagTestApiStoryID       string // flagTestApiStoryID 是单个需求 ID 标志
	flagTestApiStoryIDs      string // flagTestApiStoryIDs 是多个需求 ID 标志
	flagTestApiCategoryID    string // flagTestApiCategoryID 是用例目录 ID 标志
	flagTestApiParentID      string // flagTestApiParentID 是父目录 ID 标志
	flagTestApiExecutor      string // flagTestApiExecutor 是执行人标志
	flagTestApiAssignee      string // flagTestApiAssignee 是负责人标志
	flagTestApiResultStatus  string // flagTestApiResultStatus 是执行结果标志
	flagTestApiResultRemark  string // flagTestApiResultRemark 是实际执行结果说明标志
	flagTestApiLastExecutor  string // flagTestApiLastExecutor 是最后执行人标志
	flagTestApiCreator       string // flagTestApiCreator 是创建人标志
	flagTestApiCreatedBy     string // flagTestApiCreatedBy 是附件创建人标志
	flagTestApiModifier      string // flagTestApiModifier 是修改人标志
	flagTestApiCreated       string // flagTestApiCreated 是创建时间标志
	flagTestApiModified      string // flagTestApiModified 是修改时间标志
	flagTestApiSorting       int    // flagTestApiSorting 是目录排序序号标志
	flagTestApiIncludeRepeat int    // flagTestApiIncludeRepeat 是获取全部详情数据的标志
	flagTestApiIterationID   string // flagTestApiIterationID 是迭代 ID 标志
	flagTestApiWikiID        string // flagTestApiWikiID 是 Wiki ID 标志
	flagTestApiTargetType    string // flagTestApiTargetType 是可访问范围类型标志
	flagTestApiTargetID      string // flagTestApiTargetID 是可访问范围目标 ID 标志
	flagTestApiUser          string // flagTestApiUser 是关注者昵称标志
	flagTestApiTag           string // flagTestApiTag 是 Wiki 标签标志
	flagTestApiFilename      string // flagTestApiFilename 是附件文件名标志
	flagTestApiSize          string // flagTestApiSize 是附件大小标志
	flagTestApiToken         string // flagTestApiToken 是 drawio 验证 token 标志
	flagTestApiFormID        string // flagTestApiFormID 是发布评审 ID 标志
	flagTestApiType          string // flagTestApiType 是附件类型标志
	flagTestApiContent       string // flagTestApiContent 是附件内容标志
	flagBoardID              string // flagBoardID 是看板 ID 标志
	flagBoardColumnID        string // flagBoardColumnID 是看板板块 ID 标志
	flagBoardBLabel          string // flagBoardBLabel 是看板标签 ID 标志
	flagBoardBegin           string // flagBoardBegin 是看板工作项开始时间标志
	flagBoardDue             string // flagBoardDue 是看板工作项截止时间标志
	flagBoardCC              string // flagBoardCC 是看板工作项参与人标志
	flagBoardPriority        string // flagBoardPriority 是看板工作项优先级标志
	flagBoardCreator         string // flagBoardCreator 是看板记录创建人标志
	flagBoardCreated         string // flagBoardCreated 是看板记录创建时间标志
	flagStorageDocument      string // flagStorageDocument 是公共存储文档名标志
	flagStorageData          string // flagStorageData 是公共存储数据 JSON 标志
	flagStorageCondition     string // flagStorageCondition 是公共存储条件 JSON 标志
	flagStorageOrder         string // flagStorageOrder 是公共存储排序规则标志
	flagStorageLimit         int    // flagStorageLimit 是公共存储条数限制标志
	flagStorageOffset        int    // flagStorageOffset 是公共存储偏移量标志
	flagStorageFields        string // flagStorageFields 是公共存储返回字段标志
)

var boardCmd = &cobra.Command{Use: "board", Short: "看板工作项管理"}                                                                                // boardCmd 是看板父命令
var storageCmd = &cobra.Command{Use: "storage", Short: "公共存储管理"}                                                                             // storageCmd 是公共存储父命令
var tcaseAssignCmd = &cobra.Command{Use: "assign", Short: "分配测试用例", RunE: runTCaseAssign}                                                    // tcaseAssignCmd 分配测试用例
var tcaseExecuteCmd = &cobra.Command{Use: "execute", Short: "执行测试用例", RunE: runTCaseExecute}                                                 // tcaseExecuteCmd 执行测试用例
var tcaseRemoveCmd = &cobra.Command{Use: "remove", Short: "将测试用例移出测试计划", RunE: runTCaseRemove}                                               // tcaseRemoveCmd 将测试用例移出测试计划
var tcaseResultCmd = &cobra.Command{Use: "result", Short: "获取测试用例执行结果", RunE: runTCaseResult}                                                // tcaseResultCmd 获取测试用例执行结果
var tcaseDeleteStoryRelationCmd = &cobra.Command{Use: "delete-story-relation", Short: "解除用例需求关联", RunE: runTCaseDeleteStoryRelation}         // tcaseDeleteStoryRelationCmd 解除测试用例与需求关联并移出测试计划
var tcaseCategoriesCmd = &cobra.Command{Use: "categories", Short: "查询测试用例目录列表", RunE: runTCaseCategories}                                    // tcaseCategoriesCmd 查询测试用例目录列表
var tcaseCountCategoriesCmd = &cobra.Command{Use: "count-categories", Short: "查询测试用例目录数量", RunE: runTCaseCountCategories}                    // tcaseCountCategoriesCmd 查询测试用例目录数量
var tcaseCreateCategoryCmd = &cobra.Command{Use: "create-category", Short: "创建测试用例目录", RunE: runTCaseCreateCategory}                         // tcaseCreateCategoryCmd 创建测试用例目录
var tcaseStoriesCmd = &cobra.Command{Use: "stories", Short: "获取测试用例关联的需求", RunE: runTCaseStories}                                            // tcaseStoriesCmd 获取测试用例关联的需求
var testPlanDetailsCmd = &cobra.Command{Use: "details", Short: "获取测试计划测试结果", RunE: runTestPlanDetails}                                       // testPlanDetailsCmd 获取测试计划测试结果
var testPlanRelativeStoriesCmd = &cobra.Command{Use: "relative-stories", Short: "获取测试计划关联的需求", RunE: runTestPlanRelativeStories}             // testPlanRelativeStoriesCmd 获取测试计划关联的需求
var testPlanByIterationCmd = &cobra.Command{Use: "by-iteration", Short: "获取迭代下测试计划", RunE: runTestPlanByIteration}                           // testPlanByIterationCmd 获取迭代下测试计划
var testPlanCreateStoryRelationCmd = &cobra.Command{Use: "create-story-relation", Short: "创建测试计划需求关联", RunE: runTestPlanCreateStoryRelation} // testPlanCreateStoryRelationCmd 创建测试计划和需求关联关系
var testPlanDeleteStoryRelationCmd = &cobra.Command{Use: "delete-story-relation", Short: "解除测试计划需求关联", RunE: runTestPlanDeleteStoryRelation} // testPlanDeleteStoryRelationCmd 解除测试计划和需求关联关系
var testPlanCreateTCaseRelationCmd = &cobra.Command{Use: "create-tcase-relation", Short: "创建测试计划用例关联", RunE: runTestPlanCreateTCaseRelation} // testPlanCreateTCaseRelationCmd 创建测试计划和测试用例关联关系
var wikiCountAttachmentsCmd = &cobra.Command{Use: "count-attachments", Short: "获取 Wiki 附件数量", RunE: runWikiCountAttachments}                 // wikiCountAttachmentsCmd 获取 Wiki 附件数量
var wikiDrawioCmd = &cobra.Command{Use: "drawio", Short: "获取 Wiki 内嵌 drawio 数据", RunE: runWikiDrawio}                                        // wikiDrawioCmd 获取 Wiki 内嵌 drawio 数据
var wikiPermissionsCmd = &cobra.Command{Use: "permissions", Short: "获取 Wiki 可访问范围", RunE: runWikiPermissions}                                // wikiPermissionsCmd 获取 Wiki 可访问范围
var wikiFollowersCmd = &cobra.Command{Use: "followers", Short: "获取 Wiki 关注人列表", RunE: runWikiFollowers}                                      // wikiFollowersCmd 获取 Wiki 关注人列表
var wikiCountFollowersCmd = &cobra.Command{Use: "count-followers", Short: "获取 Wiki 关注人数量", RunE: runWikiCountFollowers}                      // wikiCountFollowersCmd 获取 Wiki 关注人数量
var wikiTagsCmd = &cobra.Command{Use: "tags", Short: "获取 Wiki 标签信息列表", RunE: runWikiTags}                                                    // wikiTagsCmd 获取 Wiki 标签信息列表
var wikiCountTagsCmd = &cobra.Command{Use: "count-tags", Short: "获取 Wiki 标签信息数量", RunE: runWikiCountTags}                                    // wikiCountTagsCmd 获取 Wiki 标签信息数量
var launchCreateAccessoryCmd = &cobra.Command{Use: "create-accessory", Short: "创建发布评审附件", RunE: runLaunchCreateAccessory}                    // launchCreateAccessoryCmd 创建发布评审附件
var launchAccessoriesCmd = &cobra.Command{Use: "accessories", Short: "获取发布评审附件列表", RunE: runLaunchAccessories}                               // launchAccessoriesCmd 获取发布评审附件列表
var attachmentDownloadDocumentCmd = &cobra.Command{Use: "download-document", Short: "获取单个文档下载链接", RunE: runDownloadDocument}                 // attachmentDownloadDocumentCmd 获取单个文档下载链接
var boardCreateCmd = &cobra.Command{Use: "create", Short: "新建看板工作项", RunE: runBoardCreate}                                                   // boardCreateCmd 新建看板工作项
var boardListCmd = &cobra.Command{Use: "list", Short: "获取看板工作项列表", RunE: runBoardList}                                                       // boardListCmd 获取看板工作项列表
var boardUpdateCmd = &cobra.Command{Use: "update", Short: "更新看板工作项", RunE: runBoardUpdate}                                                   // boardUpdateCmd 更新看板工作项
var boardColumnsCmd = &cobra.Command{Use: "columns", Short: "获取看板板块列表", RunE: runBoardColumns}                                               // boardColumnsCmd 获取看板板块列表
var storageSaveCmd = &cobra.Command{Use: "save", Short: "保存数据到公共存储", RunE: runStorageSave}                                                   // storageSaveCmd 保存数据到公共存储
var storageQueryCmd = &cobra.Command{Use: "query", Short: "查询公共存储数据", RunE: runStorageQuery}                                                 // storageQueryCmd 查询公共存储数据
var storageUpdateCmd = &cobra.Command{Use: "update", Short: "更新公共存储数据", RunE: runStorageUpdate}                                              // storageUpdateCmd 更新公共存储数据
var storageDeleteCmd = &cobra.Command{Use: "delete", Short: "删除公共存储数据", RunE: runStorageDelete}                                              // storageDeleteCmd 删除公共存储数据

func init() { // init 注册新增命令及其标志
	tcaseCmd.AddCommand(tcaseAssignCmd, tcaseExecuteCmd, tcaseRemoveCmd, tcaseResultCmd,
		tcaseDeleteStoryRelationCmd, tcaseCategoriesCmd, tcaseCountCategoriesCmd,
		tcaseCreateCategoryCmd, tcaseStoriesCmd)
	testPlanCmd.AddCommand(testPlanDetailsCmd, testPlanRelativeStoriesCmd, testPlanByIterationCmd,
		testPlanCreateStoryRelationCmd, testPlanDeleteStoryRelationCmd, testPlanCreateTCaseRelationCmd)
	wikiCmd.AddCommand(wikiCountAttachmentsCmd, wikiDrawioCmd, wikiPermissionsCmd, wikiFollowersCmd,
		wikiCountFollowersCmd, wikiTagsCmd, wikiCountTagsCmd)
	launchCmd.AddCommand(launchCreateAccessoryCmd, launchAccessoriesCmd)
	attachmentCmd.AddCommand(attachmentDownloadDocumentCmd)
	boardCmd.AddCommand(boardCreateCmd, boardListCmd, boardUpdateCmd, boardColumnsCmd)
	storageCmd.AddCommand(storageSaveCmd, storageQueryCmd, storageUpdateCmd, storageDeleteCmd)
	rootCmd.AddCommand(boardCmd, storageCmd)
	bindTCaseApiFlags()
	bindTestPlanApiFlags()
	bindWikiApiFlags()
	bindLaunchApiFlags()
	bindBoardApiFlags()
	bindStorageApiFlags()
}

func bindTCaseApiFlags() { // bindTCaseApiFlags 绑定 tcase 扩展命令的标志
	tcaseAssignCmd.Flags().StringVar(&flagTestApiTestPlanID, "test-plan-id", "", "测试计划 ID（必需）")
	tcaseAssignCmd.Flags().StringVar(&flagTestApiTCaseID, "tcase-id", "", "用例 ID（多个用 , 隔开）")
	tcaseAssignCmd.Flags().StringVar(&flagTestApiCategoryID, "category-id", "", "用例目录 ID")
	tcaseAssignCmd.Flags().StringVar(&flagTestApiExecutor, "executor", "", "执行人")
	tcaseAssignCmd.Flags().StringVar(&flagTestApiAssignee, "assignee", "", "负责人")
	tcaseExecuteCmd.Flags().StringVar(&flagTestApiTestPlanID, "test-plan-id", "", "测试计划 ID（必需）")
	tcaseExecuteCmd.Flags().StringVar(&flagTestApiTCaseID, "tcase-id", "", "用例 ID（必需，多个用 , 隔开）")
	tcaseExecuteCmd.Flags().StringVar(&flagTestApiResultStatus, "result-status", "", "执行结果（pass/no_pass/block，必需）")
	tcaseExecuteCmd.Flags().StringVar(&flagTestApiLastExecutor, "last-executor", "", "执行人（必需）")
	tcaseExecuteCmd.Flags().StringVar(&flagTestApiResultRemark, "result-remark", "", "实际执行结果")
	tcaseRemoveCmd.Flags().StringVar(&flagTestApiTestPlanID, "test-plan-id", "", "测试计划 ID（必需）")
	tcaseRemoveCmd.Flags().StringVar(&flagTestApiTCaseID, "tcase-id", "", "用例 ID（必需，多个用 , 隔开）")
	tcaseRemoveCmd.Flags().StringVar(&flagTestApiStoryID, "story-id", "", "需求 ID")
	tcaseResultCmd.Flags().StringVar(&flagTestApiTestPlanID, "test-plan-id", "", "测试计划 ID（必需）")
	tcaseResultCmd.Flags().StringVar(&flagTestApiTCaseID, "tcase-id", "", "用例 ID（必需）")
	tcaseDeleteStoryRelationCmd.Flags().StringVar(&flagTestApiStoryID, "story-id", "", "需求 ID（必需）")
	tcaseDeleteStoryRelationCmd.Flags().StringVar(&flagTestApiTCaseID, "tcase-id", "", "用例 ID（必需）")
	tcaseDeleteStoryRelationCmd.Flags().StringVar(&flagTestApiTestPlanID, "test-plan-id", "", "测试计划 ID（必需）")
	bindTCaseCategoryFlags(tcaseCategoriesCmd, true)
	bindTCaseCategoryFlags(tcaseCountCategoriesCmd, false)
	tcaseCreateCategoryCmd.Flags().StringVar(&flagName, "name", "", "目录名称（必需）")
	tcaseCreateCategoryCmd.Flags().StringVar(&flagDescription, "description", "", "目录描述")
	tcaseCreateCategoryCmd.Flags().StringVar(&flagTestApiParentID, "parent-id", "", "父目录 ID")
	tcaseCreateCategoryCmd.Flags().StringVar(&flagTestApiCreator, "creator", "", "创建人")
	tcaseStoriesCmd.Flags().StringVar(&flagTestApiTCaseIDs, "tcase-ids", "", "用例 ID（必需，多个用 , 隔开）")
}

func bindTCaseCategoryFlags(cmd *cobra.Command, list bool) { // bindTCaseCategoryFlags 绑定测试用例目录查询/计数命令的标志
	cmd.Flags().StringVar(&flagID, "id", "", "目录 ID（支持多 ID）")
	cmd.Flags().StringVar(&flagName, "name", "", "目录名称（支持模糊匹配）")
	cmd.Flags().StringVar(&flagDescription, "description", "", "目录描述")
	cmd.Flags().StringVar(&flagTestApiParentID, "parent-id", "", "父目录 ID")
	cmd.Flags().StringVar(&flagTestApiModified, "modified", "", "最后修改时间")
	cmd.Flags().StringVar(&flagTestApiCreated, "created", "", "创建时间")
	cmd.Flags().StringVar(&flagTestApiCreator, "creator", "", "创建人")
	cmd.Flags().StringVar(&flagTestApiModifier, "modifier", "", "最后修改人")
	cmd.Flags().IntVar(&flagTestApiSorting, "sorting", 0, "排序序号")
	cmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	if list {
		cmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
		cmd.Flags().IntVar(&flagPage, "page", 1, "页码")
		cmd.Flags().StringVar(&flagOrder, "order", "", "排序规则")
		cmd.Flags().StringVar(&flagFields, "fields", "", "返回字段")
	}
}

func bindTestPlanApiFlags() { // bindTestPlanApiFlags 绑定 test-plan 扩展命令的标志
	testPlanDetailsCmd.Flags().StringVar(&flagID, "id", "", "测试计划 ID（必需）")
	testPlanDetailsCmd.Flags().StringVar(&flagTestApiLastExecutor, "last-executor", "", "最后执行人")
	testPlanDetailsCmd.Flags().IntVar(&flagTestApiIncludeRepeat, "include-repeat", 0, "=1 获取所有数据")
	testPlanDetailsCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
	testPlanDetailsCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	testPlanDetailsCmd.Flags().StringVar(&flagOrder, "order", "", "排序规则")
	testPlanDetailsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	testPlanRelativeStoriesCmd.Flags().StringVar(&flagTestApiTestPlanID, "test-plan-id", "", "测试计划 ID（必需）")
	testPlanByIterationCmd.Flags().StringVar(&flagTestApiIterationID, "iteration-id", "", "迭代 ID（必需）")
	testPlanByIterationCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
	testPlanByIterationCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	testPlanByIterationCmd.Flags().StringVar(&flagOrder, "order", "", "排序规则")
	for _, cmd := range []*cobra.Command{testPlanCreateStoryRelationCmd, testPlanDeleteStoryRelationCmd} {
		cmd.Flags().StringVar(&flagTestApiPlanID, "plan-id", "", "测试计划 ID（必需）")
		cmd.Flags().StringVar(&flagTestApiStoryIDs, "story-ids", "", "需求 ID（必需，多个用 , 隔开）")
		cmd.Flags().StringVar(&flagTestApiCreator, "creator", "", "创建人/操作人（必需）")
	}
	testPlanCreateTCaseRelationCmd.Flags().StringVar(&flagTestApiTestPlanID, "test-plan-id", "", "测试计划 ID（必需）")
	testPlanCreateTCaseRelationCmd.Flags().StringVar(&flagTestApiTCaseIDs, "tcase-ids", "", "用例 ID（必需，多个用 , 隔开）")
	testPlanCreateTCaseRelationCmd.Flags().StringVar(&flagTestApiCreator, "creator", "", "创建人（必需）")
}

func bindWikiApiFlags() { // bindWikiApiFlags 绑定 wiki 扩展命令的标志
	wikiCountAttachmentsCmd.Flags().StringVar(&flagID, "id", "", "附件 ID")
	wikiCountAttachmentsCmd.Flags().StringVar(&flagTestApiFilename, "filename", "", "文件名")
	wikiCountAttachmentsCmd.Flags().StringVar(&flagTestApiSize, "size", "", "文件大小（字节）")
	wikiCountAttachmentsCmd.Flags().StringVar(&flagOwner, "owner", "", "上传者")
	wikiCountAttachmentsCmd.Flags().StringVar(&flagTestApiCreated, "created", "", "创建时间")
	wikiCountAttachmentsCmd.Flags().StringVar(&flagTestApiModified, "modified", "", "最后修改时间")
	wikiCountAttachmentsCmd.Flags().StringVar(&flagTestApiWikiID, "wiki-id", "", "关联的 wiki ID")
	wikiCountAttachmentsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	wikiDrawioCmd.Flags().StringVar(&flagID, "id", "", "drawio 数据 ID（必需）")
	wikiDrawioCmd.Flags().StringVar(&flagTestApiToken, "token", "", "验证用 token")
	wikiPermissionsCmd.Flags().StringVar(&flagTestApiWikiID, "wiki-id", "", "wiki ID（必需）")
	wikiPermissionsCmd.Flags().StringVar(&flagTestApiTargetType, "target-type", "", "可访问类型")
	wikiPermissionsCmd.Flags().StringVar(&flagTestApiTargetID, "target-id", "", "用户或用户组 ID")
	bindWikiListFlags(wikiPermissionsCmd)
	for _, cmd := range []*cobra.Command{wikiFollowersCmd, wikiCountFollowersCmd} {
		cmd.Flags().StringVar(&flagID, "id", "", "记录 ID")
		cmd.Flags().StringVar(&flagTestApiWikiID, "wiki-id", "", "关联的 wiki ID")
		cmd.Flags().StringVar(&flagTestApiUser, "user", "", "关注者昵称")
		cmd.Flags().StringVar(&flagTestApiCreated, "created", "", "创建时间")
		cmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	}
	bindWikiListFlags(wikiFollowersCmd)
	for _, cmd := range []*cobra.Command{wikiTagsCmd, wikiCountTagsCmd} {
		cmd.Flags().StringVar(&flagTestApiWikiID, "wiki-id", "", "wiki ID")
		cmd.Flags().StringVar(&flagTestApiTag, "tag", "", "标签")
		cmd.Flags().StringVar(&flagTestApiCreator, "creator", "", "标签创建人")
		cmd.Flags().StringVar(&flagTestApiCreated, "created", "", "创建时间")
		cmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	}
	bindWikiListFlags(wikiTagsCmd)
}

func bindWikiListFlags(cmd *cobra.Command) { // bindWikiListFlags 绑定 wiki 列表命令的分页与排序标志
	cmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
	cmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	cmd.Flags().StringVar(&flagOrder, "order", "", "排序规则")
	if cmd == wikiPermissionsCmd || cmd == wikiFollowersCmd {
		cmd.Flags().StringVar(&flagFields, "fields", "", "返回字段列表")
	}
}

func bindLaunchApiFlags() { // bindLaunchApiFlags 绑定 launch 附件扩展命令的标志
	launchCreateAccessoryCmd.Flags().StringVar(&flagTestApiFormID, "form-id", "", "发布评审 ID（必需）")
	launchCreateAccessoryCmd.Flags().StringVar(&flagTestApiType, "type", "", "附件类型（必需）")
	launchCreateAccessoryCmd.Flags().StringVar(&flagTestApiContent, "content", "", "附件内容（必需）")
	launchAccessoriesCmd.Flags().StringVar(&flagTestApiFormID, "form-id", "", "发布评审 ID（必需）")
	launchAccessoriesCmd.Flags().StringVar(&flagID, "id", "", "附件 ID")
	launchAccessoriesCmd.Flags().StringVar(&flagTestApiCreatedBy, "created-by", "", "创建人")
	launchAccessoriesCmd.Flags().StringVar(&flagTestApiCreated, "created", "", "创建时间")
	launchAccessoriesCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	attachmentDownloadDocumentCmd.Flags().StringVar(&flagID, "id", "", "文档 ID（必需）")
}

func bindBoardApiFlags() { // bindBoardApiFlags 绑定 board 命令的标志
	bindBoardCardFlags(boardCreateCmd)
	boardCreateCmd.Flags().StringVar(&flagBoardID, "board-id", "", "看板 ID（必需）")
	boardCreateCmd.Flags().StringVar(&flagBoardColumnID, "column-id", "", "板块 ID（必需）")
	bindBoardCardFlags(boardUpdateCmd)
	boardUpdateCmd.Flags().StringVar(&flagID, "id", "", "工作项 ID（必需）")
	boardUpdateCmd.Flags().StringVar(&flagBoardColumnID, "column-id", "", "板块 ID（用于移动卡片）")
	boardListCmd.Flags().StringVar(&flagID, "id", "", "工作项 ID（支持多 ID）")
	boardListCmd.Flags().StringVar(&flagBoardID, "board-id", "", "看板 ID")
	boardListCmd.Flags().StringVar(&flagBoardColumnID, "column-id", "", "板块 ID")
	bindBoardCardFlags(boardListCmd)
	boardListCmd.Flags().StringVar(&flagBoardCreated, "created", "", "创建时间")
	boardListCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
	boardListCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	boardListCmd.Flags().StringVar(&flagFields, "fields", "", "返回字段")
	boardListCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
	boardColumnsCmd.Flags().StringVar(&flagID, "id", "", "板块 ID")
	boardColumnsCmd.Flags().StringVar(&flagName, "name", "", "板块名称")
	boardColumnsCmd.Flags().StringVar(&flagBoardID, "board-id", "", "看板 ID")
	boardColumnsCmd.Flags().StringVar(&flagStatus, "status", "", "状态")
	boardColumnsCmd.Flags().StringVar(&flagBoardCreated, "created", "", "创建时间")
	boardColumnsCmd.Flags().StringVar(&flagBoardCreator, "creator", "", "创建人")
	boardColumnsCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
	boardColumnsCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	boardColumnsCmd.Flags().StringVar(&flagOrder, "order", "", "排序规则")
	boardColumnsCmd.Flags().StringVar(&flagFields, "fields", "", "返回字段")
	boardColumnsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
}

func bindBoardCardFlags(cmd *cobra.Command) { // bindBoardCardFlags 绑定看板工作项通用字段标志
	cmd.Flags().StringVar(&flagName, "name", "", "工作项标题")
	cmd.Flags().StringVar(&flagOwner, "owner", "", "负责人")
	cmd.Flags().StringVar(&flagBoardCC, "cc", "", "参与人")
	cmd.Flags().StringVar(&flagStatus, "status", "", "状态")
	cmd.Flags().StringVar(&flagBoardBegin, "begin", "", "开始时间")
	cmd.Flags().StringVar(&flagBoardDue, "due", "", "截止时间")
	cmd.Flags().StringVar(&flagBoardBLabel, "b-label", "", "标签 ID")
	cmd.Flags().StringVar(&flagDescription, "description", "", "详细描述")
	cmd.Flags().StringVar(&flagBoardPriority, "priority", "", "优先级")
}

func bindStorageApiFlags() { // bindStorageApiFlags 绑定 storage 命令的标志
	for _, cmd := range []*cobra.Command{storageSaveCmd, storageQueryCmd, storageUpdateCmd, storageDeleteCmd} {
		cmd.Flags().StringVar(&flagStorageDocument, "document", "", "文档名（必需）")
	}
	storageSaveCmd.Flags().StringVar(&flagStorageData, "data", "", "要保存的数据 JSON（必需）")
	storageQueryCmd.Flags().StringVar(&flagStorageCondition, "condition", "", "查询条件 JSON")
	storageQueryCmd.Flags().StringVar(&flagStorageOrder, "order", "", "排序规则")
	storageQueryCmd.Flags().IntVar(&flagStorageLimit, "limit", 0, "条数限制")
	storageQueryCmd.Flags().IntVar(&flagStorageOffset, "offset", 0, "偏移量")
	storageQueryCmd.Flags().StringVar(&flagStorageFields, "fields", "", "返回字段")
	storageUpdateCmd.Flags().StringVar(&flagStorageCondition, "condition", "", "查询条件 JSON（必需）")
	storageUpdateCmd.Flags().StringVar(&flagStorageData, "data", "", "要更新的数据 JSON（必需）")
	storageDeleteCmd.Flags().StringVar(&flagStorageCondition, "condition", "", "查询条件 JSON（必需）")
}

func printTestAPIError(err error) error { // printTestAPIError 统一输出 API 错误并以 API 错误码退出
	apiError(err)
	return nil
}

func requireTestAPIFlag(value, name, usage string) bool { // requireTestAPIFlag 校验必需标志，缺失时输出参数错误并退出
	if value != "" {
		return true
	}
	output.PrintError(os.Stderr, "missing_parameter", "--"+name+" is required", "Usage: "+usage)
	os.Exit(output.ExitParamError)
	return false
}

func parseTestAPIJSONValue(raw, name string) (interface{}, bool) { // parseTestAPIJSONValue 解析 JSON 字符串参数，失败时输出参数错误并退出
	var value interface{}
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		output.PrintError(os.Stderr, "invalid_parameter", "invalid JSON for --"+name+": "+err.Error(), "")
		os.Exit(output.ExitParamError)
		return nil, false
	}
	return value, true
}

func runTCaseAssign(cmd *cobra.Command, args []string) error { // runTCaseAssign 分配测试用例
	if !requireTestAPIFlag(flagTestApiTestPlanID, "test-plan-id", "tapd tcase assign --test-plan-id <id>") {
		return nil
	}
	req := &model.AssignTCaseInstanceRequest{
		WorkspaceID: flagWorkspaceID, TestPlanID: flagTestApiTestPlanID, TCaseID: flagTestApiTCaseID, CategoryID: flagTestApiCategoryID, Executor: flagTestApiExecutor, Assignee: flagTestApiAssignee,
	}
	if err := apiClient.AssignTCaseInstance(cmdContext(cmd), req); err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(flagTestApiTestPlanID, "", flagWorkspaceID)
}

func runTCaseExecute(cmd *cobra.Command, args []string) error { // runTCaseExecute 执行测试用例
	usage := "tapd tcase execute --test-plan-id <id> --tcase-id <id> --result-status <status> --last-executor <user>"
	if !requireTestAPIFlag(flagTestApiTestPlanID, "test-plan-id", usage) || !requireTestAPIFlag(flagTestApiTCaseID, "tcase-id", usage) || !requireTestAPIFlag(flagTestApiResultStatus, "result-status", usage) || !requireTestAPIFlag(flagTestApiLastExecutor, "last-executor", usage) {
		return nil
	}
	req := &model.ExecuteTCaseInstanceRequest{
		WorkspaceID: flagWorkspaceID, TestPlanID: flagTestApiTestPlanID, TCaseID: flagTestApiTCaseID, ResultStatus: flagTestApiResultStatus, LastExecutor: flagTestApiLastExecutor, ResultRemark: flagTestApiResultRemark,
	}
	if err := apiClient.ExecuteTCaseInstance(cmdContext(cmd), req); err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(flagTestApiTCaseID, "", flagWorkspaceID)
}

func runTCaseRemove(cmd *cobra.Command, args []string) error { // runTCaseRemove 将测试用例移出测试计划
	usage := "tapd tcase remove --test-plan-id <id> --tcase-id <id>"
	if !requireTestAPIFlag(flagTestApiTestPlanID, "test-plan-id", usage) || !requireTestAPIFlag(flagTestApiTCaseID, "tcase-id", usage) {
		return nil
	}
	req := &model.RemoveTCaseInstanceRequest{
		WorkspaceID: flagWorkspaceID, TestPlanID: flagTestApiTestPlanID, TCaseID: flagTestApiTCaseID, StoryID: flagTestApiStoryID,
	}
	if err := apiClient.RemoveTCaseInstance(cmdContext(cmd), req); err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(flagTestApiTCaseID, "", flagWorkspaceID)
}

func runTCaseResult(cmd *cobra.Command, args []string) error { // runTCaseResult 获取测试用例执行结果
	usage := "tapd tcase result --test-plan-id <id> --tcase-id <id>"
	if !requireTestAPIFlag(flagTestApiTestPlanID, "test-plan-id", usage) || !requireTestAPIFlag(flagTestApiTCaseID, "tcase-id", usage) {
		return nil
	}
	req := &model.TCaseResultRequest{
		WorkspaceID: flagWorkspaceID, TestPlanID: flagTestApiTestPlanID, TCaseID: flagTestApiTCaseID,
	}
	data, err := apiClient.GetTCaseResult(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runTCaseDeleteStoryRelation(cmd *cobra.Command, args []string) error { // runTCaseDeleteStoryRelation 解除测试用例与需求关联并移出测试计划
	usage := "tapd tcase delete-story-relation --story-id <id> --tcase-id <id> --test-plan-id <id>"
	if !requireTestAPIFlag(flagTestApiStoryID, "story-id", usage) || !requireTestAPIFlag(flagTestApiTCaseID, "tcase-id", usage) || !requireTestAPIFlag(flagTestApiTestPlanID, "test-plan-id", usage) {
		return nil
	}
	req := &model.DeleteTCaseStoryRelationRequest{
		WorkspaceID: flagWorkspaceID, StoryID: flagTestApiStoryID, TCaseID: flagTestApiTCaseID, TestPlanID: flagTestApiTestPlanID,
	}
	if err := apiClient.DeleteTCaseStoryRelation(cmdContext(cmd), req); err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(flagTestApiTCaseID, "", flagWorkspaceID)
}

func runTCaseCategories(cmd *cobra.Command, args []string) error { // runTCaseCategories 查询测试用例目录列表
	req := testAPICategoryListRequest()
	data, err := listWithFilters[model.TCaseCategory](cmdContext(cmd), apiClient, "/tcase_categories", req.ToParams(), flagFilter, "TcaseCategory")
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runTCaseCountCategories(cmd *cobra.Command, args []string) error { // runTCaseCountCategories 查询测试用例目录数量
	req := &model.CountTCaseCategoriesRequest{
		WorkspaceID: flagWorkspaceID, ID: flagID, Name: flagName, Description: flagDescription, ParentID: flagTestApiParentID, Modified: flagTestApiModified, Created: flagTestApiCreated, Creator: flagTestApiCreator, Modifier: flagTestApiModifier, Sorting: flagTestApiSorting,
	}
	count, err := countWithFilters(cmdContext(cmd), apiClient, "/tcase_categories/count", req.ToParams(), flagFilter)
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}

func testAPICategoryListRequest() *model.ListTCaseCategoriesRequest { // testAPICategoryListRequest 构造测试用例目录列表请求
	return &model.ListTCaseCategoriesRequest{
		WorkspaceID: flagWorkspaceID, ID: flagID, Name: flagName, Description: flagDescription, ParentID: flagTestApiParentID, Modified: flagTestApiModified, Created: flagTestApiCreated,
		Creator: flagTestApiCreator, Modifier: flagTestApiModifier, Sorting: flagTestApiSorting, Limit: flagLimit, Page: flagPage, Order: flagOrder, Fields: flagFields,
	}
}

func runTCaseCreateCategory(cmd *cobra.Command, args []string) error { // runTCaseCreateCategory 创建测试用例目录
	if !requireTestAPIFlag(flagName, "name", "tapd tcase create-category --name <name>") {
		return nil
	}
	req := &model.CreateTCaseCategoryRequest{
		WorkspaceID: flagWorkspaceID, Name: flagName, Description: flagDescription, ParentID: flagTestApiParentID, Creator: flagTestApiCreator,
	}
	result, err := apiClient.CreateTCaseCategory(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(result.ID, "", flagWorkspaceID)
}

func runTCaseStories(cmd *cobra.Command, args []string) error { // runTCaseStories 获取测试用例关联的需求
	if !requireTestAPIFlag(flagTestApiTCaseIDs, "tcase-ids", "tapd tcase stories --tcase-ids <ids>") {
		return nil
	}
	req := &model.GetStoryByTCaseIDRequest{WorkspaceID: flagWorkspaceID, TCaseIDs: flagTestApiTCaseIDs}
	data, err := apiClient.GetStoryByTCaseID(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runTestPlanDetails(cmd *cobra.Command, args []string) error { // runTestPlanDetails 获取测试计划测试结果
	if !requireTestAPIFlag(flagID, "id", "tapd test-plan details --id <plan_id>") {
		return nil
	}
	req := &model.TestPlanIDRequest{
		WorkspaceID: flagWorkspaceID, ID: flagID, LastExecutor: flagTestApiLastExecutor, IncludeRepeat: flagTestApiIncludeRepeat, Limit: flagLimit, Page: flagPage, Order: flagOrder,
	}
	data, err := listWithFilters[model.TCaseWithResult](cmdContext(cmd), apiClient, "/test_plans/details", req.ToParams(), flagFilter, "Tcase")
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runTestPlanRelativeStories(cmd *cobra.Command, args []string) error { // runTestPlanRelativeStories 获取测试计划关联的需求
	if !requireTestAPIFlag(flagTestApiTestPlanID, "test-plan-id", "tapd test-plan relative-stories --test-plan-id <id>") {
		return nil
	}
	req := &model.TestPlanRelativeStoriesRequest{WorkspaceID: flagWorkspaceID, TestPlanID: flagTestApiTestPlanID}
	data, err := apiClient.GetTestPlanRelativeStories(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runTestPlanByIteration(cmd *cobra.Command, args []string) error { // runTestPlanByIteration 获取迭代下测试计划
	if !requireTestAPIFlag(flagTestApiIterationID, "iteration-id", "tapd test-plan by-iteration --iteration-id <id>") {
		return nil
	}
	req := &model.TestPlansByIterationIDRequest{
		WorkspaceID: flagWorkspaceID, IterationID: flagTestApiIterationID, Limit: flagLimit, Page: flagPage, Order: flagOrder,
	}
	data, err := apiClient.ListTestPlansByIterationID(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func testAPIStoryRelationRequest() *model.TestPlanStoryRelationRequest { // testAPIStoryRelationRequest 构造测试计划需求关联请求
	return &model.TestPlanStoryRelationRequest{
		WorkspaceID: flagWorkspaceID, PlanID: flagTestApiPlanID, StoryIDs: flagTestApiStoryIDs, Creator: flagTestApiCreator,
	}
}

func runTestPlanCreateStoryRelation(cmd *cobra.Command, args []string) error { // runTestPlanCreateStoryRelation 创建测试计划和需求关联关系
	usage := "tapd test-plan create-story-relation --plan-id <id> --story-ids <ids> --creator <user>"
	if !testAPIStoryRelationFlags(usage) {
		return nil
	}
	if err := apiClient.CreateTestPlanStoryRelation(cmdContext(cmd), testAPIStoryRelationRequest()); err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(flagTestApiPlanID, "", flagWorkspaceID)
}

func runTestPlanDeleteStoryRelation(cmd *cobra.Command, args []string) error { // runTestPlanDeleteStoryRelation 解除测试计划和需求关联关系
	usage := "tapd test-plan delete-story-relation --plan-id <id> --story-ids <ids> --creator <user>"
	if !testAPIStoryRelationFlags(usage) {
		return nil
	}
	if err := apiClient.DeleteTestPlanStoryRelation(cmdContext(cmd), testAPIStoryRelationRequest()); err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(flagTestApiPlanID, "", flagWorkspaceID)
}

func testAPIStoryRelationFlags(usage string) bool { // testAPIStoryRelationFlags 校验测试计划需求关联命令的必需标志
	return requireTestAPIFlag(flagTestApiPlanID, "plan-id", usage) &&
		requireTestAPIFlag(flagTestApiStoryIDs, "story-ids", usage) &&
		requireTestAPIFlag(flagTestApiCreator, "creator", usage)
}

func runTestPlanCreateTCaseRelation(cmd *cobra.Command, args []string) error { // runTestPlanCreateTCaseRelation 创建测试计划和测试用例关联关系
	usage := "tapd test-plan create-tcase-relation --test-plan-id <id> --tcase-ids <ids> --creator <user>"
	if !requireTestAPIFlag(flagTestApiTestPlanID, "test-plan-id", usage) || !requireTestAPIFlag(flagTestApiTCaseIDs, "tcase-ids", usage) || !requireTestAPIFlag(flagTestApiCreator, "creator", usage) {
		return nil
	}
	req := &model.TestPlanTCaseRelationRequest{
		WorkspaceID: flagWorkspaceID, TestPlanID: flagTestApiTestPlanID, TCaseIDs: flagTestApiTCaseIDs, Creator: flagTestApiCreator,
	}
	if err := apiClient.CreateTestPlanTCaseRelation(cmdContext(cmd), req); err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(flagTestApiTestPlanID, "", flagWorkspaceID)
}

func runWikiCountAttachments(cmd *cobra.Command, args []string) error { // runWikiCountAttachments 获取 Wiki 附件数量
	req := &model.CountWikiAttachmentsRequest{
		WorkspaceID: flagWorkspaceID, ID: flagID, Filename: flagTestApiFilename, Size: flagTestApiSize, Owner: flagOwner, Created: flagTestApiCreated, Modified: flagTestApiModified, WikiID: flagTestApiWikiID,
	}
	return printTestAPICount(cmd, "/tapd_wikis_attachments/count", req.ToParams())
}

func runWikiDrawio(cmd *cobra.Command, args []string) error { // runWikiDrawio 获取 Wiki 内嵌 drawio 数据
	if !requireTestAPIFlag(flagID, "id", "tapd wiki drawio --id <id>") {
		return nil
	}
	req := &model.GetWikiDrawioRequest{WorkspaceID: flagWorkspaceID, ID: flagID, Token: flagTestApiToken}
	data, err := apiClient.GetWikiDrawio(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runWikiPermissions(cmd *cobra.Command, args []string) error { // runWikiPermissions 获取 Wiki 可访问范围
	if !requireTestAPIFlag(flagTestApiWikiID, "wiki-id", "tapd wiki permissions --wiki-id <id>") {
		return nil
	}
	req := &model.ListWikiEntityPermissionsRequest{
		WorkspaceID: flagWorkspaceID, WikiID: flagTestApiWikiID, TargetType: flagTestApiTargetType, TargetID: flagTestApiTargetID, Limit: flagLimit, Page: flagPage, Order: flagOrder, Fields: flagFields,
	}
	data, err := listWithFilters[model.WikiEntityPermission](cmdContext(cmd), apiClient, "/tapd_wikis_entity_permissions", req.ToParams(), flagFilter, "EntityPermission")
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runWikiFollowers(cmd *cobra.Command, args []string) error { // runWikiFollowers 获取 Wiki 关注人列表
	req := &model.ListWikiFollowersRequest{
		WorkspaceID: flagWorkspaceID, ID: flagID, WikiID: flagTestApiWikiID, User: flagTestApiUser, Created: flagTestApiCreated, Limit: flagLimit, Page: flagPage, Order: flagOrder, Fields: flagFields,
	}
	data, err := listWithFilters[model.WikiFollower](cmdContext(cmd), apiClient, "/tapd_wikis_followers", req.ToParams(), flagFilter, "UserFollows")
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runWikiCountFollowers(cmd *cobra.Command, args []string) error { // runWikiCountFollowers 获取 Wiki 关注人数量
	req := &model.CountWikiFollowersRequest{
		WorkspaceID: flagWorkspaceID, ID: flagID, WikiID: flagTestApiWikiID, User: flagTestApiUser, Created: flagTestApiCreated,
	}
	return printTestAPICount(cmd, "/tapd_wikis_followers/count", req.ToParams())
}

func runWikiTags(cmd *cobra.Command, args []string) error { // runWikiTags 获取 Wiki 标签信息列表
	req := &model.ListWikiTagsRequest{
		WorkspaceID: flagWorkspaceID, WikiID: flagTestApiWikiID, Tag: flagTestApiTag, Creator: flagTestApiCreator, Created: flagTestApiCreated, Limit: flagLimit, Page: flagPage, Order: flagOrder,
	}
	data, err := listWithFilters[model.WikiTag](cmdContext(cmd), apiClient, "/tapd_wikis_tags", req.ToParams(), flagFilter, "Tags")
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runWikiCountTags(cmd *cobra.Command, args []string) error { // runWikiCountTags 获取 Wiki 标签信息数量
	req := &model.CountWikiTagsRequest{
		WorkspaceID: flagWorkspaceID, WikiID: flagTestApiWikiID, Tag: flagTestApiTag, Creator: flagTestApiCreator, Created: flagTestApiCreated,
	}
	return printTestAPICount(cmd, "/tapd_wikis_tags/count", req.ToParams())
}

func printTestAPICount(cmd *cobra.Command, endpoint string, params map[string]string) error { // printTestAPICount 执行计数请求并输出精简数量响应
	count, err := countWithFilters(cmdContext(cmd), apiClient, endpoint, params, flagFilter)
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}

func runLaunchCreateAccessory(cmd *cobra.Command, args []string) error { // runLaunchCreateAccessory 创建发布评审附件
	usage := "tapd launch create-accessory --form-id <id> --type <type> --content <content>"
	if !requireTestAPIFlag(flagTestApiFormID, "form-id", usage) || !requireTestAPIFlag(flagTestApiType, "type", usage) || !requireTestAPIFlag(flagTestApiContent, "content", usage) {
		return nil
	}
	req := &model.CreateLaunchAccessoryRequest{
		WorkspaceID: flagWorkspaceID, FormID: flagTestApiFormID, Type: flagTestApiType, Content: flagTestApiContent,
	}
	result, err := apiClient.CreateLaunchAccessory(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(result.ID, "", flagWorkspaceID)
}

func runLaunchAccessories(cmd *cobra.Command, args []string) error { // runLaunchAccessories 获取发布评审附件列表
	if !requireTestAPIFlag(flagTestApiFormID, "form-id", "tapd launch accessories --form-id <id>") {
		return nil
	}
	req := &model.GetLaunchAccessoriesRequest{
		WorkspaceID: flagWorkspaceID, FormID: flagTestApiFormID, ID: flagID, CreatedBy: flagTestApiCreatedBy, Created: flagTestApiCreated,
	}
	data, err := listWithFilters[model.LaunchAccessory](cmdContext(cmd), apiClient, "/launch_accessories", req.ToParams(), flagFilter, "LaunchAccessory")
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runDownloadDocument(cmd *cobra.Command, args []string) error { // runDownloadDocument 获取单个文档下载链接
	if !requireTestAPIFlag(flagID, "id", "tapd attachment download-document --id <id>") {
		return nil
	}
	req := &model.DownloadDocumentRequest{WorkspaceID: flagWorkspaceID, ID: flagID}
	data, err := apiClient.DownloadDocument(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runBoardCreate(cmd *cobra.Command, args []string) error { // runBoardCreate 新建看板工作项
	usage := "tapd board create --name <name> --board-id <id> --column-id <id>"
	if !requireTestAPIFlag(flagName, "name", usage) || !requireTestAPIFlag(flagBoardID, "board-id", usage) || !requireTestAPIFlag(flagBoardColumnID, "column-id", usage) {
		return nil
	}
	req := &model.CreateBoardCardRequest{
		WorkspaceID: flagWorkspaceID, Name: flagName, BoardID: flagBoardID, ColumnID: flagBoardColumnID, Owner: flagOwner, CC: flagBoardCC, Status: flagStatus, Begin: flagBoardBegin, Due: flagBoardDue, BLabel: flagBoardBLabel, Description: flagDescription, Priority: flagBoardPriority,
	}
	result, err := apiClient.CreateBoardCard(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(result.ID, "", flagWorkspaceID)
}

func runBoardList(cmd *cobra.Command, args []string) error { // runBoardList 获取看板工作项列表
	req := &model.GetBoardCardsRequest{
		WorkspaceID: flagWorkspaceID, ID: flagID, BoardID: flagBoardID, ColumnID: flagBoardColumnID, Owner: flagOwner, CC: flagBoardCC, Status: flagStatus, Name: flagName, Created: flagBoardCreated, Begin: flagBoardBegin, Due: flagBoardDue, BLabel: flagBoardBLabel, Limit: flagLimit, Page: flagPage, Fields: flagFields,
	}
	data, err := listWithFilters[model.BoardCard](cmdContext(cmd), apiClient, "/board_cards", req.ToParams(), flagFilter, "BoardCard")
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runBoardUpdate(cmd *cobra.Command, args []string) error { // runBoardUpdate 更新看板工作项
	if !requireTestAPIFlag(flagID, "id", "tapd board update --id <id>") {
		return nil
	}
	req := &model.UpdateBoardCardRequest{
		WorkspaceID: flagWorkspaceID, ID: flagID, Name: flagName, Owner: flagOwner, CC: flagBoardCC, Status: flagStatus, Begin: flagBoardBegin, Due: flagBoardDue, BLabel: flagBoardBLabel, Description: flagDescription, ColumnID: flagBoardColumnID, Priority: flagBoardPriority,
	}
	result, err := apiClient.UpdateBoardCard(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return printSuccessResponse(result.ID, "", flagWorkspaceID)
}

func runBoardColumns(cmd *cobra.Command, args []string) error { // runBoardColumns 获取看板板块列表
	req := &model.GetBoardColumnsRequest{
		WorkspaceID: flagWorkspaceID, ID: flagID, Name: flagName, BoardID: flagBoardID, Status: flagStatus, Created: flagBoardCreated, Creator: flagBoardCreator, Limit: flagLimit, Page: flagPage, Order: flagOrder, Fields: flagFields,
	}
	data, err := listWithFilters[model.BoardColumn](cmdContext(cmd), apiClient, "/board_columns", req.ToParams(), flagFilter, "Column")
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, data, !flagPretty)
}

func runStorageSave(cmd *cobra.Command, args []string) error { // runStorageSave 保存数据到公共存储
	if !requireTestAPIFlag(flagStorageDocument, "document", "tapd storage save --document <name> --data <json>") || !requireTestAPIFlag(flagStorageData, "data", "tapd storage save --document <name> --data <json>") {
		return nil
	}
	data, ok := parseTestAPIJSONValue(flagStorageData, "data")
	if !ok {
		return nil
	}
	result, err := apiClient.StorageSave(cmdContext(cmd), &model.StorageSaveRequest{
		Document: flagStorageDocument, Data: data,
	})
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, result, !flagPretty)
}

func runStorageQuery(cmd *cobra.Command, args []string) error { // runStorageQuery 查询公共存储数据
	if !requireTestAPIFlag(flagStorageDocument, "document", "tapd storage query --document <name>") {
		return nil
	}
	req := &model.StorageQueryRequest{
		Document: flagStorageDocument, Order: flagStorageOrder, Limit: flagStorageLimit, Offset: flagStorageOffset, Fields: flagStorageFields,
	}
	if flagStorageCondition != "" {
		condition, ok := parseTestAPIJSONValue(flagStorageCondition, "condition")
		if !ok {
			return nil
		}
		req.Condition = condition
	}
	result, err := apiClient.StorageQuery(cmdContext(cmd), req)
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, result, !flagPretty)
}

func runStorageUpdate(cmd *cobra.Command, args []string) error { // runStorageUpdate 更新公共存储数据
	usage := "tapd storage update --document <name> --condition <json> --data <json>"
	if !requireTestAPIFlag(flagStorageDocument, "document", usage) || !requireTestAPIFlag(flagStorageCondition, "condition", usage) || !requireTestAPIFlag(flagStorageData, "data", usage) {
		return nil
	}
	condition, ok := parseTestAPIJSONValue(flagStorageCondition, "condition")
	if !ok {
		return nil
	}
	data, ok := parseTestAPIJSONValue(flagStorageData, "data")
	if !ok {
		return nil
	}
	result, err := apiClient.StorageUpdate(cmdContext(cmd), &model.StorageUpdateRequest{
		Document: flagStorageDocument, Condition: condition, Data: data,
	})
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, result, !flagPretty)
}

func runStorageDelete(cmd *cobra.Command, args []string) error { // runStorageDelete 删除公共存储数据
	usage := "tapd storage delete --document <name> --condition <json>"
	if !requireTestAPIFlag(flagStorageDocument, "document", usage) || !requireTestAPIFlag(flagStorageCondition, "condition", usage) {
		return nil
	}
	condition, ok := parseTestAPIJSONValue(flagStorageCondition, "condition")
	if !ok {
		return nil
	}
	result, err := apiClient.StorageDelete(cmdContext(cmd), &model.StorageDeleteRequest{
		Document: flagStorageDocument, Condition: condition,
	})
	if err != nil {
		return printTestAPIError(err)
	}
	return output.PrintJSON(os.Stdout, result, !flagPretty)
}
