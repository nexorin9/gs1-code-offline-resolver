package report

import (
	"testing"

	"gs1-code-offline-resolver/internal/matcher"
)

func TestNewConsoleReport(t *testing.T) {
	config := &ReportConfig{
		ShowDetails: true,
		ColorOutput: true,
		SortBy:      "status",
	}

	report := NewConsoleReport(config)
	if report == nil {
		t.Fatal("NewConsoleReport should not return nil")
	}
	if report.config != config {
		t.Error("config should be set correctly")
	}
}

func TestNewConsoleReport_DefaultConfig(t *testing.T) {
	report := NewConsoleReport(nil)
	if report == nil {
		t.Fatal("NewConsoleReport should not return nil with nil config")
	}
	if report.config == nil {
		t.Error("config should not be nil")
	}
	if !report.config.ColorOutput {
		t.Error("default config should have ColorOutput true")
	}
}

func TestCalculateStats(t *testing.T) {
	report := NewConsoleReport(nil)

	matchResults := []matcher.MatchResult{
		{Status: matcher.StatusMatched},
		{Status: matcher.StatusMatched},
		{Status: matcher.StatusMissing},
		{Status: matcher.StatusQtyMismatch},
	}

	stats := report.calculateStats(matchResults)

	if stats["total"] != 4 {
		t.Errorf("Expected total 4, got %d", stats["total"])
	}
	if stats["matched"] != 2 {
		t.Errorf("Expected matched 2, got %d", stats["matched"])
	}
	if stats["missing"] != 1 {
		t.Errorf("Expected missing 1, got %d", stats["missing"])
	}
	if stats["mismatch"] != 1 {
		t.Errorf("Expected mismatch 1, got %d", stats["mismatch"])
	}
}

func TestCalculateStats_Empty(t *testing.T) {
	report := NewConsoleReport(nil)

	stats := report.calculateStats([]matcher.MatchResult{})

	if stats["total"] != 0 {
		t.Errorf("Expected total 0, got %d", stats["total"])
	}
}

func TestGetStatusText(t *testing.T) {
	report := NewConsoleReport(nil)

	testCases := []struct {
		status   matcher.MatchStatus
		expected string
	}{
		{matcher.StatusMatched, "正常"},
		{matcher.StatusMissing, "缺失"},
		{matcher.StatusBatchMismatch, "批次不匹配"},
		{matcher.StatusQtyMismatch, "数量差异"},
		{matcher.StatusLocationMismatch, "位置差异"},
	}

	for _, tc := range testCases {
		result := report.getStatusText(tc.status)
		if result != tc.expected {
			t.Errorf("getStatusText(%s) = %s, expected %s", tc.status, result, tc.expected)
		}
	}
}

func TestGetStatusColor(t *testing.T) {
	report := NewConsoleReport(nil)

	testCases := []struct {
		status   matcher.MatchStatus
		expected int
	}{
		{matcher.StatusMatched, 32},
		{matcher.StatusMissing, 31},
		{matcher.StatusBatchMismatch, 33},
		{matcher.StatusQtyMismatch, 33},
		{matcher.StatusLocationMismatch, 33},
	}

	for _, tc := range testCases {
		result := report.getStatusColor(tc.status)
		if result != tc.expected {
			t.Errorf("getStatusColor(%s) = %d, expected %d", tc.status, result, tc.expected)
		}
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
	}

	for _, tc := range testCases {
		result := abs(tc.input)
		if result != tc.expected {
			t.Errorf("abs(%d) = %d, expected %d", tc.input, result, tc.expected)
		}
	}
}

func TestColorText(t *testing.T) {
	report := &ConsoleReport{config: &ReportConfig{ColorOutput: true}}

	result := report.colorText("test", 32)
	if result == "" {
		t.Error("colorText should not return empty string")
	}
}

func TestColorText_NoColor(t *testing.T) {
	report := &ConsoleReport{config: &ReportConfig{ColorOutput: false}}

	result := report.colorText("test", 32)
	if result != "test" {
		t.Errorf("colorText with ColorOutput=false should return original text, got %s", result)
	}
}
