package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"gs1-code-offline-resolver/internal/loader"
	"gs1-code-offline-resolver/internal/mapper"
	"gs1-code-offline-resolver/internal/matcher"
	"gs1-code-offline-resolver/internal/parser"
)

// matchCmd represents the match command
var matchCmd = &cobra.Command{
	Use:   "match",
	Short: "扫码记录与库存匹配对账",
	Long: `扫码记录与库存匹配对账

读取扫码记录文件和库存台账文件，进行匹配对账，输出差异报告。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 获取参数
		scanFile, _ := cmd.Flags().GetString("scan")
		inventoryFile, _ := cmd.Flags().GetString("inventory")
		mappingFile, _ := cmd.Flags().GetString("mapping")
		deltaThreshold, _ := cmd.Flags().GetInt("delta-threshold")
		outputFile, _ := cmd.Flags().GetString("output")
		jsonOutput, _ := cmd.Flags().GetBool("json")

		if scanFile == "" || inventoryFile == "" {
			return fmt.Errorf("缺少必要参数: --scan 和 --inventory 必须指定")
		}

		fmt.Printf("执行对账...\n")
		fmt.Printf("  扫码记录: %s\n", scanFile)
		fmt.Printf("  库存台账: %s\n", inventoryFile)
		fmt.Printf("  映射表:   %s\n", mappingFile)
		fmt.Printf("  差异阈值: %d\n", deltaThreshold)

		// 加载扫码记录
		var scanRecords []loader.ScanRecord
		var err error

		csvLoader := loader.NewCSVLoader()
		scanRecords, err = csvLoader.LoadScanRecordsCSV(scanFile)
		if err != nil {
			// 尝试 Excel
			excelLoader := loader.NewExcelLoader()
			scanRecords, err = excelLoader.LoadScanRecords(scanFile)
			if err != nil {
				return fmt.Errorf("加载扫码记录失败: %w", err)
			}
		}

		fmt.Printf("  已加载扫码记录: %d 条\n", len(scanRecords))

		// 加载库存台账
		var inventory []loader.InventoryItem
		inventory, err = csvLoader.LoadInventoryCSV(inventoryFile)
		if err != nil {
			// 尝试 Excel
			excelLoader := loader.NewExcelLoader()
			inventory, err = excelLoader.LoadInventory(inventoryFile)
			if err != nil {
				return fmt.Errorf("加载库存台账失败: %w", err)
			}
		}

		fmt.Printf("  已加载库存台账: %d 条\n", len(inventory))

		// 加载映射表（可选）
		var mapping *mapper.MappingTable
		if mappingFile != "" {
			mapping, err = mapper.LoadMappingTable(mappingFile)
			if err != nil {
				fmt.Printf("  警告: 加载映射表失败: %v\n", err)
			} else {
				fmt.Printf("  已加载映射表: %d 条\n", mapping.Size())
			}
		}

		// 解析扫码记录中的 GS1 码，构建解析后的扫码记录列表
		gs1Parser := parser.NewGS1Parser()

		var parsedScans []matcher.ParsedScan
		for _, scan := range scanRecords {
			result, err := gs1Parser.Parse(scan.Code)
			if err == nil {
				parsedScans = append(parsedScans, matcher.ParsedScan{
					Code:     scan.Code,
					Location: scan.Location,
					GTIN:     result.GTIN,
					Batch:    result.BatchNumber,
				})
			}
		}

		// 使用解析后的 GTIN 和批次进行匹配
		m := matcher.NewMatcherWithThreshold(deltaThreshold)
		results := m.MatchWithParsed(parsedScans, inventory, mapping)

		// 统计结果
		matched := 0
		missing := 0
		batchMismatch := 0
		qtyMismatch := 0

		for _, r := range results {
			switch r.Status {
			case matcher.StatusMatched:
				matched++
			case matcher.StatusMissing:
				missing++
			case matcher.StatusBatchMismatch:
				batchMismatch++
			case matcher.StatusQtyMismatch:
				qtyMismatch++
			}
		}

		fmt.Printf("\n对账结果:\n")
		fmt.Printf("  总记录数:   %d\n", len(results))
		fmt.Printf("  匹配:       %d\n", matched)
		fmt.Printf("  缺失:       %d\n", missing)
		fmt.Printf("  批次不匹配: %d\n", batchMismatch)
		fmt.Printf("  数量差异:   %d\n", qtyMismatch)

		// 输出结果
		if jsonOutput {
			// JSON 输出
			type MatchResultJSON struct {
				TotalRecords  int `json:"total_records"`
				Matched       int `json:"matched"`
				Missing       int `json:"missing"`
				BatchMismatch int `json:"batch_mismatch"`
				QtyMismatch   int `json:"qty_mismatch"`
				Details       []struct {
					Code        string `json:"code"`
					GTIN        string `json:"gtin"`
					Batch       string `json:"batch"`
					Location    string `json:"location"`
					Status      string `json:"status"`
					ExpectedQty int    `json:"expected_qty"`
					ActualQty   int    `json:"actual_qty"`
					Delta       int    `json:"delta"`
				} `json:"details"`
			}

			resultJSON := MatchResultJSON{
				TotalRecords:  len(results),
				Matched:       matched,
				Missing:       missing,
				BatchMismatch: batchMismatch,
				QtyMismatch:   qtyMismatch,
			}

			for _, r := range results {
				var code, gtin, batch, location string
				if r.ScanRecord != nil {
					code = r.ScanRecord.Code
					location = r.ScanRecord.Location
				}
				if r.MatchedInventory != nil {
					gtin = r.MatchedInventory.GTIN
					batch = r.MatchedInventory.BatchNumber
				}

				detail := struct {
					Code        string `json:"code"`
					GTIN        string `json:"gtin"`
					Batch       string `json:"batch"`
					Location    string `json:"location"`
					Status      string `json:"status"`
					ExpectedQty int    `json:"expected_qty"`
					ActualQty   int    `json:"actual_qty"`
					Delta       int    `json:"delta"`
				}{
					Code:        code,
					GTIN:        gtin,
					Batch:       batch,
					Location:    location,
					Status:      string(r.Status),
					ExpectedQty: r.ExpectedQty,
					ActualQty:   r.ActualQty,
					Delta:       r.Delta,
				}
				resultJSON.Details = append(resultJSON.Details, detail)
			}

			data, _ := json.MarshalIndent(resultJSON, "", "  ")
			if outputFile != "" {
				os.WriteFile(outputFile, data, 0644)
				fmt.Printf("\n结果已保存到: %s\n", outputFile)
			} else {
				fmt.Println(string(data))
			}
		} else {
			// 文本输出到控制台
			if outputFile != "" {
				var content string
				content += "═══════════════════════════════════════════\n"
				content += "           GS1 码对账报告\n"
				content += "═══════════════════════════════════════════\n"
				content += fmt.Sprintf("\n对账时间: %s\n", "2026-05-11")
				content += fmt.Sprintf("扫码记录: %s\n", scanFile)
				content += fmt.Sprintf("库存台账: %s\n", inventoryFile)
				content += "\n汇总:\n"
				content += fmt.Sprintf("  总记录数: %d\n", len(results))
				content += fmt.Sprintf("  匹配: %d\n", matched)
				content += fmt.Sprintf("  缺失: %d\n", missing)
				content += fmt.Sprintf("  批次不匹配: %d\n", batchMismatch)
				content += fmt.Sprintf("  数量差异: %d\n", qtyMismatch)

				if missing > 0 || batchMismatch > 0 || qtyMismatch > 0 {
					content += "\n差异明细:\n"
					for i, r := range results {
						if r.Status != matcher.StatusMatched {
							code := ""
							if r.ScanRecord != nil {
								code = r.ScanRecord.Code
							}
							content += fmt.Sprintf("  [%d] %s | %s | 期望:%d 实际:%d | 差异:%d\n",
								i+1, code, r.Status, r.ExpectedQty, r.ActualQty, r.Delta)
						}
					}
				}

				content += "\n═══════════════════════════════════════════\n"
				os.WriteFile(outputFile, []byte(content), 0644)
				fmt.Printf("\n报告已保存到: %s\n", outputFile)
			} else {
				fmt.Println("")
				fmt.Println("═══════════════════════════════════════════")
				fmt.Println("           GS1 码对账报告")
				fmt.Println("═══════════════════════════════════════════")
				fmt.Println("")
				fmt.Println("汇总:")
				fmt.Printf("  总记录数:   %d\n", len(results))
				fmt.Printf("  匹配:       %d\n", matched)
				fmt.Printf("  缺失:       %d\n", missing)
				fmt.Printf("  批次不匹配: %d\n", batchMismatch)
				fmt.Printf("  数量差异:   %d\n", qtyMismatch)

				if missing > 0 || batchMismatch > 0 || qtyMismatch > 0 {
					fmt.Println("")
					fmt.Println("差异明细:")
					for i, r := range results {
						if r.Status != matcher.StatusMatched {
							code := ""
							if r.ScanRecord != nil {
								code = r.ScanRecord.Code
							}
							fmt.Printf("  [%d] %s | %s | 期望:%d 实际:%d | 差异:%d\n",
								i+1, code, r.Status, r.ExpectedQty, r.ActualQty, r.Delta)
						}
					}
				}

				fmt.Println("")
				fmt.Println("═══════════════════════════════════════════")
			}
		}

		return nil
	},
}

func NewMatchCommand() *cobra.Command {
	matchCmd.Flags().StringP("scan", "s", "", "扫码记录文件路径 (CSV/Excel)")
	matchCmd.Flags().StringP("inventory", "i", "", "库存台账文件路径 (CSV/Excel)")
	matchCmd.Flags().StringP("mapping", "m", "", "物资编码映射表文件路径 (CSV)")
	matchCmd.Flags().IntP("delta-threshold", "d", 0, "差异阈值")
	matchCmd.Flags().BoolVarP(&jsonOutput, "json", "j", false, "JSON 输出格式")

	return matchCmd
}

func init() {
	rootCmd.AddCommand(matchCmd)
}
