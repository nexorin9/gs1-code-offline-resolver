package parser

import (
	"bytes"
	"errors"
	"strconv"
	"time"
)

// 错误定义
var (
	ErrEmptyCode      = errors.New("code is empty")
	ErrInvalidGTIN    = errors.New("invalid GTIN check digit")
	ErrInvalidFormat  = errors.New("invalid GS1 format")
	ErrUnsupportedAI  = errors.New("unsupported application identifier")
	ErrVariableLength = errors.New("variable length field requires GS separator")
)

// GS1Code GS1 码解析结果
type GS1Code struct {
	RawCode      string
	GTIN         string
	BatchNumber  string
	ExpiryDate   time.Time
	SerialNumber string
	IsValid      bool
}

// ParseResult GS1 解析结果
type ParseResult struct {
	Code   string
	Fields map[string]string
	Error  error
}

// ParserError 解析错误
type ParserError struct {
	Code    string
	Message string
	Field   string
}

func (e *ParserError) Error() string {
	return "GS1 parse error [" + e.Code + "]: " + e.Message + " (field: " + e.Field + ")"
}

// AIRule AI 规则定义
type AIRule struct {
	Name       string
	Length     int
	IsVariable bool
	MaxLength  int
	Format     string
}

// GS1Parser GS1 解析器
type GS1Parser struct {
	aiRules map[string]*AIRule
	// 缓冲区复用，减少内存分配
	bufferPool map[int]*bytes.Buffer
}

// NewGS1Parser 创建 GS1 解析器
func NewGS1Parser() *GS1Parser {
	p := &GS1Parser{
		aiRules:    make(map[string]*AIRule),
		bufferPool: make(map[int]*bytes.Buffer),
	}
	p.initAIRules()
	return p
}

func (p *GS1Parser) initAIRules() {
	p.aiRules["01"] = &AIRule{Name: "GTIN", Length: 14, IsVariable: false, Format: "N14"}
	p.aiRules["02"] = &AIRule{Name: "CONTENT", Length: 14, IsVariable: false, Format: "N14"}
	p.aiRules["10"] = &AIRule{Name: "BATCH_NUMBER", Length: 0, IsVariable: true, MaxLength: 20, Format: "X20"}
	p.aiRules["11"] = &AIRule{Name: "PROD_DATE", Length: 6, IsVariable: false, Format: "N6"}
	p.aiRules["13"] = &AIRule{Name: "PACKING_DATE", Length: 6, IsVariable: false, Format: "N6"}
	p.aiRules["15"] = &AIRule{Name: "BEST_BEFORE", Length: 6, IsVariable: false, Format: "N6"}
	p.aiRules["17"] = &AIRule{Name: "EXPIRY", Length: 6, IsVariable: false, Format: "N6"}
	p.aiRules["21"] = &AIRule{Name: "SERIAL", Length: 0, IsVariable: true, MaxLength: 20, Format: "X20"}
	p.aiRules["30"] = &AIRule{Name: "COUNT", Length: 0, IsVariable: true, MaxLength: 8, Format: "N8"}
	p.aiRules["37"] = &AIRule{Name: "QUANTITY", Length: 0, IsVariable: true, MaxLength: 8, Format: "N8"}
}

// getBuffer 获取缓冲池中的缓冲区
func (p *GS1Parser) getBuffer(size int) *bytes.Buffer {
	if buf, ok := p.bufferPool[size]; ok {
		return buf
	}
	return &bytes.Buffer{}
}

// returnBuffer 归还缓冲区到缓冲池
func (p *GS1Parser) returnBuffer(buf *bytes.Buffer) {
	buf.Reset()
}

// Parse 解析单个 GS1 码（优化版本，减少字符串拷贝）
func (p *GS1Parser) Parse(code string) (*GS1Code, error) {
	if code == "" {
		return nil, &ParserError{Code: code, Message: ErrEmptyCode.Error(), Field: "code"}
	}

	result := &GS1Code{
		RawCode: code,
		IsValid: true,
	}

	cleanCode := p.stripParenthesesFast(code)
	parts := p.splitCodeFast(cleanCode)
	for _, part := range parts {
		if len(part) < 2 {
			continue
		}

		ai := part[:2]
		rule, ok := p.aiRules[ai]
		if !ok {
			continue
		}

		var value string
		if rule.IsVariable {
			if len(part) > 2 {
				value = part[2:]
			}
		} else {
			if len(part) >= 2+rule.Length {
				value = part[2 : 2+rule.Length]
			} else {
				continue
			}
		}

		switch rule.Name {
		case "GTIN":
			result.GTIN = value
			if !p.ValidateGTIN(value) {
				result.IsValid = false
			}
		case "BATCH_NUMBER":
			result.BatchNumber = value
		case "EXPIRY":
			parsed, err := p.parseDate(value)
			if err == nil {
				result.ExpiryDate = parsed
			}
		case "SERIAL":
			result.SerialNumber = value
		}
	}

	return result, nil
}

// stripParenthesesFast 快速去除括号（避免内存分配）
func (p *GS1Parser) stripParenthesesFast(code string) string {
	result := make([]byte, 0, len(code))
	for i := 0; i < len(code); i++ {
		if code[i] != '(' && code[i] != ')' {
			result = append(result, code[i])
		}
	}
	return string(result)
}

// splitCodeFast 快速分割代码
func (p *GS1Parser) splitCodeFast(code string) []string {
	var parts []string
	i := 0

	for i < len(code) {
		if i+2 > len(code) {
			break
		}

		ai := code[i : i+2]
		rule, ok := p.aiRules[ai]
		if !ok {
			i++
			continue
		}

		start := i
		i += 2

		if rule.IsVariable {
			end := i
			for end < len(code) {
				if end+2 <= len(code) {
					if _, ok := p.aiRules[code[end:end+2]]; ok {
						break
					}
				}
				end++
			}
			parts = append(parts, code[start:end])
			i = end
		} else {
			end := i + rule.Length
			if end > len(code) {
				end = len(code)
			}
			parts = append(parts, code[start:end])
			i = start + 2 + rule.Length
		}
	}

	return parts
}

// parseDate 解析日期
func (p *GS1Parser) parseDate(value string) (time.Time, error) {
	if len(value) != 6 {
		return time.Time{}, ErrInvalidFormat
	}

	year, _ := strconv.Atoi(value[:2])
	month, _ := strconv.Atoi(value[2:4])
	day, _ := strconv.Atoi(value[4:6])

	if year < 50 {
		year += 2000
	} else {
		year += 1900
	}

	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC), nil
}

// ParseMultiAI 解析多个 AI
func (p *GS1Parser) ParseMultiAI(code string) ([]ParseResult, error) {
	if code == "" {
		return nil, &ParserError{Code: code, Message: ErrEmptyCode.Error(), Field: "code"}
	}

	results := []ParseResult{}
	cleanCode := p.stripParenthesesFast(code)
	parts := p.splitCodeFast(cleanCode)

	for _, part := range parts {
		if len(part) < 2 {
			continue
		}

		ai := part[:2]
		rule, ok := p.aiRules[ai]
		if !ok {
			continue
		}

		var value string
		if rule.IsVariable {
			value = part[2:]
		} else {
			value = part[2 : 2+rule.Length]
		}

		fields := make(map[string]string)
		fields["ai"] = ai
		fields["name"] = rule.Name
		fields["value"] = value

		results = append(results, ParseResult{
			Code:   part,
			Fields: fields,
			Error:  nil,
		})
	}

	return results, nil
}

// DetectAI 检测 AI
func (p *GS1Parser) DetectAI(code string) (string, string, error) {
	if len(code) < 2 {
		return "", "", ErrInvalidFormat
	}

	ai := code[:2]
	if _, ok := p.aiRules[ai]; !ok {
		return "", "", ErrUnsupportedAI
	}

	remaining := ""
	if len(code) > 2 {
		remaining = code[2:]
	}

	return ai, remaining, nil
}

// ValidateGTIN 验证 GTIN 校验位
func (p *GS1Parser) ValidateGTIN(gtin string) bool {
	if len(gtin) != 8 && len(gtin) != 12 && len(gtin) != 13 && len(gtin) != 14 {
		return false
	}

	digits := make([]int, len(gtin))
	for i, c := range gtin {
		d, err := strconv.Atoi(string(c))
		if err != nil {
			return false
		}
		digits[i] = d
	}

	sum := 0
	multiplier := 3

	for i := len(digits) - 2; i >= 0; i-- {
		sum += digits[i] * multiplier
		if multiplier == 3 {
			multiplier = 1
		} else {
			multiplier = 3
		}
	}

	checkDigit := (10 - (sum % 10)) % 10

	return checkDigit == digits[len(digits)-1]
}

// stripParentheses 去除括号（兼容旧名）
func (p *GS1Parser) stripParentheses(code string) string {
	return p.stripParenthesesFast(code)
}

// splitCode 分割代码（兼容旧名）
func (p *GS1Parser) splitCode(code string) []string {
	return p.splitCodeFast(code)
}

// CalculateCheckDigit 计算校验位
func CalculateCheckDigit(base string) string {
	digits := make([]int, len(base))
	for i, c := range base {
		d, _ := strconv.Atoi(string(c))
		digits[i] = d
	}

	sum := 0
	multiplier := 3

	for i := len(digits) - 1; i >= 0; i-- {
		sum += digits[i] * multiplier
		if multiplier == 3 {
			multiplier = 1
		} else {
			multiplier = 3
		}
	}

	checkDigit := (10 - (sum % 10)) % 10
	return strconv.Itoa(checkDigit)
}
