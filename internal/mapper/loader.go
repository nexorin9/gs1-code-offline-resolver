package mapper

import (
	"encoding/csv"
	"os"
	"strings"

	"gs1-code-offline-resolver/internal/errors"
)

// LoadMappingTable 从文件加载映射表
func LoadMappingTable(filePath string) (*MappingTable, error) {
	// 检测文件类型
	if strings.HasSuffix(strings.ToLower(filePath), ".csv") {
		return loadMappingFromCSV(filePath)
	}
	// 目前只支持 CSV
	return nil, errors.ErrFileFormatError
}

// loadMappingFromCSV 从 CSV 加载映射表
func loadMappingFromCSV(filePath string) (*MappingTable, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, &errors.FileNotFoundError{FileName: filePath}
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, &errors.ParseError{Code: filePath, Message: err.Error(), Field: "file"}
	}

	if len(records) < 2 {
		return nil, &errors.ParseError{Code: filePath, Message: "mapping file has no data rows", Field: "content"}
	}

	table := NewMappingTable()

	// 解析表头
	header := records[0]
	hisCodeCol := findColumnIndex(header, "HisCode", "HIS编码", "物资编码", "HisCode")
	gtinCol := findColumnIndex(header, "GTIN", "Gtin", "商品码")
	descCol := findColumnIndex(header, "Description", "Description", "描述", "物资名称")
	unitCol := findColumnIndex(header, "Unit", "Unit", "单位")

	for _, row := range records[1:] {
		if len(row) == 0 || isEmptyRow(row) {
			continue
		}

		item := MappingItem{}

		if hisCodeCol >= 0 && hisCodeCol < len(row) {
			item.HisCode = strings.TrimSpace(row[hisCodeCol])
		}
		if gtinCol >= 0 && gtinCol < len(row) {
			item.Gtin = strings.TrimSpace(row[gtinCol])
		}
		if descCol >= 0 && descCol < len(row) {
			item.Description = strings.TrimSpace(row[descCol])
		}
		if unitCol >= 0 && unitCol < len(row) {
			item.Unit = strings.TrimSpace(row[unitCol])
		}

		if item.HisCode != "" && item.Gtin != "" {
			table.AddMapping(item)
		}
	}

	return table, nil
}

// findColumnIndex 查找列索引
func findColumnIndex(header []string, names ...string) int {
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
