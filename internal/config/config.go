package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 配置结构
type Config struct {
	LogLevel          string `yaml:"log_level"`           // 日志级别: DEBUG, INFO, WARN, ERROR
	DefaultOutput     string `yaml:"default_output"`      // 默认输出格式
	DeltaThreshold    int    `yaml:"delta_threshold"`     // 差异阈值
	TimeWindowMinutes int    `yaml:"time_window_minutes"` // 时间窗分钟数
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() *Config {
	return &Config{
		LogLevel:          "INFO",
		DefaultOutput:     "console",
		DeltaThreshold:    0,
		TimeWindowMinutes: 60,
	}
}

// LoadConfig 加载配置文件
func LoadConfig(filePath string) (*Config, error) {
	if filePath == "" {
		// 尝试默认路径
		defaultPaths := []string{
			"./config.yaml",
			"./config.yml",
			"./config.json",
			"~/.gs1-resolver.yaml",
			"~/.gs1-resolver.yml",
		}

		for _, path := range defaultPaths {
			if _, err := os.Stat(path); err == nil {
				filePath = path
				break
			}
		}

		if filePath == "" {
			return GetDefaultConfig(), nil
		}
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// 应用环境变量覆盖
	config.applyEnvOverrides()

	return &config, nil
}

// applyEnvOverrides 应用环境变量覆盖
func (c *Config) applyEnvOverrides() {
	if logLevel := os.Getenv("GS1_RESOLVER_LOG_LEVEL"); logLevel != "" {
		c.LogLevel = logLevel
	}
	if output := os.Getenv("GS1_RESOLVER_OUTPUT"); output != "" {
		c.DefaultOutput = output
	}
}
