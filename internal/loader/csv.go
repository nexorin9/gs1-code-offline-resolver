package loader

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"

	"gs1-code-offline-resolver/internal/errors"
)

// CSVLoader CSV 加载器
type CSVLoader struct{}

// NewCSVLoader 创建 CSV 加载器
func NewCSVLoader() *CSVLoader {
	return &CSVLoader{}
}

// detectEncodingAndRead 尝试检测 BOM 并读取文件
func (l *CSVLoader) detectEncodingAndRead(filePath string) ([][]string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, &errors.FileNotFoundError{FileName: filePath}
	}
	defer f.Close()

	// 读取 BOM
	bom := make([]byte, 3)
	n, _ := f.Read(bom)
	if n < 3 {
		// 文件太短，重置
		f.Seek(0, 0)
	}

	// 重置文件指针
	f.Seek(0, 0)

	reader := csv.NewReader(f)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1 // 允许可变字段数

	records, err := reader.ReadAll()
	if err != nil {
		return nil, &errors.ParseError{Code: filePath, Message: err.Error(), Field: "csv"}
	}

	return records, nil
}

// LoadScanRecordsCSV 从 CSV 文件加载扫码记录
func (l *CSVLoader) LoadScanRecordsCSV(filePath string) ([]ScanRecord, error) {
	records, err := l.detectEncodingAndRead(filePath)
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, &errors.ParseError{Code: filePath, Message: "file has no data rows", Field: "content"}
	}

	// 解析表头
	header := records[0]

	// 尝试常见列名变体
	codeCol := l.findColumn(header, "Code", "追溯码", "码", "条码")
	scanTimeCol := l.findColumn(header, "ScanTime", "扫码时间", "时间")
	locationCol := l.findColumn(header, "Location", "库位", "位置")
	operatorCol := l.findColumn(header, "Operator", "操作员", "操作人")

	var scanRecords []ScanRecord
	for _, row := range records[1:] {
		if len(row) == 0 || isEmptyRow(row) {
			continue
		}

		record := ScanRecord{}

		if codeCol >= 0 && codeCol < len(row) {
			record.Code = strings.TrimSpace(row[codeCol])
		}
		if scanTimeCol >= 0 && scanTimeCol < len(row) {
			record.ScanTime = l.parseTime(strings.TrimSpace(row[scanTimeCol]))
		}
		if locationCol >= 0 && locationCol < len(row) {
			record.Location = strings.TrimSpace(row[locationCol])
		}
		if operatorCol >= 0 && operatorCol < len(row) {
			record.Operator = strings.TrimSpace(row[operatorCol])
		}

		// 跳过空记录
		if record.Code == "" {
			continue
		}

		scanRecords = append(scanRecords, record)
	}

	return scanRecords, nil
}

// LoadInventoryCSV 从 CSV 文件加载库存台账
func (l *CSVLoader) LoadInventoryCSV(filePath string) ([]InventoryItem, error) {
	records, err := l.detectEncodingAndRead(filePath)
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, &errors.ParseError{Code: filePath, Message: "file has no data rows", Field: "content"}
	}

	// 解析表头
	header := records[0]

	// 尝试常见列名变体
	gtinCol := l.findColumn(header, "GTIN", "商品码", "物资编码")
	batchCol := l.findColumn(header, "BatchNumber", "批次号", "批次", "Batch")
	quantityCol := l.findColumn(header, "Quantity", "数量", "Qty", "库存")
	locationCol := l.findColumn(header, "Location", "库位", "位置")
	receivedCol := l.findColumn(header, "ReceivedDate", "到货日期", "收货日期", "入库日期")

	var items []InventoryItem
	for _, row := range records[1:] {
		if len(row) == 0 || isEmptyRow(row) {
			continue
		}

		item := InventoryItem{}

		if gtinCol >= 0 && gtinCol < len(row) {
			item.GTIN = strings.TrimSpace(row[gtinCol])
		}
		if batchCol >= 0 && batchCol < len(row) {
			item.BatchNumber = strings.TrimSpace(row[batchCol])
		}
		if quantityCol >= 0 && quantityCol < len(row) {
			item.Quantity = l.parseInt(strings.TrimSpace(row[quantityCol]))
		}
		if locationCol >= 0 && locationCol < len(row) {
			item.Location = strings.TrimSpace(row[locationCol])
		}
		if receivedCol >= 0 && receivedCol < len(row) {
			item.ReceivedDate = l.parseTime(strings.TrimSpace(row[receivedCol]))
		}

		// 跳过空记录
		if item.GTIN == "" {
			continue
		}

		items = append(items, item)
	}

	return items, nil
}

// findColumn 查找列索引，支持多种列名
func (l *CSVLoader) findColumn(header []string, names ...string) int {
	for i, col := range header {
		trimmed := strings.TrimSpace(col)
		for _, name := range names {
			if trimmed == name {
				return i
			}
		}
	}
	return -1
}

// isEmptyRow 检查是否为空行
func isEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

// parseTime 解析时间字符串
func (l *CSVLoader) parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}

	// 尝试多种格式
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006/01/02",
		"2006/01/02 15:04:05",
		"01/02/2006",
		"01-02-2006",
		"2006-01-02T15:04:05Z",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return t
		}
	}

	return time.Time{}
}

// parseInt 解析整数
func (l *CSVLoader) parseInt(s string) int {
	if s == "" {
		return 0
	}
	n, err := parseIntFromString(s)
	if err != nil {
		return 0
	}
	return n
}

// parseIntFromString 解析带千分符的整数
func parseIntFromString(s string) (int, error) {
	// 移除千分符
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "，", "")

	// 尝试解析
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
