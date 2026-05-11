package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	version   = "0.1.0"
	buildDate = "2026-05-11"
	gitCommit = "dev"
)

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本信息",
	Long:  `显示版本信息和构建信息`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("")
		fmt.Println("═══════════════════════════════════════════")
		fmt.Println("   GS1 耗材追溯码离线解析与实物对账工具")
		fmt.Println("═══════════════════════════════════════════")
		fmt.Println("")
		fmt.Printf("  版本:     %s\n", version)
		fmt.Printf("  构建日期: %s\n", buildDate)
		fmt.Printf("  Git:      %s\n", gitCommit)
		fmt.Println("")
		fmt.Println("  Go 实现 - 高性能离线运行")
		fmt.Println("")
	},
}

func NewVersionCommand() *cobra.Command {
	return versionCmd
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
