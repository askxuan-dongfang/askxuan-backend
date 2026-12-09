package config

import (
	"encoding/json"
	"github.com/askxuan/ai-service/internal/websearch"
	"os"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/rest"
)

// MySQLConf MySQL 连接配置
type MySQLConf struct {
	DataSource string
}

// Config ai 服务配置
type Config struct {
	rest.RestConf
	Auth  struct{ AccessSecret string }
	MySQL MySQLConf
	AI    AIConf
}

type AIConf struct {
	WebSearch           websearch.Config `json:",optional"`
	ComplexOutputTokens int              `json:",optional"`
	ContextWindow       int              `json:",optional"`
	TaskTimeoutSeconds  int              `json:",optional"`

	HarnessEnabled       bool `json:",optional"`
	Provider             string
	BaseURL              string
	APIKey               string `json:",optional"`
	Model                string
	ReportModel          string `json:",optional"`
	VisionModel          string
	ThinkingEnabled      bool
	ReasoningEffort      string
	MinuteRequestLimit   int
	DailyRequestLimit    int
	MaxInputChars        int
	MaxHistoryMessages   int
	MaxOutputTokens      int
	InputCostPerMillion  float64
	OutputCostPerMillion float64
	BlockedTerms         []string `json:",optional"`
	AllowedImageHosts    []string `json:",optional"`
	ImageMaxBytes        int
	DeepSeekPricing      DeepSeekPricingConf
	ModelPricing         map[string]DeepSeekPricingConf `json:",optional"`
	MCP                  MCPConf
}

type DeepSeekPricingConf struct {
	Enabled                    bool
	CacheHitOffPeakPerMillion  float64
	CacheMissOffPeakPerMillion float64
	OutputOffPeakPerMillion    float64
	PeakMultiplier             float64
}

type MCPConf struct {
	Enabled bool
	BaseURL string
	Timeout int
}

func (c AIConf) Runtime() AIConf {
	c.WebSearch.Provider = envString("AI_WEB_SEARCH_PROVIDER", c.WebSearch.Provider)
	c.WebSearch.APIKey = envString("AI_WEB_SEARCH_API_KEY", c.WebSearch.APIKey)
	c.ComplexOutputTokens = envInt("AI_COMPLEX_OUTPUT_TOKENS", c.ComplexOutputTokens, 16384)
	c.ContextWindow = envInt("AI_CONTEXT_WINDOW", c.ContextWindow, 1048576)
	c.TaskTimeoutSeconds = envInt("AI_TASK_TIMEOUT_SECONDS", c.TaskTimeoutSeconds, 180)
	c.Provider = envString("AI_PROVIDER", c.Provider)
	c.BaseURL = envString("AI_BASE_URL", c.BaseURL)
	c.HarnessEnabled = envBool("AI_HARNESS_ENABLED", true)
	c.APIKey = envString("AI_API_KEY", c.APIKey)
	c.Model = envString("AI_MODEL", c.Model)
	c.ReportModel = envString("AI_REPORT_MODEL", c.ReportModel)
	c.VisionModel = envString("AI_VISION_MODEL", c.VisionModel)
	c.ThinkingEnabled = envBool("AI_THINKING_ENABLED", c.ThinkingEnabled)
	c.ReasoningEffort = envString("AI_REASONING_EFFORT", c.ReasoningEffort)
	c.MinuteRequestLimit = envInt("AI_MINUTE_REQUEST_LIMIT", c.MinuteRequestLimit, 12)
	c.DailyRequestLimit = envInt("AI_DAILY_REQUEST_LIMIT", c.DailyRequestLimit, 100)
	c.MaxInputChars = envInt("AI_MAX_INPUT_CHARS", c.MaxInputChars, 20000)
	c.MaxHistoryMessages = envInt("AI_MAX_HISTORY_MESSAGES", c.MaxHistoryMessages, 30)
	c.MaxOutputTokens = envInt("AI_MAX_OUTPUT_TOKENS", c.MaxOutputTokens, 8192)
	c.InputCostPerMillion = envFloat("AI_INPUT_COST_PER_MILLION", c.InputCostPerMillion)
	c.OutputCostPerMillion = envFloat("AI_OUTPUT_COST_PER_MILLION", c.OutputCostPerMillion)
	if raw := strings.TrimSpace(os.Getenv("AI_BLOCKED_TERMS")); raw != "" {
		c.BlockedTerms = splitTerms(raw)
	}
	if raw := strings.TrimSpace(os.Getenv("AI_ALLOWED_IMAGE_HOSTS")); raw != "" {
		c.AllowedImageHosts = splitTerms(raw)
	}
	c.ImageMaxBytes = envInt("AI_IMAGE_MAX_BYTES", c.ImageMaxBytes, 8<<20)
	if raw := os.Getenv("AI_MODEL_PRICING"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &c.ModelPricing); err != nil {
			panic("AI_MODEL_PRICING is invalid JSON")
		}
	}
	c.DeepSeekPricing.Enabled = envBool("AI_DEEPSEEK_PRICING_ENABLED", c.DeepSeekPricing.Enabled)
	c.DeepSeekPricing.CacheHitOffPeakPerMillion = envFloat("AI_DEEPSEEK_CACHE_HIT_OFFPEAK", c.DeepSeekPricing.CacheHitOffPeakPerMillion)
	c.DeepSeekPricing.CacheMissOffPeakPerMillion = envFloat("AI_DEEPSEEK_CACHE_MISS_OFFPEAK", c.DeepSeekPricing.CacheMissOffPeakPerMillion)
	c.DeepSeekPricing.OutputOffPeakPerMillion = envFloat("AI_DEEPSEEK_OUTPUT_OFFPEAK", c.DeepSeekPricing.OutputOffPeakPerMillion)
	c.DeepSeekPricing.PeakMultiplier = envFloat("AI_DEEPSEEK_PEAK_MULTIPLIER", c.DeepSeekPricing.PeakMultiplier)
	c.MCP.Enabled = envBool("AI_MCP_ENABLED", c.MCP.Enabled)
	c.MCP.BaseURL = envString("AI_MCP_BASE_URL", c.MCP.BaseURL)
	c.MCP.Timeout = envInt("AI_MCP_TIMEOUT_SECONDS", c.MCP.Timeout, 10)
	return c
}

func envString(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, value, fallback int) int {
	if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			return parsed
		}
	}
	if value > 0 {
		return value
	}
	return fallback
}

func envFloat(key string, fallback float64) float64 {
	if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil && parsed >= 0 {
			return parsed
		}
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func splitTerms(raw string) []string {
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if term := strings.TrimSpace(part); term != "" {
			result = append(result, term)
		}
	}
	return result
}
