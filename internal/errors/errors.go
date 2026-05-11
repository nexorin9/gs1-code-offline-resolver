package errors

import "errors"

// 自定义错误类型定义

// ErrInvalidCode 无效的 GS1 码
var ErrInvalidCode = errors.New("invalid GS1 code")

// ErrFileNotFound 文件未找到
var ErrFileNotFound = errors.New("file not found")

// ErrParsingFailed 解析失败
var ErrParsingFailed = errors.New("parsing failed")

// ErrFileFormatError 文件格式错误
var ErrFileFormatError = errors.New("file format error")

// ErrDataNotFound 数据未找到
var ErrDataNotFound = errors.New("data not found")

// ErrMappingNotFound 映射关系未找到
var ErrMappingNotFound = errors.New("mapping not found")

// ErrInvalidConfig 配置文件无效
var ErrInvalidConfig = errors.New("invalid configuration")

// FileNotFoundError 文件未找到错误（带文件名）
type FileNotFoundError struct {
	FileName string
}

func (e *FileNotFoundError) Error() string {
	return "file not found: " + e.FileName
}

func (e *FileNotFoundError) Unwrap() error {
	return ErrFileNotFound
}

// ParseError 解析错误（带位置信息）
type ParseError struct {
	Code    string
	Message string
	Field   string
}

func (e *ParseError) Error() string {
	return "parse error [" + e.Code + "]: " + e.Message + " (field: " + e.Field + ")"
}

func (e *ParseError) Unwrap() error {
	return ErrParsingFailed
}

// MappingError 映射错误
type MappingError struct {
	Code   string
	Reason string
}

func (e *MappingError) Error() string {
	return "mapping error for code " + e.Code + ": " + e.Reason
}

func (e *MappingError) Unwrap() error {
	return ErrMappingNotFound
}

// ConfigError 配置错误
type ConfigError struct {
	Key   string
	Value string
}

func (e *ConfigError) Error() string {
	return "configuration error: " + e.Key + " = " + e.Value + " is invalid"
}

func (e *ConfigError) Unwrap() error {
	return ErrInvalidConfig
}
