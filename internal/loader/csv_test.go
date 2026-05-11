package loader

import (
	"os"
	"testing"
)

func TestNewCSVLoader(t *testing.T) {
	loader := NewCSVLoader()
	if loader == nil {
		t.Fatal("NewCSVLoader should not return nil")
	}
}

func TestCSVLoader_LoadScanRecordsCSV_FileNotFound(t *testing.T) {
	loader := NewCSVLoader()
	_, err := loader.LoadScanRecordsCSV("nonexistent_file.csv")
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
}

func TestCSVLoader_LoadInventoryCSV_FileNotFound(t *testing.T) {
	loader := NewCSVLoader()
	_, err := loader.LoadInventoryCSV("nonexistent_file.csv")
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
}

func TestCSVLoader_ParseTime(t *testing.T) {
	loader := NewCSVLoader()

	testCases := []struct {
		input    string
		expected bool
	}{
		{"2024-01-15", true},
		{"2024/01/15", true},
		{"01/15/2024", true},
		{"2024-01-02T15:04:05Z", true},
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

func TestCSVLoader_ParseInt(t *testing.T) {
	loader := NewCSVLoader()

	testCases := []struct {
		input    string
		expected int
	}{
		{"100", 100},
		{"0", 0},
		{"", 0},
		{"abc", 0},
		{"-5", -5},
		{"1,000", 1000},
		{"1，000", 1000},
	}

	for _, tc := range testCases {
		result := loader.parseInt(tc.input)
		if result != tc.expected {
			t.Errorf("parseInt(%s) = %d, expected %d", tc.input, result, tc.expected)
		}
	}
}

func TestCSVLoader_FindColumn(t *testing.T) {
	loader := NewCSVLoader()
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

func TestIsEmptyRow(t *testing.T) {
	testCases := []struct {
		row     []string
		isEmpty bool
	}{
		{[]string{"", "", ""}, true},
		{[]string{"  ", "  ", "  "}, true},
		{[]string{"value", "", ""}, false},
		{[]string{"", "value", ""}, false},
		{[]string{}, true},
	}

	for _, tc := range testCases {
		result := isEmptyRow(tc.row)
		if result != tc.isEmpty {
			t.Errorf("isEmptyRow(%v) = %v, expected %v", tc.row, result, tc.isEmpty)
		}
	}
}

func TestCSVLoader_LoadScanRecordsCSV_SampleFile(t *testing.T) {
	// Create a temporary CSV file for testing
	content := `Code,ScanTime,Location,Operator
(01)12345678901234,2024-01-15,A-01-01,张三
(01)12345678901235,2024-01-16,A-01-02,李四
`
	f, err := os.CreateTemp("", "test_scan_*.csv")
	if err != nil {
		t.Skip("Cannot create temp file")
	}
	defer os.Remove(f.Name())
	defer f.Close()

	f.WriteString(content)
	f.Close()

	loader := NewCSVLoader()
	records, err := loader.LoadScanRecordsCSV(f.Name())
	if err != nil {
		t.Fatalf("LoadScanRecordsCSV failed: %v", err)
	}

	if len(records) != 2 {
		t.Errorf("Expected 2 records, got %d", len(records))
	}

	if records[0].Code != "(01)12345678901234" {
		t.Errorf("Expected Code (01)12345678901234, got %s", records[0].Code)
	}

	if records[0].Operator != "张三" {
		t.Errorf("Expected Operator 张三, got %s", records[0].Operator)
	}
}

func TestCSVLoader_LoadInventoryCSV_SampleFile(t *testing.T) {
	// Create a temporary CSV file for testing
	content := `GTIN,BatchNumber,Quantity,Location,ReceivedDate
1234567890123,BATCH001,100,A-01-01,2024-01-01
1234567890124,BATCH002,200,A-01-02,2024-01-02
`
	f, err := os.CreateTemp("", "test_inventory_*.csv")
	if err != nil {
		t.Skip("Cannot create temp file")
	}
	defer os.Remove(f.Name())
	defer f.Close()

	f.WriteString(content)
	f.Close()

	loader := NewCSVLoader()
	items, err := loader.LoadInventoryCSV(f.Name())
	if err != nil {
		t.Fatalf("LoadInventoryCSV failed: %v", err)
	}

	if len(items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(items))
	}

	if items[0].GTIN != "1234567890123" {
		t.Errorf("Expected GTIN 1234567890123, got %s", items[0].GTIN)
	}

	if items[0].Quantity != 100 {
		t.Errorf("Expected Quantity 100, got %d", items[0].Quantity)
	}
}
