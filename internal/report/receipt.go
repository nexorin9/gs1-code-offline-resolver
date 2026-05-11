package report

import (
	"fmt"
	"os"
	"time"

	"gs1-code-offline-resolver/internal/matcher"
)

const (
	// ReceiptWidth 打印机回执宽度
	ReceiptWidth = 80
	// LinesPerPage 每页行数
	LinesPerPage = 30
)

// ReceiptReport 打印机回执格式报告生成器
type ReceiptReport struct{}

// NewReceiptReport 创建打印机回执格式报告生成器
func NewReceiptReport() *ReceiptReport {
	return &ReceiptReport{}
}

// PrintReceiptFormat 生成打印机回执格式
func (r *ReceiptReport) PrintReceiptFormat(matchResults []matcher.MatchResult, outputPath string) error {
	var lines []string

	// 标题
	lines = append(lines, r.formatHeader()...)

	// 汇总统计
	stats := r.calculateReceiptStats(matchResults)
	lines = append(lines, r.formatSummary(stats)...)

	// 差异明细
	lines = append(lines, r.formatDetails(matchResults)...)

	// 页脚
	lines = append(lines, r.formatFooter()...)

	// 分页
	lines = r.addPageBreaks(lines)

	// 写入文件
	return r.writeToFile(lines, outputPath)
}

// formatHeader 格式化标题
func (r *ReceiptReport) formatHeader() []string {
	now := time.Now().Format("2006-01-02 15:04:05")
	return []string{
		fmt.Sprintf("%s", centerText("耗材追溯码对账回执", ReceiptWidth, "=")),
		fmt.Sprintf("%s", centerText("", ReceiptWidth, "=")),
		fmt.Sprintf("打印时间: %s", now),
		fmt.Sprintf("%s", emptyLine()),
	}
}

// formatSummary 格式化汇总
func (r *ReceiptReport) formatSummary(stats map[string]int) []string {
	total := stats["total"]
	matched := stats["matched"]
	missing := stats["missing"]
	mismatch := stats["mismatch"]

	deltaRate := 0.0
	if total > 0 {
		deltaRate = float64(missing+mismatch) / float64(total) * 100
	}

	return []string{
		fmt.Sprintf("%s", divider("-", ReceiptWidth)),
		fmt.Sprintf("【汇总统计】"),
		fmt.Sprintf("  总记录数  : %d", total),
		fmt.Sprintf("  匹配正常 : %d", matched),
		fmt.Sprintf("  缺失记录 : %d", missing),
		fmt.Sprintf("  差异记录 : %d", mismatch),
		fmt.Sprintf("  差异率   : %.1f%%", deltaRate),
		fmt.Sprintf("%s", divider("-", ReceiptWidth)),
		fmt.Sprintf("%s", emptyLine()),
	}
}

// formatDetails 格式化差异明细
func (r *ReceiptReport) formatDetails(matchResults []matcher.MatchResult) []string {
	var lines []string

	// 只显示有差异的记录
	var deltas []matcher.MatchResult
	for _, result := range matchResults {
		if result.Status != matcher.StatusMatched {
			deltas = append(deltas, result)
		}
	}

	if len(deltas) == 0 {
		lines = append(lines, "  无差异记录")
		lines = append(lines, emptyLine())
		return lines
	}

	lines = append(lines, "【差异明细】")
	lines = append(lines, divider("-", ReceiptWidth))
	lines = append(lines, fmt.Sprintf("%-20s %-10s %-15s %-10s %-12s",
		"条码/编码", "状态", "GTIN", "批次号", "位置"))
	lines = append(lines, divider("-", ReceiptWidth))

	for i, result := range deltas {
		if i >= 50 { // 最多显示 50 条
			lines = append(lines, fmt.Sprintf("  ... 还有 %d 条差异记录", len(deltas)-50))
			break
		}

		code := ""
		if result.ScanRecord != nil {
			code = result.ScanRecord.Code
		}

		statusText := r.getReceiptStatusText(result.Status)
		gtin := ""
		batch := ""
		location := ""

		if result.MatchedInventory != nil {
			gtin = result.MatchedInventory.GTIN
			batch = result.MatchedInventory.BatchNumber
			location = result.MatchedInventory.Location
		}

		lines = append(lines, fmt.Sprintf("%-20s %-10s %-15s %-10s %-12s",
			truncateString(code, 20),
			statusText,
			truncateString(gtin, 15),
			truncateString(batch, 10),
			truncateString(location, 12)))

		// 显示建议操作
		suggestion := r.getSuggestion(result.Status)
		if suggestion != "" {
			lines = append(lines, fmt.Sprintf("    → %s", suggestion))
		}
	}

	lines = append(lines, divider("-", ReceiptWidth))
	lines = append(lines, emptyLine())

	return lines
}

// formatFooter 格式化页脚
func (r *ReceiptReport) formatFooter() []string {
	return []string{
		emptyLine(),
		centerText("- 完 -", ReceiptWidth, " "),
		emptyLine(),
		fmt.Sprintf("%s", centerText("如有疑问请联系信息科", ReceiptWidth, " ")),
	}
}

// calculateReceiptStats 计算统计信息
func (r *ReceiptReport) calculateReceiptStats(matchResults []matcher.MatchResult) map[string]int {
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

// getReceiptStatusText 获取回执状态文本
func (r *ReceiptReport) getReceiptStatusText(status matcher.MatchStatus) string {
	switch status {
	case matcher.StatusMissing:
		return "[缺失]"
	case matcher.StatusBatchMismatch:
		return "[批次]"
	case matcher.StatusQtyMismatch:
		return "[数量]"
	case matcher.StatusLocationMismatch:
		return "[位置]"
	default:
		return "[正常]"
	}
}

// getSuggestion 获取建议操作
func (r *ReceiptReport) getSuggestion(status matcher.MatchStatus) string {
	switch status {
	case matcher.StatusMissing:
		return "请核实是否漏扫或该物资已使用"
	case matcher.StatusBatchMismatch:
		return "请核实实物批次与系统记录是否一致"
	case matcher.StatusQtyMismatch:
		return "请核实实物数量与系统数量是否一致"
	case matcher.StatusLocationMismatch:
		return "请核实实物位置与系统记录是否一致"
	default:
		return ""
	}
}

// addPageBreaks 添加分页
func (r *ReceiptReport) addPageBreaks(lines []string) []string {
	var result []string
	for i, line := range lines {
		result = append(result, line)
		// 每 LinesPerPage 行添加分页符
		if (i+1)%LinesPerPage == 0 && i < len(lines)-1 {
			result = append(result, "\f")
		}
	}
	return result
}

// writeToFile 写入文件
func (r *ReceiptReport) writeToFile(lines []string, outputPath string) error {
	if outputPath == "" {
		outputPath = fmt.Sprintf("receipt_%s.txt", time.Now().Format("20060102_150405"))
	}

	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	for _, line := range lines {
		fmt.Fprintln(f, line)
	}

	return nil
}

// centerText 居中文本
func centerText(text string, width int, padChar string) string {
	if len(text) >= width {
		return text
	}
	padding := width - len(text)
	leftPad := padding / 2
	rightPad := padding - leftPad
	return fmt.Sprintf("%s%s%s", repeatString(padChar, leftPad), text, repeatString(padChar, rightPad))
}

// divider 分隔符
func divider(char string, width int) string {
	return repeatString(char, width)
}

// emptyLine 空行
func emptyLine() string {
	return ""
}

// repeatString 重复字符串
func repeatString(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}

// truncateString 截断字符串
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 2 {
		return repeatString(".", maxLen)
	}
	return s[:maxLen-2] + ".."
}
