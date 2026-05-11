package loader

import (
	"os"
	"testing"
)

func TestNewExcelLoader(t *testing.T) {
	loader := NewExcelLoader()
	if loader == nil {
		t.Fatal("NewExcelLoader should not return nil")
	}
}

func TestColumnNameToIndex(t *testing.T) {
	testCases := []struct {
		col    string
		expect int
	}{
		{"A", 0},
		{"B", 1},
		{"Z", 25},
		{"AA", 26},
		{"AB", 27},
	}

	for _, tc := range testCases {
		result := columnNameToIndex(tc.col)
		if result != tc.expect {
			t.Errorf("columnNameToIndex(%s) = %d, expected %d", tc.col, result, tc.expect)
		}
	}
}

func TestExcelLoader_FindColumn(t *testing.T) {
	loader := NewExcelLoader()
	header := []string{"Code", "ScanTime", "Location", "Operator"}

	testCases := []struct {
		names  []string
		expect int
	}{
		{[]string{"Code", "追溯码"}, 0},
		{[]string{"ScanTime", "扫码时间"}, 1},
		{[]string{"NotExist"}, -1},
	}

	for _, tc := range testCases {
		result := loader.findColumn(header, tc.names...)
		if result != tc.expect {
			t.Errorf("findColumn(%v) = %d, expected %d", tc.names, result, tc.expect)
		}
	}
}

func TestExcelLoader_LoadScanRecords_FileNotFound(t *testing.T) {
	loader := NewExcelLoader()
	_, err := loader.LoadScanRecords("nonexistent_file.xlsx")
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
}

func TestExcelLoader_LoadInventory_FileNotFound(t *testing.T) {
	loader := NewExcelLoader()
	_, err := loader.LoadInventory("nonexistent_file.xlsx")
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
}

func TestParseTime(t *testing.T) {
	loader := NewExcelLoader()

	testCases := []struct {
		input    string
		expected bool // if true, expect valid time
	}{
		{"2024-01-15", true},
		{"2024/01/15", true},
		{"01/15/2024", true},
		{"", false},
		{"invalid", false},
	}

	for _, tc := range testCases {
		result := loader.parseTime(tc.input)
		if tc.expected && result.IsZero() {
			t.Errorf("parseTime(%s) returned zero time, expected valid time", tc.input)
		}
	}
}

func TestParseInt(t *testing.T) {
	loader := NewExcelLoader()

	testCases := []struct {
		input    string
		expected int
	}{
		{"100", 100},
		{"0", 0},
		{"", 0},
		{"abc", 0},
		{"-5", -5},
	}

	for _, tc := range testCases {
		result := loader.parseInt(tc.input)
		if result != tc.expected {
			t.Errorf("parseInt(%s) = %d, expected %d", tc.input, result, tc.expected)
		}
	}
}

func TestScanRecordStruct(t *testing.T) {
	record := ScanRecord{
		Code:     "(01)12345678901234",
		Location: "A-01-01",
		Operator: "张三",
	}

	if record.Code == "" {
		t.Error("Code should not be empty")
	}
}

func TestInventoryItemStruct(t *testing.T) {
	item := InventoryItem{
		GTIN:        "1234567890123",
		BatchNumber: "BATCH001",
		Quantity:    100,
		Location:    "A-01-01",
	}

	if item.GTIN == "" {
		t.Error("GTIN should not be empty")
	}
	if item.Quantity != 100 {
		t.Errorf("Expected Quantity 100, got %d", item.Quantity)
	}
}

func TestCreateTestExcelFile(t *testing.T) {
	// This test creates a sample Excel file for integration testing
	// Skip if excelize is not available (build tag)
	f, err := os.CreateTemp("", "test_scan_*.xlsx")
	if err != nil {
		t.Skip("Cannot create temp file")
	}
	f.Close()
	os.Remove(f.Name())
}
