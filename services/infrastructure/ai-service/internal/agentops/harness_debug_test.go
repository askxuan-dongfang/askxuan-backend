package agentops

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/askxuan/ai-service/internal/askagent"
	"github.com/askxuan/ai-service/internal/config"
	"github.com/askxuan/ai-service/internal/knowledge"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/platformcatalog"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/settings"
)

type debugFixtureMCP struct{ calls int }

func (m *debugFixtureMCP) Call(context.Context, string, string) (string, error) {
	m.calls++
	return `{"yearPillar":"fixture"}`, nil
}

type debugTransport http.HandlerFunc

func (fn debugTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	response := httptest.NewRecorder()
	fn(response, r)
	return response.Result(), nil
}

func TestHarnessDebugSharesRuntimeAndClarificationGate(t *testing.T) {
	for _, missing := range []bool{false, true} {
		t.Run(fmt.Sprint(missing), func(t *testing.T) {
			calls := 0
			transport := debugTransport(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/models") {
					fmt.Fprint(w, `{"data":[{"id":"fixture"}]}`)
					return
				}
				var req struct {
					MaxTokens int               `json:"max_tokens"`
					Tools     []json.RawMessage `json:"tools"`
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
				}
				if req.MaxTokens != 1024 || len(req.Tools) == 0 {
					t.Errorf("draft budget/tools not applied: %+v", req)
				}
				calls++
				delta := map[string]any{"role": "assistant", "content": "根据已核验资料作文化参考。"}
				reason := "stop"
				if calls == 1 {
					delta = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"index": 0, "id": "c1", "type": "function", "function": map[string]string{"name": "calculate_bazi", "arguments": "{}"}}}}
					reason = "tool_calls"
				}
				event, _ := json.Marshal(map[string]any{"id": "fixture", "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": reason}}})
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprintf(w, "data: %s\n\ndata: {\"choices\":[],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":5}}\n\ndata: [DONE]\n\n", event)
			})
			p := provider.NewOpenAICompatible("https://models.example", "fixture", "fixture", "")
			p.SetHTTPClient(&http.Client{Transport: transport})
			p.UseStandardParameters()
			skill := model.AISkill{Code: "bazi", Name: "八字", Status: "enabled", InputSchema: `{"fields":[{"key":"birthDate","label":"出生日期","type":"date","required":true},{"key":"birthTime","label":"出生时间","type":"time","required":true},{"key":"gender","label":"性别","type":"select","required":true,"options":[{"value":"male","label":"男"},{"value":"female","label":"女"}]}]}`, ToolConfig: `{"enabled":true,"server":"fixture","tool":"bazi"}`}
			frozen := Frozen{Config: Config{MaxOutputTokens: 1024}, Skills: []model.AISkill{skill}}
			inputs := map[string]any{}
			if !missing {
				inputs["birthDate"] = "1990-01-02"
				inputs["birthTime"] = "12:30"
				inputs["gender"] = "male"
			}
			task := &debugTask{frozen: frozen, question: "请使用八字计算工具分析", inputs: inputs, snapshot: &settings.Snapshot{Config: config.AIConf{MaxInputChars: 4000, MaxOutputTokens: 1024, ContextWindow: 32768}, Provider: p, Models: provider.NewCatalog(p)}}
			mcp := &debugFixtureMCP{}
			manager := &Manager{MCP: mcp}
			d := DebugRun{Model: "fixture", SkillCode: "bazi"}
			traces := 0
			stages := 0
			err := manager.liveExecution(context.Background(), task, &d, askagent.Hooks{Stage: func(string) error { stages++; return nil }, Call: func(ctx context.Context, server, name, args string, fn func() (string, error)) (string, error) {
				traces++
				if server != "fixture" || name != "bazi" {
					t.Error("incorrect trace identity")
				}
				return fn()
			}}, true)
			if err != nil || stages == 0 || d.ModelAttempts == 0 || d.PromptTokens == nil || *d.PromptTokens < 10 {
				t.Fatalf("missing runtime result/usage: %+v %v", d, err)
			}
			if missing {
				if d.Clarification == "" || d.ClarificationSkillCode != "bazi" || len(d.ClarificationFields) == 0 || !strings.Contains(d.Result, "重新试运行") || d.InterruptID != "" || mcp.calls != 0 || d.skillToolUsed {
					t.Fatalf("missing input was not safely surfaced: %+v", d)
				}
				calls = 0
				if err = manager.liveEvaluation(context.Background(), task, &DebugRun{Model: "fixture", SkillCode: "bazi"}); err == nil {
					t.Fatal("evaluation accepted unresolved clarification")
				}
			} else if d.Result == "" || traces != 1 || mcp.calls != 1 || d.ModelAttempts != 2 || !d.skillToolUsed {
				t.Fatalf("not a real model/tool loop: %+v traces=%d calls=%d", d, traces, mcp.calls)
			}
		})
	}
}

type debugCapture struct {
	Repository
	last DebugRun
}

func (r *debugCapture) PutDebug(_ context.Context, d DebugRun) error {
	r.last = d
	return nil
}

type debugSearch struct{ calls int }

func (s *debugSearch) Search(_ context.Context, query string, ids []string) (knowledge.Result, error) {
	s.calls++
	if len(ids) != 1 || ids[0] != "library" || !strings.HasPrefix(query, "private-query-") {
		return knowledge.Result{}, fmt.Errorf("unexpected retrieval scope")
	}
	hits := []knowledge.Hit{{ID: "doc-1", Title: "测试文献", Source: "测试版", Locator: "第一章", Text: "private-passage", Revision: 1, Hash: "hash-1"}}
	if s.calls == 2 {
		hits = append([]knowledge.Hit{{ID: "doc-2", Title: "附录", Source: "测试版", Text: "second-private-passage"}}, hits...)
	}
	return knowledge.Result{Mode: "weknora-hybrid", RerankStatus: "failed_fallback", Hits: hits}, nil
}

func TestHarnessDebugTracksFailedSearchWithoutCitations(t *testing.T) {
	manager := &Manager{References: &knowledge.Store{Remote: &debugSearch{}}}
	var input askagent.Input
	var trace DebugKnowledge
	manager.bindReferences(&input, Config{KnowledgeEnabled: true}, "admin-fixture", &trace)
	// The fixture rejects the absent library binding.
	if _, err := input.References(context.Background(), "search_knowledge", "fixture"); err == nil {
		t.Fatal("expected retrieval failure")
	}
	if len(trace.Searches) != 1 || !trace.Searches[0].Failed || len(trace.Citations) != 0 {
		t.Fatalf("failed retrieval was misreported: %+v", trace)
	}
}

func TestHarnessDebugRecordsObservedKnowledgeAndSafeTrace(t *testing.T) {
	modelCalls := 0
	transport := debugTransport(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			fmt.Fprint(w, `{"data":[{"id":"fixture"}]}`)
			return
		}
		var request struct{ Messages json.RawMessage }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		modelCalls++
		delta := map[string]any{"role": "assistant", "content": "请参考测试文献[资料1]和附录[资料2]。"}
		reason := "stop"
		if modelCalls <= 2 {
			delta = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{
				"index": 0, "id": fmt.Sprint(modelCalls), "type": "function", "function": map[string]string{
					"name": "search_knowledge", "arguments": fmt.Sprintf(`{"query":"private-query-%d"}`, modelCalls),
				},
			}}}
			reason = "tool_calls"
		} else {
			if !strings.Contains(string(request.Messages), `\"citation\":1`) || !strings.Contains(string(request.Messages), `\"citation\":2`) {
				t.Error("model did not receive stable citation numbers")
			}
		}
		payload, _ := json.Marshal(map[string]any{"id": "fixture", "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": reason}}})
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", payload)
	})
	p := provider.NewOpenAICompatible("https://models.example", "fixture", "fixture", "")
	p.SetHTTPClient(&http.Client{Transport: transport})
	p.UseStandardParameters()
	repo := &debugCapture{}
	search := &debugSearch{}
	manager := &Manager{Repo: repo, References: &knowledge.Store{Remote: search}}
	manager.execute(&debugTask{
		question: "请查找文献并注明出处", inputs: map[string]any{},
		run: DebugRun{Kind: "harness", Model: "fixture", Actor: "admin-fixture", SkillCode: "general", Status: "running"},
		frozen: Frozen{
			Config: Config{MaxOutputTokens: 1024, KnowledgeEnabled: true, KnowledgeBaseIDs: []string{"library"}},
			Skills: []model.AISkill{{Code: "general", Name: "日常问事", Status: "enabled", InputSchema: `{"fields":[]}`, ToolConfig: `{"enabled":false}`}},
		},
		snapshot: &settings.Snapshot{Config: config.AIConf{MaxInputChars: 4000, MaxOutputTokens: 1024, ContextWindow: 32768}, Provider: p, Models: provider.NewCatalog(p)},
	}, "", "")
	run := repo.last
	if run.Status != "completed" || run.LatencyMS == nil || run.Context == nil || run.Knowledge == nil || search.calls != 2 || len(run.Knowledge.Searches) != 2 || len(run.Knowledge.Citations) != 2 {
		t.Fatalf("incomplete debug trace: %+v", run)
	}
	if run.Knowledge.Citations[0].Citation != 1 || run.Knowledge.Citations[1].Citation != 2 || run.Knowledge.Searches[1].HitCount != 2 || run.Knowledge.Searches[1].RerankStatus != "failed_fallback" {
		t.Fatalf("unexpected retrieval trace: %+v", run.Knowledge)
	}
	toolEvents := 0
	for _, e := range run.Events {
		if e.Tool == "search_knowledge" && e.Server == "local" && e.Stage == "tool_completed" && e.LatencyMS != nil {
			toolEvents++
		}
	}
	if toolEvents != 2 {
		t.Fatalf("missing tool timings: %+v", run.Events)
	}
	raw, err := json.Marshal(run)
	if err != nil || strings.Contains(string(raw), "private-query-") || strings.Contains(string(raw), "private-passage") {
		t.Fatal("raw tool inputs or passage text entered diagnostic storage")
	}
}

func TestDebugMCPRejectsInvalidConfig(t *testing.T) {
	c := &debugMCP{base: &debugFixtureMCP{}, trace: func(context.Context, string, string, string, func() (string, error)) (string, error) {
		t.Fatal("invalid config traced")
		return "", nil
	}}
	if _, err := c.Call(context.Background(), "invalid", "{}"); err == nil {
		t.Fatal("invalid config accepted")
	}
}

func TestPlatformDebugUsesFrozenDraftAndReturnsVerifiedBookingCard(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprint(enabled), func(t *testing.T) {
			modelCalls := 0
			transport := debugTransport(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/models") {
					fmt.Fprint(w, `{"data":[{"id":"fixture"}]}`)
					return
				}
				var request struct{ Tools []json.RawMessage }
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Error(err)
				}
				delta := map[string]any{"role": "assistant", "content": "请按已核实的场次查看。"}
				reason := "stop"
				modelCalls++
				if modelCalls == 1 {
					raw, _ := json.Marshal(request.Tools)
					if strings.Contains(string(raw), askagent.PlatformToolName) != enabled || strings.Contains(string(raw), "unknown-hint") {
						t.Errorf("draft policy was not applied to model tools: %s", raw)
					}
					if enabled {
						if !strings.Contains(string(raw), "approved-hint") {
							t.Error("enabled draft guidance was missing")
						}
						delta = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"index": 0, "id": "c1", "type": "function", "function": map[string]string{"name": askagent.PlatformToolName, "arguments": `{"kind":"temple_service","keyword":"祈福","region":"杭州"}`}}}}
						reason = "tool_calls"
					}
				}
				chunk, _ := json.Marshal(map[string]any{"id": "fixture", "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": reason}}})
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
			})
			p := provider.NewOpenAICompatible("https://models.example", "fixture", "fixture", "")
			p.SetHTTPClient(&http.Client{Transport: transport})
			p.UseStandardParameters()
			repo := &debugCapture{}
			lookups := 0
			m := Manager{Repo: repo, PlatformCatalog: func(_ context.Context, frozen Frozen, _ *settings.Snapshot, q platformcatalog.Constraints) (platformcatalog.Result, error) {
				lookups++
				if !frozen.Config.PlatformCapabilities[0].Enabled || q.Kind != "temple_service" || q.Date != "2026-12-07" || q.Period != "pm" || q.Region != "杭州" {
					t.Errorf("wrong frozen policy or live lookup input: %+v", q)
				}
				candidate := platformcatalog.Candidate{Kind: q.Kind, ID: "T001:S002", Title: "祈福", Detail: "可约场次", TempleID: "T001", ServiceCode: "S002", Date: q.Date, SlotCode: "PM"}
				return platformcatalog.Result{Status: platformcatalog.Ready, Items: []platformcatalog.Candidate{candidate}}, nil
			}}
			m.execute(&debugTask{
				question: "杭州2026年12月7日下午有可预约的祈福场次吗？", inputs: map[string]any{},
				run: DebugRun{Kind: "harness", Model: "fixture", SkillCode: "general", Status: "running"},
				frozen: Frozen{
					Config: Config{MaxOutputTokens: 1024, PlatformCapabilities: []platformcatalog.CapabilityPolicy{
						{Code: "temple_service", Enabled: enabled, Guidance: "approved-hint"},
						{Code: "temple", Enabled: false, Guidance: "unknown-hint"},
					}},
					Skills: []model.AISkill{{Code: "general", Name: "日常问事", Status: "enabled", InputSchema: `{"fields":[]}`, ToolConfig: `{"enabled":false}`}},
				},
				snapshot: &settings.Snapshot{Config: config.AIConf{MaxInputChars: 4000, MaxOutputTokens: 1024, ContextWindow: 32768}, Provider: p, Models: provider.NewCatalog(p)},
			}, "", "")
			if repo.last.Status != "completed" || (len(repo.last.Recommendations) == 1) != enabled || (lookups == 1) != enabled {
				t.Fatalf("draft policy did not gate persisted debug cards: %+v lookups=%d", repo.last, lookups)
			}
			if enabled && (repo.last.Recommendations[0].SlotCode != "PM" || repo.last.Recommendations[0].ServiceCode != "S002" || repo.last.Recommendations[0].TempleID != "T001") {
				t.Fatalf("missing verified booking target: %+v", repo.last.Recommendations[0])
			}
		})
	}
}
