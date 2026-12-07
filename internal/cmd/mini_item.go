// Package cmd 中的 mini_item.go 实现了轻协作工作项（mini-item）相关命令
package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/studyzy/tapd-ai-cli/internal/output"
	"github.com/studyzy/tapd-sdk-go/model"
)

// mini-item 命令专用的标志变量，与全局共享变量区分
var (
	flagMiniItemID               string // 工作项、分组或动态 ID
	flagMiniItemPriority         string // 优先级
	flagMiniItemIsArchived       string // 是否归档
	flagMiniItemCreator          string // 创建人
	flagMiniItemBegin            string // 预计开始
	flagMiniItemDue              string // 预计结束
	flagMiniItemCreated          string // 创建时间
	flagMiniItemModified         string // 最后修改时间
	flagMiniItemCompleted        string // 完成时间
	flagMiniItemProgressManual   string // 手动进度
	flagMiniItemCategoryID       string // 分组 ID
	flagMiniItemChildrenID       string // 子工作项 ID
	flagMiniItemDeleted          string // 删除时间
	flagMiniItemMiniItemID       string // 关联查询的工作项 ID
	flagMiniItemChangeType       string // 变更类型
	flagMiniItemChangeSummary    string // 变更描述
	flagMiniItemComment          string // 评论
	flagMiniItemChangeField      string // 指定变更字段
	flagMiniItemNeedParseChanges string // 是否返回 field_changes
	flagMiniItemChanges          string // 变更详细记录
	flagMiniItemTargetType       string // 关联目标对象类型
	flagMiniItemSourceID         string // 关联源对象 ID
	flagMiniItemTargetID         string // 关联目标对象 ID
)

// miniItemCmd 是 mini-item 父命令
var miniItemCmd = &cobra.Command{
	Use:   "mini-item",
	Short: "轻协作工作项",
}

// miniItemListCmd 查询工作项列表
var miniItemListCmd = &cobra.Command{
	Use:   "list",
	Short: "查询轻协作工作项列表",
	RunE:  runMiniItemList,
}

// miniItemShowCmd 查看工作项详情
var miniItemShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "查看轻协作工作项详情",
	Args:  cobra.ExactArgs(1),
	RunE:  runMiniItemShow,
}

// miniItemCreateCmd 创建工作项
var miniItemCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建轻协作工作项",
	RunE:  runMiniItemCreate,
}

// miniItemUpdateCmd 更新工作项
var miniItemUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "更新轻协作工作项",
	Args:  cobra.ExactArgs(1),
	RunE:  runMiniItemUpdate,
}

// miniItemCountCmd 查询工作项数量
var miniItemCountCmd = &cobra.Command{
	Use:   "count",
	Short: "查询轻协作工作项数量",
	RunE:  runMiniItemCount,
}

// miniItemCategoryListCmd 查询工作项分组列表
var miniItemCategoryListCmd = &cobra.Command{
	Use:   "category-list",
	Short: "查询轻协作工作项分组列表",
	RunE:  runMiniItemCategoryList,
}

// miniItemCategoryCreateCmd 创建工作项分组
var miniItemCategoryCreateCmd = &cobra.Command{
	Use:   "category-create",
	Short: "创建轻协作工作项分组",
	RunE:  runMiniItemCategoryCreate,
}

// miniItemCategoryUpdateCmd 更新工作项分组
var miniItemCategoryUpdateCmd = &cobra.Command{
	Use:   "category-update <id>",
	Short: "更新轻协作工作项分组",
	Args:  cobra.ExactArgs(1),
	RunE:  runMiniItemCategoryUpdate,
}

// miniItemCategoryCountCmd 查询工作项分组数量
var miniItemCategoryCountCmd = &cobra.Command{
	Use:   "category-count",
	Short: "查询轻协作工作项分组数量",
	RunE:  runMiniItemCategoryCount,
}

// miniItemChangesCmd 查询工作项动态列表
var miniItemChangesCmd = &cobra.Command{
	Use:   "changes",
	Short: "查询轻协作工作项动态",
	RunE:  runMiniItemChanges,
}

// miniItemChangesCountCmd 查询工作项动态数量
var miniItemChangesCountCmd = &cobra.Command{
	Use:   "changes-count",
	Short: "查询轻协作工作项动态数量",
	RunE:  runMiniItemChangesCount,
}

// miniItemFieldsCmd 查询工作项自定义字段配置
var miniItemFieldsCmd = &cobra.Command{
	Use:   "fields",
	Short: "获取轻协作工作项自定义字段配置",
	RunE:  runMiniItemFields,
}

// miniItemLabelsCmd 查询工作项字段中英文名
var miniItemLabelsCmd = &cobra.Command{
	Use:   "labels",
	Short: "获取轻协作工作项字段中英文名",
	RunE:  runMiniItemLabels,
}

// miniItemRelationCreateCmd 添加工作项关联关系
var miniItemRelationCreateCmd = &cobra.Command{
	Use:   "relation-create",
	Short: "添加轻协作工作项与其他对象的关联",
	RunE:  runMiniItemRelationCreate,
}

// miniItemLinkedStoriesCmd 查询工作项关联需求
var miniItemLinkedStoriesCmd = &cobra.Command{
	Use:   "linked-stories",
	Short: "获取轻协作工作项关联的需求",
	RunE:  runMiniItemLinkedStories,
}

// miniItemRelatedBugsCmd 查询工作项关联缺陷
var miniItemRelatedBugsCmd = &cobra.Command{
	Use:   "related-bugs",
	Short: "获取轻协作工作项关联的缺陷",
	RunE:  runMiniItemRelatedBugs,
}

// miniItemRelationRemoveCmd 解除工作项关联关系
var miniItemRelationRemoveCmd = &cobra.Command{
	Use:   "relation-remove",
	Short: "解除轻协作工作项与其他对象的关联",
	RunE:  runMiniItemRelationRemove,
}

// miniItemRemovedCmd 查询回收站内的工作项
var miniItemRemovedCmd = &cobra.Command{
	Use:   "removed",
	Short: "查询回收站内的轻协作工作项",
	RunE:  runMiniItemRemoved,
}

// init 注册 mini-item 命令树及其标志
func init() {
	registerMiniItemMainFlags()
	registerMiniItemCountFlags()
	registerMiniItemCategoryFlags()
	registerMiniItemChangeFlags()
	registerMiniItemRelationFlags()

	miniItemCmd.AddCommand(
		miniItemListCmd, miniItemShowCmd, miniItemCreateCmd, miniItemUpdateCmd, miniItemCountCmd,
		miniItemCategoryListCmd, miniItemCategoryCreateCmd, miniItemCategoryUpdateCmd, miniItemCategoryCountCmd,
		miniItemChangesCmd, miniItemChangesCountCmd, miniItemFieldsCmd, miniItemLabelsCmd,
		miniItemRelationCreateCmd, miniItemLinkedStoriesCmd, miniItemRelatedBugsCmd,
		miniItemRelationRemoveCmd, miniItemRemovedCmd,
	)
	rootCmd.AddCommand(miniItemCmd)
}

// registerMiniItemMainFlags 注册工作项列表、创建、更新与计数命令的标志
func registerMiniItemMainFlags() {
	miniItemListCmd.Flags().StringVar(&flagMiniItemID, "id", "", "按工作项 ID 筛选（支持多 ID）")
	miniItemListCmd.Flags().StringVar(&flagName, "name", "", "按标题模糊匹配")
	miniItemListCmd.Flags().StringVar(&flagMiniItemPriority, "priority", "", "按优先级筛选")
	miniItemListCmd.Flags().StringVar(&flagStatus, "status", "", "按状态筛选")
	miniItemListCmd.Flags().StringVar(&flagLabel, "label", "", "按标签筛选")
	miniItemListCmd.Flags().StringVar(&flagOwner, "owner", "", "按处理人筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemIsArchived, "is-archived", "", "按是否归档筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemCreator, "creator", "", "按创建人筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemBegin, "begin", "", "按预计开始时间筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemDue, "due", "", "按预计结束时间筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemCreated, "created", "", "按创建时间筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemModified, "modified", "", "按最后修改时间筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemCompleted, "completed", "", "按完成时间筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemProgressManual, "progress-manual", "", "按进度筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemCategoryID, "category-id", "", "按分组 ID 筛选")
	miniItemListCmd.Flags().StringVar(&flagParentID, "parent-id", "", "按父工作项筛选")
	miniItemListCmd.Flags().StringVar(&flagMiniItemChildrenID, "children-id", "", "按子工作项筛选")
	miniItemListCmd.Flags().StringVar(&flagDescription, "description", "", "按详细描述模糊匹配")
	miniItemListCmd.Flags().StringVar(&flagOrder, "order", "", "排序规则（如 \"created desc\"）")
	miniItemListCmd.Flags().StringVar(&flagFields, "fields", "", "自定义返回字段列表（逗号分隔）")
	miniItemListCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制（最大 200）")
	miniItemListCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	miniItemListCmd.Flags().StringArrayVar(&flagCustomField, "custom-field", nil, "自定义字段过滤（可重复，格式：key=value）")
	miniItemListCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	miniItemCreateCmd.Flags().StringVar(&flagName, "name", "", "工作项标题（必需）")
	miniItemCreateCmd.Flags().StringVar(&flagMiniItemPriority, "priority", "", "优先级")
	miniItemCreateCmd.Flags().StringVar(&flagOwner, "owner", "", "处理人")
	miniItemCreateCmd.Flags().StringVar(&flagMiniItemCreator, "creator", "", "创建人")
	miniItemCreateCmd.Flags().StringVar(&flagMiniItemIsArchived, "is-archived", "", "是否归档")
	miniItemCreateCmd.Flags().StringVar(&flagMiniItemBegin, "begin", "", "预计开始日期（格式：2006-01-02）")
	miniItemCreateCmd.Flags().StringVar(&flagMiniItemDue, "due", "", "预计结束日期（格式：2006-01-02）")
	miniItemCreateCmd.Flags().StringVar(&flagParentID, "parent-id", "", "父工作项 ID")
	miniItemCreateCmd.Flags().StringVar(&flagMiniItemCategoryID, "category-id", "", "分组 ID")
	miniItemCreateCmd.Flags().StringVar(&flagDescription, "description", "", "详细描述")
	miniItemCreateCmd.Flags().StringVar(&flagLabel, "label", "", "标签（多个以竖线分隔）")
	miniItemCreateCmd.Flags().StringArrayVar(&flagCustomField, "custom-field", nil, "自定义字段（可重复，格式：key=value）")

	miniItemUpdateCmd.Flags().StringVar(&flagName, "name", "", "新标题")
	miniItemUpdateCmd.Flags().StringVar(&flagMiniItemPriority, "priority", "", "新优先级")
	miniItemUpdateCmd.Flags().StringVar(&flagStatus, "status", "", "新状态")
	miniItemUpdateCmd.Flags().StringVar(&flagMiniItemProgressManual, "progress-manual", "", "新进度")
	miniItemUpdateCmd.Flags().StringVar(&flagOwner, "owner", "", "新处理人")
	miniItemUpdateCmd.Flags().StringVar(&flagMiniItemBegin, "begin", "", "新预计开始日期（格式：2006-01-02）")
	miniItemUpdateCmd.Flags().StringVar(&flagMiniItemDue, "due", "", "新预计结束日期（格式：2006-01-02）")
	miniItemUpdateCmd.Flags().StringVar(&flagMiniItemCategoryID, "category-id", "", "新分组 ID")
	miniItemUpdateCmd.Flags().StringVar(&flagDescription, "description", "", "新详细描述")
	miniItemUpdateCmd.Flags().StringVar(&flagLabel, "label", "", "新标签（多个以竖线分隔）")
	miniItemUpdateCmd.Flags().StringArrayVar(&flagCustomField, "custom-field", nil, "自定义字段（可重复，格式：key=value）")
}

// registerMiniItemCountFlags 注册工作项计数命令的标志
func registerMiniItemCountFlags() {
	miniItemCountCmd.Flags().StringVar(&flagMiniItemID, "id", "", "按工作项 ID 筛选（支持多 ID）")
	miniItemCountCmd.Flags().StringVar(&flagName, "name", "", "按标题模糊匹配")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemPriority, "priority", "", "按优先级筛选")
	miniItemCountCmd.Flags().StringVar(&flagStatus, "status", "", "按状态筛选")
	miniItemCountCmd.Flags().StringVar(&flagLabel, "label", "", "按标签筛选")
	miniItemCountCmd.Flags().StringVar(&flagOwner, "owner", "", "按处理人筛选")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemCreator, "creator", "", "按创建人筛选")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemBegin, "begin", "", "按预计开始时间筛选")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemDue, "due", "", "按预计结束时间筛选")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemCreated, "created", "", "按创建时间筛选")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemModified, "modified", "", "按最后修改时间筛选")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemCompleted, "completed", "", "按完成时间筛选")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemProgressManual, "progress-manual", "", "按进度筛选")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemCategoryID, "category-id", "", "按分组 ID 筛选")
	miniItemCountCmd.Flags().StringVar(&flagParentID, "parent-id", "", "按父工作项筛选")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemChildrenID, "children-id", "", "按子工作项筛选")
	miniItemCountCmd.Flags().StringVar(&flagDescription, "description", "", "按详细描述模糊匹配")
	miniItemCountCmd.Flags().StringVar(&flagMiniItemIsArchived, "is-archived", "", "按是否归档筛选")
	miniItemCountCmd.Flags().StringArrayVar(&flagCustomField, "custom-field", nil, "自定义字段过滤（可重复，格式：key=value）")
	miniItemCountCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
}

// registerMiniItemCategoryFlags 注册分组相关命令的标志
func registerMiniItemCategoryFlags() {
	miniItemCategoryListCmd.Flags().StringVar(&flagMiniItemID, "id", "", "按分组 ID 筛选（支持多 ID）")
	miniItemCategoryListCmd.Flags().StringVar(&flagName, "name", "", "按分组名称模糊匹配")
	miniItemCategoryListCmd.Flags().StringVar(&flagMiniItemCreated, "created", "", "按创建时间筛选")
	miniItemCategoryListCmd.Flags().StringVar(&flagMiniItemModified, "modified", "", "按最后修改时间筛选")
	miniItemCategoryListCmd.Flags().StringVar(&flagOrder, "order", "", "排序规则（如 \"created desc\"）")
	miniItemCategoryListCmd.Flags().StringVar(&flagFields, "fields", "", "自定义返回字段列表（逗号分隔）")
	miniItemCategoryListCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制（最大 200）")
	miniItemCategoryListCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	miniItemCategoryListCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	miniItemCategoryCreateCmd.Flags().StringVar(&flagName, "name", "", "分组名称（必需）")
	miniItemCategoryUpdateCmd.Flags().StringVar(&flagName, "name", "", "新分组名称")

	miniItemCategoryCountCmd.Flags().StringVar(&flagMiniItemID, "id", "", "按分组 ID 筛选（支持多 ID）")
	miniItemCategoryCountCmd.Flags().StringVar(&flagName, "name", "", "按分组名称模糊匹配")
	miniItemCategoryCountCmd.Flags().StringVar(&flagMiniItemCreated, "created", "", "按创建时间筛选")
	miniItemCategoryCountCmd.Flags().StringVar(&flagMiniItemModified, "modified", "", "按最后修改时间筛选")
	miniItemCategoryCountCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
}

// registerMiniItemChangeFlags 注册动态相关命令的标志
func registerMiniItemChangeFlags() {
	miniItemChangesCmd.Flags().StringVar(&flagMiniItemID, "id", "", "按动态 ID 筛选（支持多 ID）")
	miniItemChangesCmd.Flags().StringVar(&flagMiniItemMiniItemID, "mini-item-id", "", "按工作项 ID 筛选（支持多 ID）")
	miniItemChangesCmd.Flags().StringVar(&flagMiniItemCreator, "creator", "", "按创建人/操作人筛选")
	miniItemChangesCmd.Flags().StringVar(&flagMiniItemCreated, "created", "", "按创建时间/变更时间筛选")
	miniItemChangesCmd.Flags().StringVar(&flagMiniItemChangeType, "change-type", "", "变更类型（api|manual_update）")
	miniItemChangesCmd.Flags().StringVar(&flagMiniItemChangeSummary, "change-summary", "", "按变更描述筛选")
	miniItemChangesCmd.Flags().StringVar(&flagMiniItemComment, "comment", "", "按评论筛选")
	miniItemChangesCmd.Flags().StringVar(&flagMiniItemChangeField, "change-field", "", "指定变更字段")
	miniItemChangesCmd.Flags().StringVar(&flagMiniItemNeedParseChanges, "need-parse-changes", "", "是否返回 field_changes（默认 1）")
	miniItemChangesCmd.Flags().StringVar(&flagOrder, "order", "", "排序规则（如 \"created desc\"）")
	miniItemChangesCmd.Flags().StringVar(&flagFields, "fields", "", "自定义返回字段列表（逗号分隔）")
	miniItemChangesCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制（最大 100）")
	miniItemChangesCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	miniItemChangesCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	miniItemChangesCountCmd.Flags().StringVar(&flagMiniItemID, "id", "", "按动态 ID 筛选")
	miniItemChangesCountCmd.Flags().StringVar(&flagMiniItemMiniItemID, "mini-item-id", "", "按工作项 ID 筛选")
	miniItemChangesCountCmd.Flags().StringVar(&flagMiniItemCreator, "creator", "", "按创建人/操作人筛选")
	miniItemChangesCountCmd.Flags().StringVar(&flagMiniItemCreated, "created", "", "按创建时间/变更时间筛选")
	miniItemChangesCountCmd.Flags().StringVar(&flagMiniItemChangeSummary, "change-summary", "", "按变更描述筛选")
	miniItemChangesCountCmd.Flags().StringVar(&flagMiniItemComment, "comment", "", "按评论筛选")
	miniItemChangesCountCmd.Flags().StringVar(&flagMiniItemChanges, "changes", "", "按变更详细记录筛选")
	miniItemChangesCountCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
}

// registerMiniItemRelationFlags 注册字段配置、关联关系与回收站命令的标志
func registerMiniItemRelationFlags() {
	miniItemFieldsCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	miniItemRelationCreateCmd.Flags().StringVar(&flagMiniItemTargetType, "target-type", "", "目标对象类型（story|bug|mini_item，必需）")
	miniItemRelationCreateCmd.Flags().StringVar(&flagMiniItemSourceID, "source-id", "", "源对象 ID（必需）")
	miniItemRelationCreateCmd.Flags().StringVar(&flagMiniItemTargetID, "target-id", "", "目标对象 ID（必需）")

	miniItemLinkedStoriesCmd.Flags().StringVar(&flagMiniItemMiniItemID, "mini-item-id", "", "工作项 ID（必需）")
	miniItemRelatedBugsCmd.Flags().StringVar(&flagMiniItemMiniItemID, "mini-item-id", "", "工作项 ID（必需）")

	miniItemRelationRemoveCmd.Flags().StringVar(&flagMiniItemMiniItemID, "mini-item-id", "", "工作项 ID（必需）")
	miniItemRelationRemoveCmd.Flags().StringVar(&flagMiniItemTargetType, "target-type", "", "业务对象类型（必需）")
	miniItemRelationRemoveCmd.Flags().StringVar(&flagMiniItemTargetID, "target-id", "", "业务对象 ID（必需）")

	miniItemRemovedCmd.Flags().StringVar(&flagMiniItemID, "id", "", "按工作项 ID 筛选")
	miniItemRemovedCmd.Flags().StringVar(&flagMiniItemCreator, "creator", "", "按创建人筛选")
	miniItemRemovedCmd.Flags().StringVar(&flagMiniItemCreated, "created", "", "按创建时间筛选")
	miniItemRemovedCmd.Flags().StringVar(&flagMiniItemDeleted, "deleted", "", "按删除时间筛选")
	miniItemRemovedCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
	miniItemRemovedCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	miniItemRemovedCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)
}

// runMiniItemList 查询工作项列表
func runMiniItemList(cmd *cobra.Command, args []string) error {
	req := &model.ListMiniItemsRequest{
		WorkspaceID:    flagWorkspaceID,
		ID:             flagMiniItemID,
		Name:           flagName,
		Priority:       flagMiniItemPriority,
		Status:         flagStatus,
		Label:          flagLabel,
		Owner:          flagOwner,
		IsArchived:     flagMiniItemIsArchived,
		Creator:        flagMiniItemCreator,
		Begin:          flagMiniItemBegin,
		Due:            flagMiniItemDue,
		Created:        flagMiniItemCreated,
		Modified:       flagMiniItemModified,
		Completed:      flagMiniItemCompleted,
		ProgressManual: flagMiniItemProgressManual,
		CategoryID:     flagMiniItemCategoryID,
		ParentID:       flagParentID,
		ChildrenID:     flagMiniItemChildrenID,
		Description:    flagDescription,
		Limit:          flagLimit,
		Page:           flagPage,
		Order:          flagOrder,
		Fields:         flagFields,
		CustomFields:   parseCustomFields(flagCustomField),
	}
	items, err := listWithFilters[model.MiniItem](cmdContext(cmd), apiClient, "/mini_items", req.ToParams(), flagFilter, "MiniItem")
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, items, !flagPretty)
}

// runMiniItemShow 查看工作项详情
func runMiniItemShow(cmd *cobra.Command, args []string) error {
	item, err := apiClient.GetMiniItem(context.Background(), flagWorkspaceID, args[0])
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, item, !flagPretty)
}

// runMiniItemCreate 创建工作项
func runMiniItemCreate(cmd *cobra.Command, args []string) error {
	if flagName == "" {
		output.PrintError(os.Stderr, "missing_parameter", "--name is required", "Usage: tapd mini-item create --name <title>")
		os.Exit(output.ExitParamError)
	}
	description, err := readDescription()
	if err != nil {
		output.PrintError(os.Stderr, "file_error", err.Error(), "Check that the file path is correct and readable")
		os.Exit(output.ExitParamError)
	}
	req := &model.CreateMiniItemRequest{
		WorkspaceID:  flagWorkspaceID,
		Name:         flagName,
		Priority:     flagMiniItemPriority,
		Owner:        flagOwner,
		Creator:      flagMiniItemCreator,
		IsArchived:   flagMiniItemIsArchived,
		Begin:        flagMiniItemBegin,
		Due:          flagMiniItemDue,
		ParentID:     flagParentID,
		CategoryID:   flagMiniItemCategoryID,
		Description:  description,
		Label:        flagLabel,
		CustomFields: parseCustomFields(flagCustomField),
	}
	item, err := apiClient.CreateMiniItem(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return printSuccessResponse(item.ID, "", flagWorkspaceID)
}

// runMiniItemUpdate 更新工作项
func runMiniItemUpdate(cmd *cobra.Command, args []string) error {
	description, err := readDescription()
	if err != nil {
		output.PrintError(os.Stderr, "file_error", err.Error(), "Check that the file path is correct and readable")
		os.Exit(output.ExitParamError)
	}
	req := &model.UpdateMiniItemRequest{
		WorkspaceID:    flagWorkspaceID,
		ID:             args[0],
		Name:           flagName,
		Priority:       flagMiniItemPriority,
		Status:         flagStatus,
		ProgressManual: flagMiniItemProgressManual,
		Owner:          flagOwner,
		Begin:          flagMiniItemBegin,
		Due:            flagMiniItemDue,
		CategoryID:     flagMiniItemCategoryID,
		Description:    description,
		Label:          flagLabel,
		CustomFields:   parseCustomFields(flagCustomField),
	}
	item, err := apiClient.UpdateMiniItem(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return printSuccessResponse(item.ID, "", flagWorkspaceID)
}

// runMiniItemCount 查询工作项数量
func runMiniItemCount(cmd *cobra.Command, args []string) error {
	req := &model.CountMiniItemsRequest{
		WorkspaceID:    flagWorkspaceID,
		ID:             flagMiniItemID,
		Name:           flagName,
		Priority:       flagMiniItemPriority,
		Status:         flagStatus,
		Label:          flagLabel,
		Owner:          flagOwner,
		Creator:        flagMiniItemCreator,
		Begin:          flagMiniItemBegin,
		Due:            flagMiniItemDue,
		Created:        flagMiniItemCreated,
		Modified:       flagMiniItemModified,
		Completed:      flagMiniItemCompleted,
		ProgressManual: flagMiniItemProgressManual,
		CategoryID:     flagMiniItemCategoryID,
		ParentID:       flagParentID,
		ChildrenID:     flagMiniItemChildrenID,
		Description:    flagDescription,
		IsArchived:     flagMiniItemIsArchived,
		CustomFields:   parseCustomFields(flagCustomField),
	}
	count, err := countWithFilters(context.Background(), apiClient, "/mini_items/count", req.ToParams(), flagFilter)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}

// runMiniItemCategoryList 查询工作项分组列表
func runMiniItemCategoryList(cmd *cobra.Command, args []string) error {
	req := &model.ListMiniItemCategoriesRequest{
		WorkspaceID: flagWorkspaceID,
		ID:          flagMiniItemID,
		Name:        flagName,
		Created:     flagMiniItemCreated,
		Modified:    flagMiniItemModified,
		Limit:       flagLimit,
		Page:        flagPage,
		Order:       flagOrder,
		Fields:      flagFields,
	}
	items, err := listWithFilters[model.Category](cmdContext(cmd), apiClient, "/mini_item_categories", req.ToParams(), flagFilter, "Category")
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, items, !flagPretty)
}

// runMiniItemCategoryCreate 创建工作项分组
func runMiniItemCategoryCreate(cmd *cobra.Command, args []string) error {
	if flagName == "" {
		output.PrintError(os.Stderr, "missing_parameter", "--name is required", "Usage: tapd mini-item category-create --name <name>")
		os.Exit(output.ExitParamError)
	}
	req := &model.CreateMiniItemCategoryRequest{WorkspaceID: flagWorkspaceID, Name: flagName}
	item, err := apiClient.CreateMiniItemCategory(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return printSuccessResponse(item.ID, "", flagWorkspaceID)
}

// runMiniItemCategoryUpdate 更新工作项分组
func runMiniItemCategoryUpdate(cmd *cobra.Command, args []string) error {
	req := &model.UpdateMiniItemCategoryRequest{
		WorkspaceID: flagWorkspaceID,
		ID:          args[0],
		Name:        flagName,
	}
	item, err := apiClient.UpdateMiniItemCategory(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return printSuccessResponse(item.ID, "", flagWorkspaceID)
}

// runMiniItemCategoryCount 查询工作项分组数量
func runMiniItemCategoryCount(cmd *cobra.Command, args []string) error {
	req := &model.CountMiniItemCategoriesRequest{
		WorkspaceID: flagWorkspaceID,
		ID:          flagMiniItemID,
		Name:        flagName,
		Created:     flagMiniItemCreated,
		Modified:    flagMiniItemModified,
	}
	count, err := countWithFilters(context.Background(), apiClient, "/mini_item_categories/count", req.ToParams(), flagFilter)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}

// runMiniItemChanges 查询工作项动态列表
func runMiniItemChanges(cmd *cobra.Command, args []string) error {
	req := &model.GetMiniItemChangesRequest{
		WorkspaceID:      flagWorkspaceID,
		ID:               flagMiniItemID,
		MiniItemID:       flagMiniItemMiniItemID,
		Creator:          flagMiniItemCreator,
		Created:          flagMiniItemCreated,
		ChangeType:       flagMiniItemChangeType,
		ChangeSummary:    flagMiniItemChangeSummary,
		Comment:          flagMiniItemComment,
		ChangeField:      flagMiniItemChangeField,
		NeedParseChanges: flagMiniItemNeedParseChanges,
		Limit:            flagLimit,
		Page:             flagPage,
		Order:            flagOrder,
		Fields:           flagFields,
	}
	items, err := listWithFilters[model.WorkitemChange](cmdContext(cmd), apiClient, "/mini_item_changes", req.ToParams(), flagFilter, "WorkitemChange")
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, items, !flagPretty)
}

// runMiniItemChangesCount 查询工作项动态数量
func runMiniItemChangesCount(cmd *cobra.Command, args []string) error {
	req := &model.CountMiniItemChangesRequest{
		WorkspaceID:   flagWorkspaceID,
		ID:            flagMiniItemID,
		MiniItemID:    flagMiniItemMiniItemID,
		Creator:       flagMiniItemCreator,
		Created:       flagMiniItemCreated,
		ChangeSummary: flagMiniItemChangeSummary,
		Comment:       flagMiniItemComment,
		Changes:       flagMiniItemChanges,
	}
	count, err := countWithFilters(context.Background(), apiClient, "/mini_item_changes/count", req.ToParams(), flagFilter)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}

// runMiniItemFields 获取工作项自定义字段配置
func runMiniItemFields(cmd *cobra.Command, args []string) error {
	req := &model.WorkspaceIDRequest{WorkspaceID: flagWorkspaceID}
	items, err := listWithFilters[model.CustomFieldConfig](cmdContext(cmd), apiClient, "/mini_items/custom_fields_settings", req.ToParams(), flagFilter, "CustomFieldConfig")
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, items, !flagPretty)
}

// runMiniItemLabels 获取工作项字段中英文名
func runMiniItemLabels(cmd *cobra.Command, args []string) error {
	req := &model.WorkspaceIDRequest{WorkspaceID: flagWorkspaceID}
	labels, err := apiClient.GetMiniItemFieldsLabel(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, labels, !flagPretty)
}

// runMiniItemRelationCreate 添加工作项关联关系
func runMiniItemRelationCreate(cmd *cobra.Command, args []string) error {
	if flagMiniItemTargetType == "" || flagMiniItemSourceID == "" || flagMiniItemTargetID == "" {
		output.PrintError(os.Stderr, "missing_parameter",
			"--target-type, --source-id and --target-id are required",
			"Usage: tapd mini-item relation-create --target-type <story|bug|mini_item> --source-id <id> --target-id <id>")
		os.Exit(output.ExitParamError)
	}
	req := &model.CreateMiniItemRelationRequest{
		WorkspaceID: flagWorkspaceID,
		TargetType:  flagMiniItemTargetType,
		SourceID:    flagMiniItemSourceID,
		TargetID:    flagMiniItemTargetID,
	}
	ok, err := apiClient.CreateMiniItemRelation(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, map[string]bool{"success": ok}, !flagPretty)
}

// runMiniItemLinkedStories 获取工作项关联的需求
func runMiniItemLinkedStories(cmd *cobra.Command, args []string) error {
	if flagMiniItemMiniItemID == "" {
		output.PrintError(os.Stderr, "missing_parameter", "--mini-item-id is required",
			"Usage: tapd mini-item linked-stories --mini-item-id <id>")
		os.Exit(output.ExitParamError)
	}
	req := &model.GetMiniItemLinkedStoriesRequest{
		WorkspaceID: flagWorkspaceID,
		MiniItemID:  flagMiniItemMiniItemID,
	}
	items, err := apiClient.GetMiniItemLinkedStories(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, items, !flagPretty)
}

// runMiniItemRelatedBugs 获取工作项关联的缺陷
func runMiniItemRelatedBugs(cmd *cobra.Command, args []string) error {
	if flagMiniItemMiniItemID == "" {
		output.PrintError(os.Stderr, "missing_parameter", "--mini-item-id is required",
			"Usage: tapd mini-item related-bugs --mini-item-id <id>")
		os.Exit(output.ExitParamError)
	}
	req := &model.GetMiniItemRelatedBugsRequest{
		WorkspaceID: flagWorkspaceID,
		MiniItemID:  flagMiniItemMiniItemID,
	}
	items, err := apiClient.GetMiniItemRelatedBugs(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, items, !flagPretty)
}

// runMiniItemRelationRemove 解除工作项关联关系
func runMiniItemRelationRemove(cmd *cobra.Command, args []string) error {
	if flagMiniItemMiniItemID == "" || flagMiniItemTargetType == "" || flagMiniItemTargetID == "" {
		output.PrintError(os.Stderr, "missing_parameter",
			"--mini-item-id, --target-type and --target-id are required",
			"Usage: tapd mini-item relation-remove --mini-item-id <id> --target-type <type> --target-id <id>")
		os.Exit(output.ExitParamError)
	}
	req := &model.RemoveMiniItemRelationRequest{
		WorkspaceID: flagWorkspaceID,
		MiniItemID:  flagMiniItemMiniItemID,
		TargetType:  flagMiniItemTargetType,
		TargetID:    flagMiniItemTargetID,
	}
	ok, err := apiClient.RemoveMiniItemRelation(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, map[string]bool{"success": ok}, !flagPretty)
}

// runMiniItemRemoved 查询回收站内的工作项
func runMiniItemRemoved(cmd *cobra.Command, args []string) error {
	req := &model.GetRemovedMiniItemsRequest{
		WorkspaceID: flagWorkspaceID,
		ID:          flagMiniItemID,
		Creator:     flagMiniItemCreator,
		Created:     flagMiniItemCreated,
		Deleted:     flagMiniItemDeleted,
		Limit:       flagLimit,
		Page:        flagPage,
	}
	items, err := listWithFilters[model.RemovedMiniItem](cmdContext(cmd), apiClient, "/mini_items/get_removed_mini_items", req.ToParams(), flagFilter, "RemovedMiniItem")
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
	}
	return output.PrintJSON(os.Stdout, items, !flagPretty)
}
