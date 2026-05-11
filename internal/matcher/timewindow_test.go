package matcher

import (
	"testing"
	"time"

	"gs1-code-offline-resolver/internal/loader"
)

func TestDetectTimeWindowDeltas(t *testing.T) {
	scanTime := time.Now()
	receivedTime := scanTime.Add(-2 * time.Hour) // 2 小时前

	matchResults := []MatchResult{
		{
			ScanRecord: &loader.ScanRecord{
				Code:     "12345678901234",
				ScanTime: scanTime,
			},
			MatchedInventory: &loader.InventoryItem{
				GTIN:         "12345678901234",
				ReceivedDate: receivedTime,
			},
		},
	}

	deltas := DetectTimeWindowDeltas(matchResults)

	if len(deltas) != 1 {
		t.Errorf("Expected 1 delta, got %d", len(deltas))
	}

	// scanTime (now) - receivedTime (2 hours ago) = +120 minutes
	if deltas[0].DeltaMinutes != 120 {
		t.Errorf("Expected delta 120 minutes, got %d", deltas[0].DeltaMinutes)
	}
}

func TestDetectTimeWindowDeltas_NoMatch(t *testing.T) {
	matchResults := []MatchResult{
		{
			ScanRecord: &loader.ScanRecord{
				Code:     "12345678901234",
				ScanTime: time.Now(),
			},
			MatchedInventory: nil, // 没有匹配的库存
		},
	}

	deltas := DetectTimeWindowDeltas(matchResults)

	if len(deltas) != 0 {
		t.Errorf("Expected 0 deltas for no match, got %d", len(deltas))
	}
}

func TestDetectTimeWindowDeltas_ZeroTimes(t *testing.T) {
	matchResults := []MatchResult{
		{
			ScanRecord: &loader.ScanRecord{
				Code: "12345678901234",
			},
			MatchedInventory: &loader.InventoryItem{
				GTIN: "12345678901234",
			},
		},
	}

	deltas := DetectTimeWindowDeltas(matchResults)

	if len(deltas) != 0 {
		t.Errorf("Expected 0 deltas for zero times, got %d", len(deltas))
	}
}

func TestGenerateReasons(t *testing.T) {
	reasons := generateReasons(120) // 扫码晚 2 小时

	if len(reasons) == 0 {
		t.Error("Expected some reasons for positive delta")
	}
}

func TestAbs(t *testing.T) {
	testCases := []struct {
		input    int
		expected int
	}{
		{5, 5},
		{-5, 5},
		{0, 0},
		{-100, 100},
	}

	for _, tc := range testCases {
		result := abs(tc.input)
		if result != tc.expected {
			t.Errorf("abs(%d) = %d, expected %d", tc.input, result, tc.expected)
		}
	}
}

func TestAnalyzeTimeDeltas(t *testing.T) {
	deltas := []TimeWindowDelta{
		{DeltaMinutes: 60},
		{DeltaMinutes: 120},
		{DeltaMinutes: -90},
	}

	analysis := AnalyzeTimeDeltas(deltas)

	if analysis["total_deltas"].(int) != 3 {
		t.Errorf("Expected total_deltas 3, got %v", analysis["total_deltas"])
	}
}

func TestAnalyzeTimeDeltas_Empty(t *testing.T) {
	deltas := []TimeWindowDelta{}

	analysis := AnalyzeTimeDeltas(deltas)

	if analysis["total_deltas"].(int) != 0 {
		t.Errorf("Expected total_deltas 0, got %v", analysis["total_deltas"])
	}
}

func TestTimeWindowDeltaStruct(t *testing.T) {
	delta := TimeWindowDelta{
		Field:           "test",
		DeltaMinutes:    100,
		PossibleReasons: []string{"reason1", "reason2"},
	}

	if delta.Field != "test" {
		t.Errorf("Expected Field 'test', got %s", delta.Field)
	}
	if delta.DeltaMinutes != 100 {
		t.Errorf("Expected DeltaMinutes 100, got %d", delta.DeltaMinutes)
	}
	if len(delta.PossibleReasons) != 2 {
		t.Errorf("Expected 2 reasons, got %d", len(delta.PossibleReasons))
	}
}
