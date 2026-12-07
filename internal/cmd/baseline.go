// Package cmd 中的 baseline.go 实现了基线管理命令
package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/studyzy/tapd-ai-cli/internal/output"
	"github.com/studyzy/tapd-sdk-go/model"
)

var (
	flagVersionID               string
	flagBaselineOwner           string
	flagBaselineCompleted       string
	flagBaselineDue             string
	flagBaselineUpdateVersionID string
)

// baselineCmd 是基线管理父命令
var baselineCmd = &cobra.Command{
	Use:   "baseline",
	Short: "基线管理",
}

var baselineListCmd = &cobra.Command{
	Use:   "list",
	Short: "查询基线列表",
	RunE:  runBaselineList,
}

var baselineCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建基线",
	RunE:  runBaselineCreate,
}

var baselineUpdateCmd = &cobra.Command{
	Use:   "update <baseline_id>",
	Short: "更新基线",
	Args:  cobra.ExactArgs(1),
	RunE:  runBaselineUpdate,
}

var baselineCountCmd = &cobra.Command{
	Use:   "count",
	Short: "查询基线数量",
	RunE:  runBaselineCount,
}

func init() {
	baselineListCmd.Flags().StringVar(&flagName, "name", "", "按名称筛选")
	baselineListCmd.Flags().IntVar(&flagLimit, "limit", 30, "返回数量限制")
	baselineListCmd.Flags().IntVar(&flagPage, "page", 1, "页码")
	baselineListCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	baselineCreateCmd.Flags().StringVar(&flagName, "name", "", "基线名称")
	baselineCreateCmd.Flags().StringVar(&flagVersionID, "version-id", "", "关联版本 ID")
	baselineCreateCmd.Flags().StringVar(&flagDescription, "description", "", "基线描述")
	baselineCreateCmd.Flags().StringVar(&flagBaselineOwner, "owner", "", "处理人")
	baselineCreateCmd.Flags().StringVar(&flagBaselineCompleted, "completed", "", "状态（0 未完成 / 1 完成）")
	baselineCreateCmd.Flags().StringVar(&flagBaselineDue, "due", "", "预计结束日期")

	baselineUpdateCmd.Flags().StringVar(&flagName, "name", "", "新名称")
	baselineUpdateCmd.Flags().StringVar(&flagBaselineUpdateVersionID, "version-id", "", "新关联版本 ID")
	baselineUpdateCmd.Flags().StringVar(&flagDescription, "description", "", "新描述")
	baselineUpdateCmd.Flags().StringVar(&flagBaselineOwner, "owner", "", "新处理人")
	baselineUpdateCmd.Flags().StringVar(&flagBaselineCompleted, "completed", "", "新状态（0 未完成 / 1 完成）")
	baselineUpdateCmd.Flags().StringVar(&flagBaselineDue, "due", "", "新预计结束日期")

	baselineCountCmd.Flags().StringArrayVar(&flagFilter, "filter", nil, filterFlagDesc)

	baselineCmd.AddCommand(baselineListCmd, baselineCreateCmd, baselineUpdateCmd, baselineCountCmd)
	rootCmd.AddCommand(baselineCmd)
}

func runBaselineList(cmd *cobra.Command, args []string) error {
	req := &model.GetBaselinesRequest{
		WorkspaceID: flagWorkspaceID,
		Name:        flagName,
		Limit:       flagLimit,
		Page:        flagPage,
	}
	baselines, err := listWithFilters[model.Baseline](cmdContext(cmd), apiClient, "/baselines", req.ToParams(), flagFilter, "Baseline")
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	total, _ := countWithFilters(cmdContext(cmd), apiClient, "/baselines/count", req.ToParams(), flagFilter)
	resp := &model.ListResponse{
		Items:   baselines,
		Total:   total,
		Page:    flagPage,
		Limit:   flagLimit,
		HasMore: total > flagPage*flagLimit,
	}
	return output.PrintJSON(os.Stdout, resp, !flagPretty)
}

func runBaselineCreate(cmd *cobra.Command, args []string) error {
	req := &model.CreateBaselineRequest{
		WorkspaceID: flagWorkspaceID,
		Name:        flagName,
		VersionID:   flagVersionID,
		Description: flagDescription,
		Owner:       flagBaselineOwner,
		Completed:   flagBaselineCompleted,
		Due:         flagBaselineDue,
	}
	baseline, err := apiClient.CreateBaseline(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	return printSuccessResponse(baseline.ID, "", baseline.WorkspaceID)
}

func runBaselineUpdate(cmd *cobra.Command, args []string) error {
	req := &model.UpdateBaselineRequest{
		WorkspaceID: flagWorkspaceID,
		ID:          args[0],
		Name:        flagName,
		VersionID:   flagBaselineUpdateVersionID,
		Description: flagDescription,
		Owner:       flagBaselineOwner,
		Completed:   flagBaselineCompleted,
		Due:         flagBaselineDue,
	}
	baseline, err := apiClient.UpdateBaseline(context.Background(), req)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	return printSuccessResponse(baseline.ID, "", baseline.WorkspaceID)
}

func runBaselineCount(cmd *cobra.Command, args []string) error {
	req := &model.CountBaselinesRequest{
		WorkspaceID: flagWorkspaceID,
	}
	count, err := countWithFilters(context.Background(), apiClient, "/baselines/count", req.ToParams(), flagFilter)
	if err != nil {
		output.PrintError(os.Stderr, "api_error", err.Error(), "")
		os.Exit(output.ExitAPIError)
		return nil
	}
	return output.PrintJSON(os.Stdout, &model.CountResponse{Count: count}, !flagPretty)
}
