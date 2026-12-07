package logic

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/askxuan/ai-service/internal/model"
)

func TestStoredRecommendationsAreOptionalAndOnlyFromCompletedAssistantMessages(t *testing.T) {
	const raw = `{"_agent":{"runtime":"harness","modelCalls":2,"toolCalls":1,"references":[{"citation":1}],"recommendations":[{"kind":"product","id":"19","title":"手串","detail":"¥30"}]}}`
	const prior = `{"_agent":{"runtime":"harness","modelCalls":2,"toolCalls":1,"references":[{"citation":1}]}}`
	for _, tc := range []struct {
		role, status, metadata string
		wantState              bool
		wantCard               bool
	}{
		{model.RoleAssistant, model.MessageStatusCompleted, raw, true, true},
		{model.RoleAssistant, model.MessageStatusCompleted, prior, true, false},
		{model.RoleAssistant, model.MessageStatusCompleted, `{}`, false, false},
		{model.RoleAssistant, model.MessageStatusFailed, raw, false, false},
		{model.RoleUser, model.MessageStatusCompleted, raw, false, false},
	} {
		got := toTypesMessage(model.AIMessage{Role: tc.role, Status: tc.status, InputJSON: tc.metadata})
		if (got.Agent != nil) != tc.wantState || (got.Agent != nil && len(got.Agent.Recommendations) == 1) != tc.wantCard {
			t.Fatalf("unexpected message state for %s/%s: %+v", tc.role, tc.status, got.Agent)
		}
		if !tc.wantCard && tc.role == model.RoleAssistant {
			encoded, _ := json.Marshal(got)
			if strings.Contains(string(encoded), `"recommendations"`) {
				t.Fatalf("legacy or failed message published a recommendation: %s", encoded)
			}
		}
	}
}

func TestPlatformContextUsesOnlyEarlierCustomerText(t *testing.T) {
	rows := []*model.AIMessage{
		{Id: 1, Role: model.RoleUser, Status: model.MessageStatusCompleted, Content: "被窗口截断的旧条件"},
		{Id: 2, Role: model.RoleUser, Status: model.MessageStatusCompleted, Content: "杭州有没有合适的寺院"},
		{Id: 3, Role: model.RoleAssistant, Status: model.MessageStatusCompleted, Content: "未经证实的助手回答"},
		{Id: 4, Role: model.RoleUser, Status: model.MessageStatusCompleted, Content: "希望白天"},
		{Id: 5, Role: model.RoleUser, Status: model.MessageStatusCompleted, Content: "看看寺院祈福服务", InputJSON: `{"birthDate":"1990-01-02"}`},
		{Id: 6, Role: model.RoleUser, Status: model.MessageStatusCompleted, Content: "那就周六呢？"},
		{Id: 7, Role: model.RoleAssistant, Status: model.MessageStatusPending},
		{Id: 8, Role: model.RoleUser, Status: model.MessageStatusCompleted, Content: "后来的用户条件"},
	}
	got, err := liveContext(rows, 7, 20, nil)
	if err != nil || got.Question != "那就周六呢？" || !slices.Equal(got.PlatformHistory, []string{"杭州有没有合适的寺院", "希望白天", "看看寺院祈福服务"}) {
		t.Fatalf("lookup context mixed data outside the scoped user text: %q %v %v", got.Question, got.PlatformHistory, err)
	}
}
