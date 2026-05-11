package report

import (
	"testing"

	"gs1-code-offline-resolver/internal/matcher"
)

func TestNewReceiptReport(t *testing.T) {
	report := NewReceiptReport()
	if report == nil {
		t.Fatal("NewReceiptReport should not return nil")
	}
}

func TestCenterText(t *testing.T) {
	testCases := []struct {
		text     string
		width    int
		expected string
	}{
		{"test", 10, "   test   "},
		{"test", 9, "  test   "},
		{"test", 5, "test "},
		{"test", 4, "test"},
	}

	for _, tc := range testCases {
		result := centerText(tc.text, tc.width, " ")
		if result != tc.expected {
			t.Errorf("centerText(%s, %d) = %q, expected %q", tc.text, tc.width, result, tc.expected)
		}
	}
}

func TestDivider(t *testing.T) {
	result := divider("-", 10)
	if result != "----------" {
		t.Errorf("divider returned %q, expected %q", result, "----------")
	}
}

func TestTruncateString(t *testing.T) {
	testCases := []struct {
		input    string
		maxLen   int
		expected string
	}{
		{"test", 10, "test"},
		{"test", 4, "test"},
		{"test", 3, "t.."},
		{"1234567890", 8, "123456.."},
	}

	for _, tc := range testCases {
		result := truncateString(tc.input, tc.maxLen)
		if result != tc.expected {
			t.Errorf("truncateString(%s, %d) = %q, expected %q", tc.input, tc.maxLen, result, tc.expected)
		}
	}
}

func TestRepeatString(t *testing.T) {
	result := repeatString("ab", 3)
	if result != "ababab" {
		t.Errorf("repeatString returned %q, expected %q", result, "ababab")
	}
}

func TestReceiptReport_CalculateStats(t *testing.T) {
	report := NewReceiptReport()

	matchResults := []matcher.MatchResult{
		{Status: matcher.StatusMatched},
		{Status: matcher.StatusMatched},
		{Status: matcher.StatusMissing},
		{Status: matcher.StatusQtyMismatch},
	}

	stats := report.calculateReceiptStats(matchResults)

	if stats["total"] != 4 {
		t.Errorf("Expected total 4, got %d", stats["total"])
	}
	if stats["matched"] != 2 {
		t.Errorf("Expected matched 2, got %d", stats["matched"])
	}
}

func TestReceiptReport_GetStatusText(t *testing.T) {
	report := NewReceiptReport()

	testCases := []struct {
		status   matcher.MatchStatus
		expected string
	}{
		{matcher.StatusMatched, "[正常]"},
		{matcher.StatusMissing, "[缺失]"},
		{matcher.StatusBatchMismatch, "[批次]"},
		{matcher.StatusQtyMismatch, "[数量]"},
		{matcher.StatusLocationMismatch, "[位置]"},
	}

	for _, tc := range testCases {
		result := report.getReceiptStatusText(tc.status)
		if result != tc.expected {
			t.Errorf("getReceiptStatusText(%s) = %s, expected %s", tc.status, result, tc.expected)
		}
	}
}

func TestReceiptReport_GetSuggestion(t *testing.T) {
	report := NewReceiptReport()

	suggestion := report.getSuggestion(matcher.StatusMissing)
	if suggestion == "" {
		t.Error("getSuggestion should not return empty string for StatusMissing")
	}
}
