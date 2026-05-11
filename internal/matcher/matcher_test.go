package matcher

import (
	"testing"
	"time"

	"gs1-code-offline-resolver/internal/loader"
	"gs1-code-offline-resolver/internal/mapper"
)

func TestNewMatcher(t *testing.T) {
	m := NewMatcher()
	if m == nil {
		t.Fatal("NewMatcher should not return nil")
	}
	if m.deltaThreshold != 0 {
		t.Errorf("Expected deltaThreshold 0, got %d", m.deltaThreshold)
	}
}

func TestNewMatcherWithThreshold(t *testing.T) {
	m := NewMatcherWithThreshold(10)
	if m == nil {
		t.Fatal("NewMatcherWithThreshold should not return nil")
	}
	if m.deltaThreshold != 10 {
		t.Errorf("Expected deltaThreshold 10, got %d", m.deltaThreshold)
	}
}

func TestBuildKey(t *testing.T) {
	key := buildKey("1234567890123", "BATCH001", "A-01-01")
	expected := "1234567890123|BATCH001|A-01-01"
	if key != expected {
		t.Errorf("Expected key %s, got %s", expected, key)
	}
}

func TestMatch_NoMapping(t *testing.T) {
	m := NewMatcher()

	scanRecords := []loader.ScanRecord{
		{Code: "12345678901234", Location: "A-01-01", ScanTime: time.Now()},
	}

	inventory := []loader.InventoryItem{
		{GTIN: "12345678901234", BatchNumber: "BATCH001", Quantity: 100, Location: "A-01-01"},
	}

	results := m.Match(scanRecords, inventory, nil)

	if len(results) < 1 {
		t.Errorf("Expected at least 1 result, got %d", len(results))
	}
}

func TestMatch_FullMatch(t *testing.T) {
	m := NewMatcher()

	scanRecords := []loader.ScanRecord{
		{Code: "12345678901234", Location: "A-01-01", ScanTime: time.Now()},
	}

	inventory := []loader.InventoryItem{
		{GTIN: "12345678901234", BatchNumber: "BATCH001", Quantity: 100, Location: "A-01-01"},
	}

	mapping := mapper.NewMappingTable()
	// 不需要映射，GTIN 直接匹配

	results := m.Match(scanRecords, inventory, mapping)

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}
}

func TestMatchWithBatch(t *testing.T) {
	m := NewMatcher()

	scanRecords := []loader.ScanRecord{
		{Code: "12345678901234", Location: "A-01-01", ScanTime: time.Now()},
	}

	inventory := []loader.InventoryItem{
		{GTIN: "12345678901234", BatchNumber: "BATCH001", Quantity: 100, Location: "A-01-01"},
	}

	results := m.MatchWithBatch(scanRecords, inventory, nil)

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}
}

func TestBuildInventoryIndex(t *testing.T) {
	inventory := []loader.InventoryItem{
		{GTIN: "12345678901234", BatchNumber: "BATCH001", Quantity: 100, Location: "A-01-01"},
		{GTIN: "12345678901235", BatchNumber: "BATCH002", Quantity: 200, Location: "A-01-02"},
	}

	index := buildInventoryIndex(inventory)

	if len(index) != 2 {
		t.Errorf("Expected 2 items in index, got %d", len(index))
	}
}

func TestBuildInventoryIndexWithBatch(t *testing.T) {
	inventory := []loader.InventoryItem{
		{GTIN: "12345678901234", BatchNumber: "BATCH001", Quantity: 100, Location: "A-01-01"},
		{GTIN: "12345678901234", BatchNumber: "BATCH002", Quantity: 200, Location: "A-01-01"}, // Same GTIN, different batch
	}

	index := buildInventoryIndexWithBatch(inventory)

	if len(index) != 2 {
		t.Errorf("Expected 2 items in index, got %d", len(index))
	}
}

func TestMatchResultStruct(t *testing.T) {
	result := MatchResult{
		Status: StatusMatched,
		Delta:  0,
	}

	if result.Status != StatusMatched {
		t.Errorf("Expected status Matched, got %s", result.Status)
	}
	if result.Delta != 0 {
		t.Errorf("Expected delta 0, got %d", result.Delta)
	}
}

func TestMatchStatusConstants(t *testing.T) {
	if StatusMatched != "matched" {
		t.Errorf("Expected StatusMatched to be 'matched'")
	}
	if StatusMissing != "missing" {
		t.Errorf("Expected StatusMissing to be 'missing'")
	}
	if StatusBatchMismatch != "batch_mismatch" {
		t.Errorf("Expected StatusBatchMismatch to be 'batch_mismatch'")
	}
	if StatusQtyMismatch != "qty_mismatch" {
		t.Errorf("Expected StatusQtyMismatch to be 'qty_mismatch'")
	}
	if StatusLocationMismatch != "location_mismatch" {
		t.Errorf("Expected StatusLocationMismatch to be 'location_mismatch'")
	}
}
