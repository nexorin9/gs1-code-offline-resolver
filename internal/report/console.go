package report

import (
	"fmt"
	"os"

	"gs1-code-offline-resolver/internal/matcher"
)

// ReportConfig 报告配置
type ReportConfig struct {
	ShowDetails bool   // 显示详细信息
	ColorOutput bool   // 彩色输出
	SortBy      string // 排序字段
	OutputFile  string // 输出文件
}

// ConsoleReport 控制台报告生成器
type ConsoleReport struct {
	config *ReportConfig
}

// NewConsoleReport 创建控制台报告生成器
func NewConsoleReport(config *ReportConfig) *ConsoleReport {
	if config == nil {
		config = &ReportConfig{
			ColorOutput: true,
			ShowDetails: false,
			SortBy:      "status",
		}
	}
	return &ConsoleReport{config: config}
}

// PrintConsoleReport 打印控制台报告
func (r *ConsoleReport) PrintConsoleReport(matchResults []matcher.MatchResult, timeWindowDeltas []matcher.TimeWindowDelta) {
	// 计算统计信息
	stats := r.calculateStats(matchResults)

	// 打印标题
	r.printHeader()

	// 打印汇总统计
	r.printSummary(stats)

	// 打印时间窗差异（如果有）
	if len(timeWindowDeltas) > 0 {
		r.printTimeWindowDeltas(timeWindowDeltas)
	}

	// 打印详细差异（如果启用）
	if r.config.ShowDetails {
		r.printDetailedDeltas(matchResults)
	}
}

// calculateStats 计算统计信息
func (r *ConsoleReport) calculateStats(matchResults []matcher.MatchResult) map[string]int {
	stats := map[string]int{
		"total":    len(matchResults),
		"matched":  0,
		"missing":  0,
		"mismatch": 0,
	}

	for _, result := range matchResults {
		switch result.Status {
		case matcher.StatusMatched:
			stats["matched"]++
		case matcher.StatusMissing:
			stats["missing"]++
		default:
			stats["mismatch"]++
		}
	}

	return stats
}

// printHeader 打印标题
func (r *ConsoleReport) printHeader() {
	fmt.Println("")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("           GS1 耗材追溯码离线解析对账报告")
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("")
}

// printSummary 打印汇总统计
func (r *ConsoleReport) printSummary(stats map[string]int) {
	total := stats["total"]
	matched := stats["matched"]
	missing := stats["missing"]
	mismatch := stats["mismatch"]

	// 计算差异率
	deltaRate := 0.0
	if total > 0 {
		deltaRate = float64(missing+mismatch) / float64(total) * 100
	}

	fmt.Println("【汇总统计】")
	fmt.Println("─────────────────────────────────────────")
	fmt.Printf("  总记录数    : %d\n", total)
	fmt.Printf("  匹配正常   : %d %s\n", matched, r.colorText("✓", 32))
	fmt.Printf("  缺失记录   : %d %s\n", missing, r.colorText("✗", 31))
	fmt.Printf("  差异记录   : %d %s\n", mismatch, r.colorText("⚠", 33))
	fmt.Println("─────────────────────────────────────────")
	fmt.Printf("  差异率     : %.1f%%\n", deltaRate)
	fmt.Println("")
}

// printTimeWindowDeltas 打印时间窗差异
func (r *ConsoleReport) printTimeWindowDeltas(deltas []matcher.TimeWindowDelta) {
	fmt.Println("【时间窗差异检测】")
	fmt.Println("─────────────────────────────────────────")

	for i, delta := range deltas {
		if i >= 10 { // 最多显示 10 条
			fmt.Printf("  ... 还有 %d 条时间窗差异\n", len(deltas)-10)
			break
		}

		direction := "晚于"
		if delta.DeltaMinutes < 0 {
			direction = "早于"
		}

		fmt.Printf("  [%d] 扫码时间 %s 入库时间 %d 分钟\n", i+1, direction, abs(delta.DeltaMinutes))
		if len(delta.PossibleReasons) > 0 {
			fmt.Printf("       可能原因: %s\n", delta.PossibleReasons[0])
		}
	}
	fmt.Println("")
}

// printDetailedDeltas 打印详细差异
func (r *ConsoleReport) printDetailedDeltas(matchResults []matcher.MatchResult) {
	fmt.Println("【详细差异列表】")
	fmt.Println("─────────────────────────────────────────")

	count := 0
	for _, result := range matchResults {
		if result.Status != matcher.StatusMatched {
			count++
			if count > 20 {
				fmt.Printf("  ... 还有 %d 条差异记录\n", len(matchResults)-count)
				break
			}

			statusText := r.getStatusText(result.Status)
			statusColor := r.getStatusColor(result.Status)

			fmt.Printf("  %s [%s]\n", r.colorText(statusText, statusColor), result.ScanRecord.Code)
			if result.MatchedInventory != nil {
				fmt.Printf("    GTIN: %s, 批次: %s, 位置: %s\n",
					result.MatchedInventory.GTIN,
					result.MatchedInventory.BatchNumber,
					result.MatchedInventory.Location)
			}
		}
	}
	fmt.Println("")
}

// getStatusText 获取状态文本
func (r *ConsoleReport) getStatusText(status matcher.MatchStatus) string {
	switch status {
	case matcher.StatusMissing:
		return "缺失"
	case matcher.StatusBatchMismatch:
		return "批次不匹配"
	case matcher.StatusQtyMismatch:
		return "数量差异"
	case matcher.StatusLocationMismatch:
		return "位置差异"
	default:
		return "正常"
	}
}

// getStatusColor 获取状态颜色
func (r *ConsoleReport) getStatusColor(status matcher.MatchStatus) int {
	switch status {
	case matcher.StatusMissing:
		return 31 // 红色
	case matcher.StatusBatchMismatch, matcher.StatusQtyMismatch, matcher.StatusLocationMismatch:
		return 33 // 黄色
	default:
		return 32 // 绿色
	}
}

// colorText 添加颜色代码
func (r *ConsoleReport) colorText(text string, colorCode int) string {
	if !r.config.ColorOutput {
		return text
	}
	return fmt.Sprintf("\033[0;%dm%s\033[0m", colorCode, text)
}

// ExportToFile 导出到文件
func (r *ConsoleReport) ExportToFile(matchResults []matcher.MatchResult, timeWindowDeltas []matcher.TimeWindowDelta) error {
	if r.config.OutputFile == "" {
		return nil
	}

	f, err := os.Create(r.config.OutputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer f.Close()

	// 使用纯文本输出（无 ANSI 颜色码）
	r.config.ColorOutput = false

	// 重定向输出到文件
	oldStdout := os.Stdout
	os.Stdout = f
	defer func() { os.Stdout = oldStdout }()

	r.PrintConsoleReport(matchResults, timeWindowDeltas)

	return nil
}

// abs 返回绝对值
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
