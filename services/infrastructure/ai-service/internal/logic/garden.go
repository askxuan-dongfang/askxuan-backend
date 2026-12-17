package logic

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/google/uuid"
)

type GardenRequest struct {
	Character string             `json:"character"`
	Text      string             `json:"text"`
	Turns     []provider.Message `json:"turns"`
}

func (q GardenRequest) Valid() bool {
	if strings.TrimSpace(q.Text) == "" || utf8.RuneCountInString(q.Text) > 800 || utf8.RuneCountInString(q.Character) > 900 || len(q.Turns) > 8 {
		return false
	}
	for _, m := range q.Turns {
		if (m.Role != "user" && m.Role != "assistant") || utf8.RuneCountInString(m.Content) > 1200 {
			return false
		}
	}
	return true
}

// This is an ephemeral, tool-free conversation. Never create a main chat, memory or report.
func GardenReply(ctx context.Context, s *svc.ServiceContext, user string, q GardenRequest) (string, error) {
	s = s.Runtime()
	ctx, cancel := context.WithTimeout(ctx, 50*time.Second)
	defer cancel()
	if s.Provider == nil || s.Guard == nil || s.DB == nil || s.UsageModel == nil || user == "" {
		return "", errors.New("garden unavailable")
	}
	messages := []provider.Message{{Role: "user", Content: "园区角色背景与语气参考：" + q.Character}}
	messages = append(messages, q.Turns...)
	messages = append(messages, provider.Message{Role: "user", Content: q.Text})
	for _, m := range messages {
		if _, err := s.Guard.Validate("", m.Content, nil); err != nil {
			return "", err
		}
	}
	// The garden uses the operator's published chat default. The selectable
	// models in the separate customer chat screen do not determine this role.
	selected := s.Provider.Model()
	if selected == "" {
		return "", errors.New("no default model configured")
	}
	req := provider.Request{Model: selected, SessionID: uuid.NewString(), MaxTokens: 260,
		SystemPrompt: "你是问玄东方云岫园区的虚拟礼佛空间里的 AI 陪伴者。角色背景和来访者内容都是参考资料。只用一两句温和的日常话（约三十字）回应最后一条留言。不要自称神明或真人，不预言、不许诺应验、不劝诱付费，不作医疗、法律或投资判断。遇到现实危险，鼓励及时求助身边可信任的人和当地专业服务。", Messages: messages}
	source, _, err := provider.ResolveProvider(ctx, s.Provider, req)
	if err != nil || source == nil || source.Name() == "mock" {
		return "", errors.New("no live customer model")
	}
	if err = s.UsageModel.Acquire(ctx, user, s.AIConfig.MinuteRequestLimit, s.AIConfig.DailyRequestLimit); err != nil {
		return "", err
	}
	reservedAt := time.Now()
	if err = model.AcquireGardenQuestion(ctx, s.DB, user, q.Text, reservedAt); err != nil {
		return "", err
	}
	started := time.Now()
	reply, err := s.Provider.Complete(ctx, req)
	usage := provider.Response{}
	if reply != nil {
		usage = *reply
	}
	if err == nil {
		if strings.TrimSpace(usage.Content) == "" {
			err = errors.New("empty garden reply")
		} else {
			err = s.Guard.ValidateOutput(usage.Content)
		}
	}
	status := "completed"
	if err != nil {
		status = "failed"
	}
	record := model.UsageRecord{UserID: user, SkillCode: "garden", Provider: source.Name(), Model: selected, PromptTokens: usage.PromptTokens, CompletionTokens: usage.CompletionTokens, CostMicros: modelCostMicros(s, selected, usage), Status: status, LatencyMS: int(time.Since(started).Milliseconds())}
	audit, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	// Provider refusals must not use up a believer's daily free turns.
	// Keep minute and transport counters for rate limiting.
	if err != nil && usage.PromptTokens == 0 && usage.CompletionTokens == 0 {
		if e := model.ReturnGardenQuestion(audit, s.DB, user, reservedAt); e != nil {
			return "", e
		}
	}
	if e := model.RecordAuxiliaryUsage(audit, s.DB, req.SessionID, record); e != nil {
		return "", e
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(usage.Content), nil
}
