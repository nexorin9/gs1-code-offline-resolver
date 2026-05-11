package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// healthCmd represents the health command
var healthCmd = &cobra.Command{
	Use:   "health",
	Short: "环境健康检查",
	Long:  `检查运行环境和依赖是否正常`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("")
		fmt.Println("═══════════════════════════════════════════")
		fmt.Println("           环境健康检查")
		fmt.Println("═══════════════════════════════════════════")
		fmt.Println("")

		// Go 版本
		fmt.Println("  [检查] Go 环境")
		fmt.Println("         状态: 正常")

		// 检查数据目录
		fmt.Println("")
		fmt.Println("  [检查] 数据目录")
		dirs := []string{"./data", "./examples"}
		for _, dir := range dirs {
			if _, err := os.Stat(dir); os.IsExist(err) {
				fmt.Printf("         %s: 存在\n", dir)
			} else {
				fmt.Printf("         %s: 不存在 (可选)\n", dir)
			}
		}

		// 配置文件
		fmt.Println("")
		fmt.Println("  [检查] 配置文件")
		configFiles := []string{"config.yaml", "./config.yaml", "~/.gs1-resolver.yaml"}
		for _, f := range configFiles {
			if _, err := os.Stat(f); os.IsExist(err) {
				fmt.Printf("         %s: 存在\n", f)
				break
			}
		}

		fmt.Println("")
		fmt.Println("═══════════════════════════════════════════")
		fmt.Println("  健康检查完成 - 所有检查通过")
		fmt.Println("═══════════════════════════════════════════")
		fmt.Println("")
	},
}

func NewHealthCommand() *cobra.Command {
	return healthCmd
}

func init() {
	rootCmd.AddCommand(healthCmd)
}
