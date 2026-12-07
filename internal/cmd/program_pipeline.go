// Package cmd 中的 program_pipeline.go 实现了项目集与流水线关联关系命令
package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/studyzy/tapd-ai-cli/internal/output"
	"github.com/studyzy/tapd-sdk-go/model"
)

var (
	// flagProgramAction 项目集关联动作（bind/unbind）
	flagProgramAction string
	// flagProgramEntityType 项目集关联的业务对象类型（story/bug）
	flagProgramEntityType string
	// flagProgramEntityIDs 项目集关联的业务对象 ID（逗号分隔）
	flagProgramEntityIDs string
	// flagProgramRelateIDs 项目集授权范围项目 ID（逗号分隔）
	flagProgramRelateIDs string
	// flagProgramAuth 项目集授权范围
	flagProgramAuth string
	// flagThirdRelationSourceType 流水线资源类型
	flagThirdRelationSourceType string
	// flagThirdRelationSourceProjectID 流水线 ID
	flagThirdRelationSourceProjectID string
	// flagThirdRelationSourceID 流水线构建记录 ID
	flagThirdRelationSourceID string
	// flagThirdRelationTapdID TAPD 业务对象 ID
	flagThirdRelationTapdID string
	// flagThirdRelationTapdType TAPD 业务对象类型
	flagThirdRelationTapdType string
	// flagThirdRelationOperator 操作人英文名
	flagThirdRelationOperator string
	// flagThirdRelationID 关联关系 ID
	flagThirdRelationID string
)

// programCmd 是项目集父命令
var programCmd = &cobra.Command{
	Use:   "program",
	Short: "项目集管理",
}

// programBindEntitiesCmd 批量关联/取消关联业务对象
var programBindEntitiesCmd = &cobra.Command{
	Use:   "bind-entities",
	Short: "项目集批量关联/取消关联业务对象",
	RunE:  runProgramBindEntities,
}

// programRelateWorkspaceCmd 批量关联/取消关联授权范围项目
var programRelateWorkspaceCmd = &cobra.Command{
	Use:   "relate-workspace",
	Short: "项目集批量关联/取消关联项目",
	RunE:  runProgramRelateWorkspace,
}

// thirdRelationCmd 是流水线关联关系父命令
var thirdRelationCmd = &cobra.Command{
	Use:   "third-relation",
	Short: "流水线构建记录关联关系",
}

// thirdRelationAddCmd 创建关联关系
var thirdRelationAddCmd = &cobra.Command{
	Use:   "add",
	Short: "创建 TAPD 业务对象与流水线构建记录的关联",
	RunE:  runThirdRelationAdd,
}

// thirdRelationListCmd 查询关联关系
var thirdRelationListCmd = &cobra.Command{
	Use:   "list",
	Short: "查询 TAPD 业务对象与构建记录的关联关系",
	RunE:  runThirdRelationList,
}

// thirdRelationDeleteCmd 解除关联关系
var thirdRelationDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "解除构建记录与业务对象的关联",
	RunE:  runThirdRelationDelete,
}

func init() {
	programBindEntitiesCmd.Flags().StringVar(&flagProgramAction, "action", "", "关联动作（bind|unbind，必需）")
	programBindEntitiesCmd.Flags().StringVar(&flagProgramEntityType, "entity-type", "", "业务对象类型（story|bug，必需）")
	programBindEntitiesCmd.Flags().StringVar(&flagProgramEntityIDs, "entity-ids", "", "业务对象 ID（多个以逗号分隔，必需）")

	programRelateWorkspaceCmd.Flags().StringVar(&flagProgramAction, "action", "", "关联动作（bind|unbind，必需）")
	programRelateWorkspaceCmd.Flags().StringVar(&flagProgramRelateIDs, "relate-workspace-ids", "", "项目 ID（多个以逗号分隔，必需）")
	programRelateWorkspaceCmd.Flags().StringVar(&flagProgramAuth, "auth", "", "项目授权（unbind 时不生效）")

	programCmd.AddCommand(programBindEntitiesCmd, programRelateWorkspaceCmd)
	rootCmd.AddCommand(programCmd)

	thirdRelationAddCmd.Flags().StringVar(&flagThirdRelationSourceType, "source-type", "build", "资源类型（目前可选值：build）")
	thirdRelationAddCmd.Flags().StringVar(&flagThirdRelationSourceProjectID, "source-project-id", "", "流水线 ID（必需）")
	thirdRelationAddCmd.Flags().StringVar(&flagThirdRelationSourceID, "source-id", "", "流水线构建记录 ID（必需）")
	thirdRelationAddCmd.Flags().StringVar(&flagThirdRelationTapdID, "tapd-id", "", "TAPD 业务对象 ID（必需）")
	thirdRelationAddCmd.Flags().StringVar(&flagThirdRelationTapdType, "tapd-type", "", "TAPD 业务对象类型（task|story|bug，必需）")
	thirdRelationAddCmd.Flags().StringVar(&flagThirdRelationOperator, "operator", "", "操作人（英文名，必需）")

	thirdRelationListCmd.Flags().StringVar(&flagThirdRelationSourceType, "source-type", "build", "资源类型（目前可选值：build）")
	thirdRelationListCmd.Flags().StringVar(&flagThirdRelationTapdID, "tapd-id", "", "TAPD 对象 ID（必需）")
	thirdRelationListCmd.Flags().StringVar(&flagThirdRelationTapdType, "tapd-type", "", "TAPD 对象类型（story|task|bug，必需）")

	thirdRelationDeleteCmd.Flags().StringVar(&flagThirdRelationID, "id", "", "关联关系 ID（必需）")
	thirdRelationDeleteCmd.Flags().StringVar(&flagThirdRelationOperator, "operator", "", "操作人（英文名，必需）")

	thirdRelationCmd.AddCommand(thirdRelationAddCmd, thirdRelationListCmd, thirdRelationDeleteCmd)
	rootCmd.AddCommand(thirdRelationCmd)
}

// requireProgramPipelineFlag 校验必填 flag，缺失时输出错误并退出
func requireProgramPipelineFlag(value, name, usage string) {
	if value != "" {
		return
	}
	output.PrintError(os.Stderr, "missing_parameter", "--"+name+" is required", usage)
	os.Exit(output.ExitParamError)
}

// printProgramPipelineError 输出 API 错误并退出
func printProgramPipelineError(err error) {
	output.PrintError(os.Stderr, "api_error", err.Error(), "")
	os.Exit(output.ExitAPIError)
}

func runProgramBindEntities(cmd *cobra.Command, args []string) error {
	requireProgramPipelineFlag(flagProgramAction, "action", "Usage: tapd program bind-entities --action <bind|unbind> --entity-type <story|bug> --entity-ids <ids>")
	requireProgramPipelineFlag(flagProgramEntityType, "entity-type", "Usage: tapd program bind-entities --action <bind|unbind> --entity-type <story|bug> --entity-ids <ids>")
	requireProgramPipelineFlag(flagProgramEntityIDs, "entity-ids", "Usage: tapd program bind-entities --action <bind|unbind> --entity-type <story|bug> --entity-ids <ids>")
	req := &model.BindEntitiesRequest{
		WorkspaceID: flagWorkspaceID,
		Action:      flagProgramAction,
		EntityType:  flagProgramEntityType,
		EntityIDs:   flagProgramEntityIDs,
	}
	if err := apiClient.BindProgramEntities(context.Background(), req); err != nil {
		printProgramPipelineError(err)
		return nil
	}
	return output.PrintJSON(os.Stdout, map[string]bool{"success": true}, !flagPretty)
}

func runProgramRelateWorkspace(cmd *cobra.Command, args []string) error {
	requireProgramPipelineFlag(flagProgramAction, "action", "Usage: tapd program relate-workspace --action <bind|unbind> --relate-workspace-ids <ids>")
	requireProgramPipelineFlag(flagProgramRelateIDs, "relate-workspace-ids", "Usage: tapd program relate-workspace --action <bind|unbind> --relate-workspace-ids <ids>")
	req := &model.RelateWorkspaceRequest{
		WorkspaceID:        flagWorkspaceID,
		Action:             flagProgramAction,
		RelateWorkspaceIDs: flagProgramRelateIDs,
		Auth:               flagProgramAuth,
	}
	if err := apiClient.RelateProgramWorkspace(context.Background(), req); err != nil {
		printProgramPipelineError(err)
		return nil
	}
	return output.PrintJSON(os.Stdout, map[string]bool{"success": true}, !flagPretty)
}

func runThirdRelationAdd(cmd *cobra.Command, args []string) error {
	for _, f := range []struct{ value, name string }{
		{flagThirdRelationSourceProjectID, "source-project-id"},
		{flagThirdRelationSourceID, "source-id"},
		{flagThirdRelationTapdID, "tapd-id"},
		{flagThirdRelationTapdType, "tapd-type"},
		{flagThirdRelationOperator, "operator"},
	} {
		requireProgramPipelineFlag(f.value, f.name, "Usage: tapd third-relation add --source-project-id <id> --source-id <id> --tapd-id <id> --tapd-type <story|task|bug> --operator <user>")
	}
	req := &model.AddThirdRelationRequest{
		SourceType:      flagThirdRelationSourceType,
		SourceProjectID: flagThirdRelationSourceProjectID,
		SourceID:        flagThirdRelationSourceID,
		WorkspaceID:     flagWorkspaceID,
		TapdID:          flagThirdRelationTapdID,
		TapdType:        flagThirdRelationTapdType,
		Operator:        flagThirdRelationOperator,
	}
	relation, err := apiClient.AddThirdRelation(context.Background(), req)
	if err != nil {
		printProgramPipelineError(err)
		return nil
	}
	return output.PrintJSON(os.Stdout, relation, !flagPretty)
}

func runThirdRelationList(cmd *cobra.Command, args []string) error {
	requireProgramPipelineFlag(flagThirdRelationTapdID, "tapd-id", "Usage: tapd third-relation list --tapd-id <id> --tapd-type <story|task|bug>")
	requireProgramPipelineFlag(flagThirdRelationTapdType, "tapd-type", "Usage: tapd third-relation list --tapd-id <id> --tapd-type <story|task|bug>")
	req := &model.GetThirdRelationsRequest{
		SourceType:  flagThirdRelationSourceType,
		WorkspaceID: flagWorkspaceID,
		TapdID:      flagThirdRelationTapdID,
		TapdType:    flagThirdRelationTapdType,
	}
	relations, err := apiClient.GetThirdRelations(cmdContext(cmd), req)
	if err != nil {
		printProgramPipelineError(err)
		return nil
	}
	return output.PrintJSON(os.Stdout, relations, !flagPretty)
}

func runThirdRelationDelete(cmd *cobra.Command, args []string) error {
	requireProgramPipelineFlag(flagThirdRelationID, "id", "Usage: tapd third-relation delete --id <id> --operator <user>")
	requireProgramPipelineFlag(flagThirdRelationOperator, "operator", "Usage: tapd third-relation delete --id <id> --operator <user>")
	req := &model.DeleteThirdRelationRequest{
		ID:       flagThirdRelationID,
		Operator: flagThirdRelationOperator,
	}
	ok, err := apiClient.DeleteThirdRelation(context.Background(), req)
	if err != nil {
		printProgramPipelineError(err)
		return nil
	}
	return output.PrintJSON(os.Stdout, map[string]bool{"success": ok}, !flagPretty)
}
