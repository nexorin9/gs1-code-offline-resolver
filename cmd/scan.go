package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"gs1-code-offline-resolver/internal/loader"
	"gs1-code-offline-resolver/internal/parser"
)

// scanCmd represents the scan command
var scanCmd = &cobra.Command{
	Use:   "scan <code>",
	Short: "解析 GS1 码",
	Long: `解析单个或批量 GS1 码

支持单个码解析和批量文件输入。
输出格式包括 GTIN、批次号、有效期、序列号等字段。`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		scanFile, _ := cmd.Flags().GetString("file")

		gs1Parser := parser.NewGS1Parser()

		// 如果指定了文件，批量处理
		if scanFile != "" {
			return scanBatchFile(scanFile, gs1Parser)
		}

		// 否则处理单个码
		if len(args) < 1 {
			return fmt.Errorf("请提供要解析的 GS1 码，或使用 --file 指定文件")
		}
		code := args[0]
		result, err := gs1Parser.Parse(code)
		if err != nil {
			return fmt.Errorf("解析失败: %w", err)
		}

		// 检查是否需要 JSON 输出
		if jsonOutput {
			output, _ := json.MarshalIndent(map[string]interface{}{
				"raw_code":      result.RawCode,
				"gtin":          result.GTIN,
				"batch_number":  result.BatchNumber,
				"expiry_date":   formatDate(result.ExpiryDate),
				"serial_number": result.SerialNumber,
				"is_valid":      result.IsValid,
			}, "", "  ")
			fmt.Println(string(output))
		} else {
			// 文本输出
			fmt.Println("")
			fmt.Println("═══════════════════════════════════════════")
			fmt.Println("           GS1 码解析结果")
			fmt.Println("═══════════════════════════════════════════")
			fmt.Println("")
			fmt.Printf("  原始码:   %s\n", result.RawCode)
			fmt.Printf("  GTIN:     %s\n", result.GTIN)
			fmt.Printf("  批次号:   %s\n", result.BatchNumber)
			fmt.Printf("  有效期:   %s\n", formatDate(result.ExpiryDate))
			fmt.Printf("  序列号:   %s\n", result.SerialNumber)
			fmt.Printf("  有效性:   %s\n", boolToText(result.IsValid))
			fmt.Println("")
		}

		return nil
	},
}

var jsonOutput bool
var scanFile string

func NewScanCommand() *cobra.Command {
	scanCmd.Flags().BoolVarP(&jsonOutput, "json", "j", false, "JSON 输出格式")
	scanCmd.Flags().StringVarP(&scanFile, "file", "f", "", "从文件读取 GS1 码（每行一个）")
	return scanCmd
}

// scanBatchFile 批量解析文件中的 GS1 码
func scanBatchFile(filePath string, gs1Parser *parser.GS1Parser) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	var codes []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// 跳过空行和注释行
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		codes = append(codes, line)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	if len(codes) == 0 {
		return fmt.Errorf("文件中没有找到有效的 GS1 码")
	}

	fmt.Printf("批量解析: 共 %d 个码\n\n", len(codes))

	// 尝试加载为结构化数据（CSV/Excel），如果是则解析结构化数据
	csvLoader := loader.NewCSVLoader()
	if records, err := csvLoader.LoadScanRecordsCSV(filePath); err == nil && len(records) > 0 {
		fmt.Printf("检测到结构化扫码记录文件，共 %d 条记录\n\n", len(records))
		for i, rec := range records {
			result, err := gs1Parser.Parse(rec.Code)
			if err != nil {
				fmt.Printf("[%d/%d] %s -> 解析失败: %v\n", i+1, len(records), rec.Code, err)
				continue
			}
			fmt.Printf("[%d/%d] %s -> GTIN:%s 批次:%s 序列号:%s 有效期:%s 有效:%s\n",
				i+1, len(records), result.RawCode, result.GTIN, result.BatchNumber,
				result.SerialNumber, formatDate(result.ExpiryDate), boolToText(result.IsValid))
		}
		return nil
	}

	// 否则按纯文本逐行解析
	validCount := 0
	invalidCount := 0
	for i, code := range codes {
		result, err := gs1Parser.Parse(code)
		if err != nil {
			invalidCount++
			fmt.Printf("[%d/%d] %s -> 解析失败: %v\n", i+1, len(codes), code, err)
			continue
		}
		validCount++
		if jsonOutput {
			output, _ := json.MarshalIndent(map[string]interface{}{
				"index":         i + 1,
				"raw_code":      result.RawCode,
				"gtin":          result.GTIN,
				"batch_number":  result.BatchNumber,
				"expiry_date":   formatDate(result.ExpiryDate),
				"serial_number": result.SerialNumber,
				"is_valid":      result.IsValid,
			}, "", "  ")
			fmt.Println(string(output))
		} else {
			fmt.Printf("[%d/%d] %s -> GTIN:%s 批次:%s 序列号:%s 有效期:%s 有效:%s\n",
				i+1, len(codes), result.RawCode, result.GTIN, result.BatchNumber,
				result.SerialNumber, formatDate(result.ExpiryDate), boolToText(result.IsValid))
		}
	}

	fmt.Printf("\n汇总: 有效 %d, 无效 %d\n", validCount, invalidCount)
	return nil
}

// boolToText 布尔值转文本
func boolToText(b bool) string {
	if b {
		return "有效"
	}
	return "无效"
}

// formatDate 格式化日期
func formatDate(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02")
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
