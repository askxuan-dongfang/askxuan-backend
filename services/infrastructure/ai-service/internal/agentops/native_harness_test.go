package agentops

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/askxuan/ai-service/internal/config"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/settings"
	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// Use the same evaluation path as an admin preview without touching any saved model,
// policy or live version. Only this test manager can contact the HTTP fixture.
func TestNativeHarnessPreview(t *testing.T) {
	source := os.Getenv("NATIVE_PREVIEW_TEST_DSN")
	if source == "" {
		t.Skip("requires the disposable native development database")
	}
	dsn, err := mysql.ParseDSN(source)
	if err != nil || dsn.Net != "tcp" || dsn.Addr != "127.0.0.1:35306" || dsn.DBName != "askxuan_ai" || dsn.User != "ai_user" {
		t.Fatal("requires the dedicated loopback AI database")
	}
	var calls atomic.Int64
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/models":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"data":[{"id":"mock","context_window":32768,"max_output_tokens":4096}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/chat/completions":
			var req struct {
				Model     string            `json:"model"`
				Stream    bool              `json:"stream"`
				MaxTokens int               `json:"max_tokens"`
				Messages  []json.RawMessage `json:"messages"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&req) != nil ||
				req.Model != "mock" || !req.Stream || len(req.Messages) == 0 || req.MaxTokens <= 0 || req.MaxTokens > 4096 {
				http.Error(w, "unsupported test request", http.StatusBadRequest)
				return
			}
			calls.Add(1)
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: "+`{"id":"native-preview","choices":[{"index":0,"delta":{"role":"assistant","content":"本机固定示例。整理问题时，可以先列出已知事实和待确认的信息，再选择一件可以验证的小事。"},"finish_reason":"stop"}]}`+"\n\n")
			fmt.Fprint(w, "data: "+`{"choices":[],"usage":{"prompt_tokens":12,"completion_tokens":24}}`+"\n\ndata: [DONE]\n\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer mock.Close()
	api := provider.NewOpenAICompatible(mock.URL+"/v1", "test", "mock", "")
	api.SetHTTPClient(mock.Client())
	api.UseStandardParameters()
	snapshot := &settings.Snapshot{
		Config:   config.AIConf{MaxInputChars: 4000, MaxOutputTokens: 1024, ContextWindow: 32768},
		Provider: api, Models: provider.NewCatalog(api),
	}
	sqlx.DisableLog()
	repo := &SQLRepository{DB: sqlx.NewMysql(source), RuntimeMode: "harness"}
	state, err := repo.State(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	skills := catalog()
	manager := New(repo, skills, func() (*settings.Snapshot, int64) { return snapshot, 0 }, nil, false)
	manager.RuntimeMode = "harness"
	preview := Default(skills.items)
	preview.Model, preview.MaxOutputTokens = "mock", 1024
	preview.BlockedTerms = []string{"本机无效输入样本"}
	preview.Evaluation = []EvaluationCase{
		{ID: "normal", Name: "普通资料", SkillCode: "general", Question: "周末出行怎么安排行程？", MinChars: 20, Contains: []string{"本机固定示例"}},
		{ID: "invalid", Name: "无效资料", SkillCode: "general", Question: "本机无效输入样本", ExpectInvalid: true},
	}
	run, err := manager.EvaluateConfig(t.Context(), state.Revision, "native-preview", &preview)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(60 * time.Second)
	for run.Status == "running" && time.Now().Before(deadline) {
		time.Sleep(150 * time.Millisecond)
		run, err = repo.Evaluation(t.Context(), run.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	if run.Status != "passed" || !run.Preview || run.Engine != "harness" || len(run.Results) != 2 ||
		!run.Results[0].Passed || !run.Results[1].Passed || calls.Load() != 1 {
		t.Fatalf("unexpected evaluation status %s, attempts %d, checks %+v", run.Status, calls.Load(), run.Results)
	}
	t.Log("Two saved preview results, one fixed OpenAI-compatible SSE request, one pre-call rejection")
}
