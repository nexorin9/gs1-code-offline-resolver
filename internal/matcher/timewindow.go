package matcher

import (
	"time"
)

// TimeWindowDelta 时间窗差异
type TimeWindowDelta struct {
	Field           string    // 差异字段
	ExpectedTime    time.Time // 期望时间
	ActualTime      time.Time // 实际时间
	DeltaMinutes    int       // 差异分钟数
	PossibleReasons []string  // 可能原因
}

// DetectTimeWindowDeltas 检测时间窗差异
func DetectTimeWindowDeltas(matchResults []MatchResult) []TimeWindowDelta {
	deltas := []TimeWindowDelta{}

	for _, result := range matchResults {
		if result.ScanRecord == nil {
			continue
		}

		if result.MatchedInventory == nil {
			continue
		}

		scanTime := result.ScanRecord.ScanTime
		receivedTime := result.MatchedInventory.ReceivedDate

		// 跳过零值时间
		if scanTime.IsZero() || receivedTime.IsZero() {
			continue
		}

		// 计算时间差异
		delta := scanTime.Sub(receivedTime)
		deltaMinutes := int(delta.Minutes())

		// 如果时间差超过阈值，认为是时间窗差异
		if abs(deltaMinutes) > 60 { // 超过 1 小时
			deltaEntry := TimeWindowDelta{
				Field:           "received_vs_scan",
				ExpectedTime:    receivedTime,
				ActualTime:      scanTime,
				DeltaMinutes:    deltaMinutes,
				PossibleReasons: generateReasons(deltaMinutes),
			}
			deltas = append(deltas, deltaEntry)
		}
	}

	return deltas
}

// generateReasons 生成可能的原因列表
func generateReasons(deltaMinutes int) []string {
	reasons := []string{}

	if deltaMinutes > 0 {
		reasons = append(reasons, "系统延迟：扫码时间晚于入库时间")
		reasons = append(reasons, "手工补录：事后补录导致时间戳滞后")
		reasons = append(reasons, "跨系统时间戳不同步：HIS/ERP/条码系统时钟偏差")
	} else {
		reasons = append(reasons, "提前消耗：物品在入库前已被使用")
		reasons = append(reasons, "退货/调拨：退货后再次入库")
		reasons = append(reasons, "数据回溯：历史数据补录")
	}

	return reasons
}

// abs 返回绝对值
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// AnalyzeTimeDeltas 分析时间差异模式
func AnalyzeTimeDeltas(deltas []TimeWindowDelta) map[string]interface{} {
	analysis := map[string]interface{}{
		"total_deltas":      len(deltas),
		"avg_delta_minutes": 0,
		"max_delta_minutes": 0,
		"min_delta_minutes": 0,
		"late_scans":        0, // 扫码晚于入库
		"early_scans":       0, // 扫码早于入库
	}

	if len(deltas) == 0 {
		return analysis
	}

	total := 0
	maxVal := 0
	minVal := 0

	for _, d := range deltas {
		total += abs(d.DeltaMinutes)
		if abs(d.DeltaMinutes) > abs(maxVal) {
			maxVal = d.DeltaMinutes
		}
		if minVal == 0 || abs(d.DeltaMinutes) < abs(minVal) {
			minVal = d.DeltaMinutes
		}
		if d.DeltaMinutes > 0 {
			analysis["late_scans"] = analysis["late_scans"].(int) + 1
		} else {
			analysis["early_scans"] = analysis["early_scans"].(int) + 1
		}
	}

	analysis["avg_delta_minutes"] = total / len(deltas)
	analysis["max_delta_minutes"] = maxVal
	analysis["min_delta_minutes"] = minVal

	return analysis
}
