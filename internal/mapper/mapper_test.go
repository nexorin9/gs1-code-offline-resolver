package mapper

import (
	"os"
	"testing"
)

func TestNewMappingTable(t *testing.T) {
	table := NewMappingTable()
	if table == nil {
		t.Fatal("NewMappingTable should not return nil")
	}
	if table.Size() != 0 {
		t.Errorf("Expected size 0, got %d", table.Size())
	}
}

func TestMappingTable_AddMapping(t *testing.T) {
	table := NewMappingTable()

	item := MappingItem{
		HisCode:     "HIS001",
		Gtin:        "1234567890123",
		Description: "测试物资",
		Unit:        "盒",
	}

	table.AddMapping(item)

	if table.Size() != 1 {
		t.Errorf("Expected size 1, got %d", table.Size())
	}
}

func TestMappingTable_HisCodeToGTIN(t *testing.T) {
	table := NewMappingTable()

	item := MappingItem{
		HisCode: "HIS001",
		Gtin:    "1234567890123",
	}
	table.AddMapping(item)

	gtin, ok := table.HisCodeToGTIN("HIS001")
	if !ok {
		t.Error("Expected to find HIS001")
	}
	if gtin != "1234567890123" {
		t.Errorf("Expected GTIN 1234567890123, got %s", gtin)
	}

	_, ok = table.HisCodeToGTIN("NOTEXIST")
	if ok {
		t.Error("NOTEXIST should not be found")
	}
}

func TestMappingTable_GTINToHisCode(t *testing.T) {
	table := NewMappingTable()

	item := MappingItem{
		HisCode: "HIS001",
		Gtin:    "1234567890123",
	}
	table.AddMapping(item)

	his, ok := table.GTINToHisCode("1234567890123")
	if !ok {
		t.Error("Expected to find GTIN 1234567890123")
	}
	if his != "HIS001" {
		t.Errorf("Expected HIS001, got %s", his)
	}

	_, ok = table.GTINToHisCode("NOTEXIST")
	if ok {
		t.Error("NOTEXIST should not be found")
	}
}

func TestMappingTable_GetAllItems(t *testing.T) {
	table := NewMappingTable()

	items := []MappingItem{
		{HisCode: "HIS001", Gtin: "1234567890123"},
		{HisCode: "HIS002", Gtin: "1234567890124"},
	}

	for _, item := range items {
		table.AddMapping(item)
	}

	allItems := table.GetAllItems()
	if len(allItems) != 2 {
		t.Errorf("Expected 2 items, got %d", len(allItems))
	}
}

func TestLoadMappingTable_FileNotFound(t *testing.T) {
	_, err := LoadMappingTable("nonexistent_file.csv")
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
}

func TestLoadMappingTable_SampleFile(t *testing.T) {
	// Create a temporary CSV file for testing
	content := `HisCode,GTIN,Description,Unit
HIS001,1234567890123,测试物资A,盒
HIS002,1234567890124,测试物资B,箱
`
	f, err := os.CreateTemp("", "test_mapping_*.csv")
	if err != nil {
		t.Skip("Cannot create temp file")
	}
	defer os.Remove(f.Name())
	defer f.Close()

	f.WriteString(content)
	f.Close()

	table, err := LoadMappingTable(f.Name())
	if err != nil {
		t.Fatalf("LoadMappingTable failed: %v", err)
	}

	if table.Size() != 2 {
		t.Errorf("Expected size 2, got %d", table.Size())
	}

	gtin, ok := table.HisCodeToGTIN("HIS001")
	if !ok {
		t.Error("Expected to find HIS001")
	}
	if gtin != "1234567890123" {
		t.Errorf("Expected GTIN 1234567890123, got %s", gtin)
	}
}

func TestFindColumnIndex(t *testing.T) {
	header := []string{"HisCode", "GTIN", "Description", "Unit"}

	testCases := []struct {
		names  []string
		expect int
	}{
		{[]string{"HisCode", "HIS编码"}, 0},
		{[]string{"GTIN"}, 1},
		{[]string{"NotExist"}, -1},
	}

	for _, tc := range testCases {
		result := findColumnIndex(header, tc.names...)
		if result != tc.expect {
			t.Errorf("findColumnIndex(%v) = %d, expected %d", tc.names, result, tc.expect)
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
	}

	for _, tc := range testCases {
		result := isEmptyRow(tc.row)
		if result != tc.isEmpty {
			t.Errorf("isEmptyRow(%v) = %v, expected %v", tc.row, result, tc.isEmpty)
		}
	}
}
