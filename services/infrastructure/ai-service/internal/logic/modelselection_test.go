package logic

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/svc"
)

type chatHistory struct {
	model.ConversationModel
}

func (chatHistory) ListAllMessages(context.Context, int64) ([]*model.AIMessage, error) {
	return []*model.AIMessage{{Role: model.RoleUser, Status: model.MessageStatusCompleted, AttachmentsJSON: `[{}]`}}, nil
}

func TestChatModelCustomerPoolAndPinnedSelection(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"deepseek-flash"},{"id":"deepseek-v4-pro"},{"id":"second-vision"}]}`))
	}))
	defer upstream.Close()
	p := provider.NewOpenAICompatible(upstream.URL, "fixture-key", "deepseek-flash", "second-vision")
	registry := provider.NewRegistry(p, nil, []provider.RegisteredRoute{{
		Option: provider.ModelOption{ID: "go-text"}, Provider: provider.Mock{}, Model: "kimi",
		ExplicitCustomerChoice: true,
	}}, "", "")
	s := &svc.ServiceContext{Provider: registry, Models: provider.NewCatalog(registry), ConversationModel: chatHistory{}}
	for _, test := range []struct {
		name, chosen, pinned, want string
		ids                        []string
		session                    int64
		images, pinnedRetry        bool
	}{
		{name: "explicit customer choice", chosen: "deepseek-v4-pro", ids: []string{"deepseek-v4-pro"}, want: "deepseek-v4-pro"},
		{name: "auto without a pool ignores a subscription preference", chosen: "go-text", want: "deepseek-flash"},
		{name: "explicitly opened subscription model", chosen: "go-text", ids: []string{"go-text"}, want: "go-text"},
		{name: "old client preference is ignored for an assigned model", chosen: "deepseek-flash", ids: []string{"deepseek-v4-pro"}, want: "deepseek-v4-pro"},
		{name: "auto text uses the configured pool before the published default", chosen: "deepseek-v4-pro", pinned: "deepseek-v4-pro", ids: []string{"deepseek-flash", "second-vision"}, want: "deepseek-flash"},
		{name: "omitted customer choice", ids: []string{"deepseek-v4-pro"}, want: "deepseek-v4-pro"},
		{name: "auto uses the image default even with a legacy text preference", chosen: "deepseek-v4-pro", images: true, ids: []string{"deepseek-flash", "second-vision"}, want: "second-vision"},
		{name: "open alternate image model", images: true, ids: []string{"deepseek-flash"}, want: "deepseek-flash"},
		{name: "images in completed history", session: 1, chosen: "deepseek-v4-pro", ids: []string{"deepseek-v4-pro"}},
		{name: "pinned image retry", session: 1, chosen: "deepseek-flash", pinnedRetry: true, want: "deepseek-flash"},
		{name: "assigned model takes priority over the published default", pinned: "deepseek-flash", ids: []string{"deepseek-v4-pro"}, want: "deepseek-v4-pro"},
		{name: "published subscription model", pinned: "go-text", want: "go-text"},
		{name: "all configured models unavailable", ids: []string{"unknown"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			s.AgentDefaultModel = test.pinned
			s.CustomerModelIDs = test.ids
			got, err := selectChatModel(context.Background(), s, test.session, test.chosen, test.images, !test.pinnedRetry)
			if got != test.want || (err != nil) != (test.want == "") {
				t.Fatal(got, err)
			}
		})
	}
}
