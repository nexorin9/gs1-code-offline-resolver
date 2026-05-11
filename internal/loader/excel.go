package loader

import (
	"strconv"
	"time"

	"github.com/xuri/excelize/v2"

	"gs1-code-offline-resolver/internal/errors"
)

// ScanRecord 扫码记录
type ScanRecord struct {
	Code     string    // 追溯码
	ScanTime time.Time // 扫码时间
	Location string    // 库位
	Operator string    // 操作员
}

// InventoryItem 库存条目
type InventoryItem struct {
	GTIN         string    // GTIN
	BatchNumber  string    // 批次号
	Quantity     int       // 数量
	Location     string    // 库位
	ReceivedDate time.Time // 到货日期
}

// ExcelLoader Excel 加载器
type ExcelLoader struct{}

// NewExcelLoader 创建 Excel 加载器
func NewExcelLoader() *ExcelLoader {
	return &ExcelLoader{}
}

// columnNameToIndex 将列字母转换为索引 (A=0, B=1, ...)
func columnNameToIndex(col string) int {
	result := 0
	for _, c := range col {
		result = result*26 + int(c-'A'+1)
	}
	return result - 1
}

// detectAndOpenExcel 尝试打开 Excel 文件，自动选择引擎
func (l *ExcelLoader) detectAndOpenExcel(filePath string) (*excelize.File, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, &errors.FileNotFoundError{FileName: filePath}
	}
	return f, nil
}

// LoadScanRecords 从 Excel 文件加载扫码记录
// 支持的列名：Code/追溯码, ScanTime/扫码时间, Location/库位, Operator/操作员
func (l *ExcelLoader) LoadScanRecords(filePath string) ([]ScanRecord, error) {
	f, err := l.detectAndOpenExcel(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// 获取第一个 sheet
	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, &errors.ParseError{Code: filePath, Message: err.Error(), Field: "rows"}
	}

	if len(rows) < 2 {
		return nil, &errors.ParseError{Code: filePath, Message: "file has no data rows", Field: "content"}
	}

	// 解析表头
	header := rows[0]
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[col] = i
	}

	// 尝试常见列名变体
	codeCol := l.findColumn(header, "Code", "追溯码", "码", "条码")
	scanTimeCol := l.findColumn(header, "ScanTime", "扫码时间", "时间")
	locationCol := l.findColumn(header, "Location", "库位", "位置")
	operatorCol := l.findColumn(header, "Operator", "操作员", "操作人")

	var records []ScanRecord
	for _, row := range rows[1:] {
		if len(row) == 0 {
			continue
		}

		record := ScanRecord{}

		if codeCol >= 0 && codeCol < len(row) {
			record.Code = row[codeCol]
		}
		if scanTimeCol >= 0 && scanTimeCol < len(row) {
			record.ScanTime = l.parseTime(row[scanTimeCol])
		}
		if locationCol >= 0 && locationCol < len(row) {
			record.Location = row[locationCol]
		}
		if operatorCol >= 0 && operatorCol < len(row) {
			record.Operator = row[operatorCol]
		}

		// 跳过空记录
		if record.Code == "" {
			continue
		}

		records = append(records, record)
	}

	return records, nil
}

// LoadInventory 从 Excel 文件加载库存台账
// 支持的列名：GTIN, BatchNumber/批次号, Quantity/数量, Location/库位, ReceivedDate/到货日期
func (l *ExcelLoader) LoadInventory(filePath string) ([]InventoryItem, error) {
	f, err := l.detectAndOpenExcel(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// 获取第一个 sheet
	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, &errors.ParseError{Code: filePath, Message: err.Error(), Field: "rows"}
	}

	if len(rows) < 2 {
		return nil, &errors.ParseError{Code: filePath, Message: "file has no data rows", Field: "content"}
	}

	// 解析表头
	header := rows[0]

	// 尝试常见列名变体
	gtinCol := l.findColumn(header, "GTIN", "商品码", "物资编码")
	batchCol := l.findColumn(header, "BatchNumber", "批次号", "批次", "Batch")
	quantityCol := l.findColumn(header, "Quantity", "数量", "Qty", "库存")
	locationCol := l.findColumn(header, "Location", "库位", "位置")
	receivedCol := l.findColumn(header, "ReceivedDate", "到货日期", "收货日期", "入库日期")

	var items []InventoryItem
	for _, row := range rows[1:] {
		if len(row) == 0 {
			continue
		}

		item := InventoryItem{}

		if gtinCol >= 0 && gtinCol < len(row) {
			item.GTIN = row[gtinCol]
		}
		if batchCol >= 0 && batchCol < len(row) {
			item.BatchNumber = row[batchCol]
		}
		if quantityCol >= 0 && quantityCol < len(row) {
			item.Quantity = l.parseInt(row[quantityCol])
		}
		if locationCol >= 0 && locationCol < len(row) {
			item.Location = row[locationCol]
		}
		if receivedCol >= 0 && receivedCol < len(row) {
			item.ReceivedDate = l.parseTime(row[receivedCol])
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
func (l *ExcelLoader) findColumn(header []string, names ...string) int {
	for i, col := range header {
		for _, name := range names {
			if col == name {
				return i
			}
		}
	}
	return -1
}

// parseTime 解析时间字符串
func (l *ExcelLoader) parseTime(s string) time.Time {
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
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return t
		}
	}

	return time.Time{}
}

// parseInt 解析整数
func (l *ExcelLoader) parseInt(s string) int {
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}
