package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/ai-service/internal/types"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

type recommendationStreamFixture struct {
	model.ConversationModel
}

func (recommendationStreamFixture) FindMessageForUser(_ context.Context, sessionID, messageID int64, userID string) (*model.AIMessage, error) {
	if sessionID != 10 || messageID != 11 || userID != "1" {
		return nil, errors.New("no owned message")
	}
	return &model.AIMessage{Id: messageID, Role: model.RoleAssistant, Status: model.MessageStatusCompleted, Content: "请查看手串。",
		InputJSON: `{"_agent":{"runtime":"harness","recommendations":[{"kind":"product","id":"19","title":"手串","detail":"¥30"}]}}`}, nil
}

func TestMessageStreamOnlyReturnsRecommendationsForOwnedMessage(t *testing.T) {
	s := &svc.ServiceContext{ConversationModel: recommendationStreamFixture{}}
	for _, user := range []string{"1", "9"} {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/ai/sessions/10/messages/11/stream", nil)
		r.Header.Set("X-User-Id", user)
		r.Header.Set("X-User-Type", "user")
		w := httptest.NewRecorder()
		messageStreamHandler(s)(w, pathvar.WithVars(r, map[string]string{"id": "10", "messageId": "11"}))
		body := w.Body.String()
		_, after, done := strings.Cut(body, "event: done\ndata: ")
		if user != "1" {
			if done || strings.Contains(body, "recommendations") {
				t.Fatal("stream exposed another user's recommendation")
			}
			continue
		}
		var result struct {
			Agent types.AIAgentState
		}
		if !done || json.Unmarshal([]byte(after), &result) != nil || len(result.Agent.Recommendations) != 1 || result.Agent.Recommendations[0].ID != "19" {
			t.Fatalf("stream did not return the owner's persisted card: %s", body)
		}
	}
}
