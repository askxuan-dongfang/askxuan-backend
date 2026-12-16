package types

import (
	"encoding/json"
	"github.com/askxuan/ai-service/internal/reportdoc"

	"github.com/askxuan/ai-service/internal/platformcatalog"
)

// AISkill AI 问事技能
type AISkill struct {
	Id           int64           `json:"id"`
	Code         string          `json:"code"`
	Category     string          `json:"category"`
	Name         string          `json:"name"`
	Version      string          `json:"version"`
	Description  string          `json:"description"`
	Icon         string          `json:"icon"`
	SourceType   string          `json:"sourceType"`
	SourceRef    string          `json:"sourceRef"`
	InputSchema  json.RawMessage `json:"inputSchema"`
	Capabilities json.RawMessage `json:"capabilities"`
	RiskLevel    string          `json:"riskLevel"`
	SortOrder    int             `json:"sortOrder"`
	Status       string          `json:"status"`
	CreatedAt    string          `json:"createdAt"`
}

// SkillListReq 技能列表请求
type SkillListReq struct {
	Status string `form:"status,optional"`
}

// SkillListResp 技能列表响应
type SkillListResp struct {
	List []AISkill `json:"list"`
}

// IdResp 通用 ID 响应
type IdResp struct {
	Id int64 `json:"id"`
}

// AISession 对话会话
type AISession struct {
	Id            int64  `json:"id"`
	SessionNo     string `json:"sessionNo"`
	UserId        string `json:"userId"`
	SkillCode     string `json:"skillCode"`
	SelectionMode string `json:"selectionMode"`
	SkillVersion  string `json:"skillVersion"`
	Title         string `json:"title"`
	Status        string `json:"status"` // active/closed
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

// SessionCreateReq 创建会话请求
type SessionCreateReq struct {
	ChartIDs    []int64                `json:"chartIds,optional"`
	WebSearch   bool                   `json:"webSearch,optional"`
	Model       string                 `json:"model,optional"`
	UserId      string                 `json:"userId,optional"`
	SkillCode   string                 `json:"skillCode,optional"`
	Question    string                 `json:"question,optional"`
	Inputs      map[string]interface{} `json:"inputs,optional"`
	Attachments []AIImageAttachment    `json:"attachments,optional"`
}

// SessionCreateResp 创建会话响应
type SessionCreateResp struct {
	Id        int64  `json:"id"`
	SessionNo string `json:"sessionNo"`
	SkillCode string `json:"skillCode"`
	Status    string `json:"status"`
	MessageId int64  `json:"messageId"`
}

// SessionListReq 会话列表请求
type SessionListReq struct {
	UserId string `form:"userId,optional"`
	Status string `form:"status,optional"`
	Page   int    `form:"page,default=1"`
	Size   int    `form:"size,default=20"`
}

// SessionListResp 会话列表响应
type SessionListResp struct {
	Total int64       `json:"total"`
	List  []AISession `json:"list"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
}

// SessionDetailReq 会话详情请求
type SessionDetailReq struct {
	Id     int64  `path:"id"`
	UserId string `form:"userId,optional"`
}

// AIMessage 对话消息
type AIAgentState struct {
	Charts          []reportdoc.Block           `json:"charts,omitempty"`
	MemoryCount     int                         `json:"memoryCount,omitempty"`
	References      json.RawMessage             `json:"references,omitempty"`
	Context         json.RawMessage             `json:"context,omitempty"`
	Runtime         string                      `json:"runtime"`
	ModelCalls      int                         `json:"modelCalls"`
	ToolCalls       int                         `json:"toolCalls"`
	Clarification   json.RawMessage             `json:"clarification,omitempty"`
	Recommendations []platformcatalog.Candidate `json:"recommendations,omitempty"`
}

type AIPlatformCapabilitiesResp struct {
	Version int64                        `json:"version"`
	List    []platformcatalog.Capability `json:"list"`
}

func AssistantAgentState(inputJSON string) *AIAgentState {
	var state struct {
		Agent *AIAgentState `json:"_agent"`
	}
	if json.Unmarshal([]byte(inputJSON), &state) != nil {
		return nil
	}
	return state.Agent
}

type AIMessage struct {
	Agent            *AIAgentState          `json:"agent,omitempty"`
	Id               int64                  `json:"id"`
	SessionId        int64                  `json:"sessionId"`
	Role             string                 `json:"role"` // user/assistant
	Content          string                 `json:"content"`
	Inputs           map[string]interface{} `json:"inputs,omitempty"`
	Attachments      []AIImageAttachment    `json:"attachments,omitempty"`
	RunId            int64                  `json:"runId"`
	ToolTraceCount   int                    `json:"toolTraceCount"`
	Tokens           int                    `json:"tokens"`
	PromptTokens     int                    `json:"promptTokens"`
	CompletionTokens int                    `json:"completionTokens"`
	Provider         string                 `json:"provider"`
	Model            string                 `json:"model"`
	CostMicros       int64                  `json:"costMicros"`
	FinishReason     string                 `json:"finishReason"`
	Status           string                 `json:"status"`
	Stage            string                 `json:"stage"`
	ErrorMessage     string                 `json:"errorMessage"`
	Retryable        bool                   `json:"retryable"`
	CreatedAt        string                 `json:"createdAt"`
}

// SessionDetailResp 会话详情响应（含消息列表）
type SessionDetailResp struct {
	Session  AISession   `json:"session"`
	Messages []AIMessage `json:"messages"`
}

// MessageListReq 会话消息列表请求
type MessageListReq struct {
	Id     int64  `path:"id"`
	UserId string `form:"userId,optional"`
	Page   int    `form:"page,default=1"`
	Size   int    `form:"size,default=20"`
}

// MessageListResp 会话消息列表响应
type MessageListResp struct {
	Total int64       `json:"total"`
	List  []AIMessage `json:"list"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
}

// SessionDeleteReq 关闭会话请求
type SessionDeleteReq struct {
	Id     int64  `path:"id"`
	UserId string `form:"userId,optional"`
}

// MessageSendReq 发送问事消息请求
type MessageSendReq struct {
	ChartIDs        []int64                `json:"chartIds,optional"`
	CompareReportID int64                  `json:"compareReportId,optional"`
	WebSearch       bool                   `json:"webSearch,optional"`
	Model           string                 `json:"model,optional"`
	Id              int64                  `path:"id"` // 会话 ID
	UserId          string                 `json:"userId,optional"`
	Content         string                 `json:"content"`
	Inputs          map[string]interface{} `json:"inputs,optional"`
	Attachments     []AIImageAttachment    `json:"attachments,optional"`
}

// MessageSendResp 发送消息响应（异步处理，返回受理状态）
type MessageSendResp struct {
	SessionId int64  `json:"sessionId"`
	MessageId int64  `json:"messageId"`
	Status    string `json:"status"` // pending/completed
}

type MessageRetryReq struct {
	Id        int64  `path:"id"`
	MessageId int64  `path:"messageId"`
	UserId    string `json:"userId,optional"`
}

type MessageStreamReq struct {
	Id        int64  `path:"id"`
	MessageId int64  `path:"messageId"`
	UserId    string `form:"userId,optional"`
}

type UsageSummaryReq struct {
	SessionID int64  `form:"sessionId,optional"`
	UserId    string `form:"userId,optional"`
}

type UsageSummaryResp struct {
	PointPrice      int   `json:"pointPrice"`
	PointCredits    int64 `json:"pointCredits"`
	ReportLimit     int   `json:"reportLimit"`
	ReportUsed      int   `json:"reportUsed"`
	FreePaused      bool  `json:"freePaused"`
	ResetAt         int64 `json:"resetAt"`
	MinuteRequests  int   `json:"minuteRequests"`
	MinuteLimit     int   `json:"minuteLimit"`
	DailyRequests   int   `json:"dailyRequests"`
	DailyLimit      int   `json:"dailyLimit"`
	DailyTokens     int64 `json:"dailyTokens"`
	DailyCostMicros int64 `json:"dailyCostMicros"`
}

type AIImageAttachment struct {
	MediaId     int64  `json:"mediaId"`
	URL         string `json:"url"`
	ContentType string `json:"contentType"`
	Width       int    `json:"width,optional"`
	Height      int    `json:"height,optional"`
}

type MessageTraceReq struct {
	Id        int64  `path:"id"`
	MessageId int64  `path:"messageId"`
	UserId    string `form:"userId,optional"`
}

type AIToolTrace struct {
	Id            int64                  `json:"id"`
	Server        string                 `json:"server"`
	Tool          string                 `json:"tool"`
	Arguments     map[string]interface{} `json:"arguments"`
	ResultSummary string                 `json:"resultSummary"`
	Status        string                 `json:"status"`
	LatencyMs     int                    `json:"latencyMs"`
	ErrorMessage  string                 `json:"errorMessage"`
}

type MessageTraceResp struct {
	RunId           int64         `json:"runId"`
	RunNo           string        `json:"runNo"`
	SkillCode       string        `json:"skillCode"`
	SkillVersion    string        `json:"skillVersion"`
	SelectionMode   string        `json:"selectionMode"`
	Status          string        `json:"status"`
	Stage           string        `json:"stage"`
	Provider        string        `json:"provider"`
	Model           string        `json:"model"`
	ReasoningTokens int           `json:"reasoningTokens"`
	Tools           []AIToolTrace `json:"tools"`
}
