package parser

import (
	"testing"
	"time"
)

func TestGS1CodeStruct(t *testing.T) {
	code := GS1Code{
		RawCode:      "(01)12345678901234(10)BATCH001(17)251231(21)SERIAL123",
		GTIN:         "12345678901234",
		BatchNumber:  "BATCH001",
		ExpiryDate:   time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		SerialNumber: "SERIAL123",
		IsValid:      true,
	}

	if code.RawCode == "" {
		t.Error("RawCode should not be empty")
	}
	if code.GTIN != "12345678901234" {
		t.Errorf("Expected GTIN 12345678901234, got %s", code.GTIN)
	}
	if !code.IsValid {
		t.Error("IsValid should be true")
	}
}

func TestParseResultStruct(t *testing.T) {
	result := ParseResult{
		Code: "(01)12345678901234",
		Fields: map[string]string{
			"ai":    "01",
			"name":  "GTIN",
			"value": "12345678901234",
		},
		Error: nil,
	}

	if result.Code != "(01)12345678901234" {
		t.Errorf("Expected Code (01)12345678901234, got %s", result.Code)
	}
	if result.Fields["ai"] != "01" {
		t.Errorf("Expected AI 01, got %s", result.Fields["ai"])
	}
	if result.Error != nil {
		t.Error("Error should be nil")
	}
}

func TestParserErrorStruct(t *testing.T) {
	err := &ParserError{
		Code:    "INVALID",
		Message: "invalid GTIN",
		Field:   "GTIN",
	}

	if err.Error() != "GS1 parse error [INVALID]: invalid GTIN (field: GTIN)" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestNewGS1Parser(t *testing.T) {
	parser := NewGS1Parser()
	if parser == nil {
		t.Fatal("NewGS1Parser should not return nil")
	}
	if len(parser.aiRules) == 0 {
		t.Error("aiRules should be initialized")
	}
}

func TestValidateGTIN(t *testing.T) {
	parser := NewGS1Parser()

	testCases := []struct {
		gtin  string
		valid bool
	}{
		{"5901234123457", true},  // Known valid GTIN-13
		{"1234567890123", false}, // Invalid check digit
		{"12345678", false},      // Too short
		{"23456789012", false},   // Invalid check digit (GTIN-12)
	}

	for _, tc := range testCases {
		result := parser.ValidateGTIN(tc.gtin)
		if result != tc.valid {
			t.Errorf("ValidateGTIN(%s) = %v, expected %v", tc.gtin, result, tc.valid)
		}
	}
}

func TestParseGTIN(t *testing.T) {
	parser := NewGS1Parser()

	code := "(01)12345678901234"
	result, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if result.GTIN != "12345678901234" {
		t.Errorf("Expected GTIN 12345678901234, got %s", result.GTIN)
	}
}

func TestParseBatchNumber(t *testing.T) {
	parser := NewGS1Parser()

	code := "(10)BATCH123"
	result, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if result.BatchNumber != "BATCH123" {
		t.Errorf("Expected BatchNumber BATCH123, got %s", result.BatchNumber)
	}
}

func TestParseExpiryDate(t *testing.T) {
	parser := NewGS1Parser()

	code := "(17)251231"
	result, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	expected := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	if !result.ExpiryDate.Equal(expected) {
		t.Errorf("Expected ExpiryDate %v, got %v", expected, result.ExpiryDate)
	}
}

func TestParseMultiAI(t *testing.T) {
	parser := NewGS1Parser()

	code := "(01)12345678901234(10)BATCH123(17)251231"
	results, err := parser.ParseMultiAI(code)
	if err != nil {
		t.Fatalf("ParseMultiAI failed: %v", err)
	}

	if len(results) < 3 {
		t.Errorf("Expected at least 3 parse results, got %d", len(results))
	}

	found := make(map[string]bool)
	for _, r := range results {
		found[r.Fields["name"]] = true
	}

	if !found["GTIN"] {
		t.Error("Expected to find GTIN in results")
	}
	if !found["BATCH_NUMBER"] {
		t.Error("Expected to find BATCH_NUMBER in results")
	}
	if !found["EXPIRY"] {
		t.Error("Expected to find EXPIRY in results")
	}
}

func TestDetectAI(t *testing.T) {
	parser := NewGS1Parser()

	ai, remaining, err := parser.DetectAI("0112345678901234")
	if err != nil {
		t.Fatalf("DetectAI failed: %v", err)
	}

	if ai != "01" {
		t.Errorf("Expected AI 01, got %s", ai)
	}
	if remaining != "12345678901234" {
		t.Errorf("Expected remaining 12345678901234, got %s", remaining)
	}
}

func TestEmptyCode(t *testing.T) {
	parser := NewGS1Parser()

	_, err := parser.Parse("")
	if err == nil {
		t.Error("Expected error for empty code")
	}

	_, err = parser.ParseMultiAI("")
	if err == nil {
		t.Error("Expected error for empty code in ParseMultiAI")
	}
}

func TestCalculateCheckDigit(t *testing.T) {
	result := CalculateCheckDigit("1234567890123")
	t.Logf("CalculateCheckDigit(1234567890123) = %s", result)
}

func TestSplitCode(t *testing.T) {
	parser := NewGS1Parser()
	cleanCode := parser.stripParentheses("(01)12345678901234(10)BATCH123(17)251231")
	t.Logf("Clean code: %s", cleanCode)
	t.Logf("Length: %d", len(cleanCode))

	parts := parser.splitCode(cleanCode)
	t.Logf("Parts count: %d", len(parts))
	for i, p := range parts {
		t.Logf("Part %d: [%s] (len=%d)", i, p, len(p))
	}
}

func TestFullCodeParsing(t *testing.T) {
	parser := NewGS1Parser()

	code := "(01)12345678901234(10)BATCH123(17)251231"
	result, err := parser.Parse(code)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	t.Logf("GTIN: %s", result.GTIN)
	t.Logf("Batch: %s", result.BatchNumber)
	t.Logf("Serial: %s", result.SerialNumber)

	if result.GTIN != "12345678901234" {
		t.Errorf("Expected GTIN 12345678901234, got %s", result.GTIN)
	}
	if result.BatchNumber != "BATCH123" {
		t.Errorf("Expected BatchNumber BATCH123, got %s", result.BatchNumber)
	}
}
