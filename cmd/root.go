package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	verbose    bool
	configFile string
	outputFile string
)

// rootCmd 是根命令
var rootCmd = &cobra.Command{
	Use:   "gs1-code-offline-resolver",
	Short: "GS1 耗材追溯码离线解析与实物对账工具",
	Long: `GS1 耗材追溯码离线解析与实物对账工具

在无网络病区或耗材仓库场景，通过扫描耗材追溯码（GS1）解析院内流通环节，
与实物库存对账。纯规则引擎处理解析逻辑，可离线运行，输出核对报告供信息科审计。`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if verbose {
			fmt.Println("Verbose mode enabled")
		}
	},
}

// NewRootCommand 创建根命令
func NewRootCommand() *cobra.Command {
	// 全局 flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "详细输出模式")
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "", "配置文件路径")
	rootCmd.PersistentFlags().StringVarP(&outputFile, "output", "o", "", "输出文件路径")

	return rootCmd
}

// Execute 执行根命令
func Execute() int {
	rootCmd := NewRootCommand()

	// 添加子命令
	rootCmd.AddCommand(NewScanCommand())
	rootCmd.AddCommand(NewMatchCommand())
	rootCmd.AddCommand(NewReportCommand())
	rootCmd.AddCommand(NewVersionCommand())
	rootCmd.AddCommand(NewHealthCommand())

	// 执行命令
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	return 0
}
