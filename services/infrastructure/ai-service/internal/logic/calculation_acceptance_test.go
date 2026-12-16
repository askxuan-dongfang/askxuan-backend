//go:build calculation_acceptance

package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/askxuan/ai-service/internal/agent"
	"github.com/askxuan/ai-service/internal/agentops"
	"github.com/askxuan/ai-service/internal/config"
	"github.com/askxuan/ai-service/internal/knowledge"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/settings"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/ai-service/internal/types"
	"github.com/askxuan/ai-service/internal/weknora"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// Explicit opt-in only. Published skills and models are read through service APIs.
// No user, report or wallet rows are created. The three stage writes use sqlmock.
func TestSyntheticCalculationReport(t *testing.T) {
	if os.Getenv("WX_CALC_TEST") != "synthetic" {
		t.Skip("requires isolated service configuration")
	}
	ctx := context.Background()
	var c config.Config
	conf.MustLoad("etc/ai.yaml", &c)
	sqlx.DisableLog()
	db := sqlx.NewMysql(c.MySQL.DataSource)
	cfg := c.AI.Runtime()
	manager, err := settings.New(cfg, os.Getenv("AI_SETTINGS_DIR"), os.Getenv("AI_SETTINGS_ENCRYPTION_KEY"))
	if err != nil {
		t.Fatal("settings unavailable")
	}
	mcp := agent.NewMCPClient(cfg.MCP.Enabled, cfg.MCP.BaseURL, cfg.MCP.Timeout)
	skills := model.NewSkillModel(db)
	ops := agentops.New(&agentops.SQLRepository{DB: db}, skills, manager.VersionedSnapshot, mcp, true)
	ops.RuntimeMode = "harness"
	base := &svc.ServiceContext{AnalysisTopics: os.Getenv("AI_REPORT_ANALYSIS_TOPICS"), Config: c, DB: db, Settings: manager, AgentOps: ops, MCP: mcp, SkillModel: skills, DetailedReports: os.Getenv("AI_TAIBU_V4_ENABLED") == "true"}
	if wk := weknora.FromEnv(); wk != nil {
		base.WeKnora = &weknora.Service{DB: db, Client: wk}
		base.Knowledge = &knowledge.Store{DB: db, Remote: base.WeKnora}
	}
	s, err := base.Runtime().AskRuntimeFor(ctx, "synthetic-calculation-qa")
	if err != nil || !s.DetailedReports || s.AgentVersion == 0 {
		t.Fatal("live profile not selected")
	}
	if os.Getenv("WX_TEST_WORKSPACE") == "yes" {
		testWorkspaceLive(t, s)
		return
	}
	// Optional synthetic coverage of another customer-enabled route. Never write
	// to the model library, publish a draft, or change the production fallback.
	if id := os.Getenv("WX_TEST_MODEL"); id != "" {
		candidates, err := s.Models.CustomerList(ctx, s.CustomerModelIDs)
		if err != nil || candidates.Stale {
			t.Fatal("active models unavailable")
		}
		if id == "list" {
			for _, option := range candidates.List {
				t.Logf("test_option name=%.48s id=%.60s vision=%v window=%d output=%d", option.Name, option.ID, option.SupportsVision, option.ContextWindow, option.MaxOutputTokens)
			}
			return
		}
		if !slices.ContainsFunc(candidates.List, func(m provider.ModelOption) bool { return m.ID == id }) {
			t.Fatal("unknown or inactive test model")
		}
		profile := *s
		profile.AIConfig.ReportModel = id
		s = &profile
	}
	if os.Getenv("WX_MODEL_PROBE") == "yes" {
		selected, err := selectReportModel(ctx, s, "bazi")
		if err != nil {
			t.Fatal("report model unavailable")
		}
		probe, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		out, e := s.Provider.Complete(probe, provider.Request{Model: selected, SessionID: fmt.Sprint("synthetic-report-check-", time.Now().UnixMilli()), Messages: []provider.Message{{Role: "user", Content: "只回复汉字好。"}}, MaxTokens: 48})
		if e != nil {
			reportTestFailure(t, e)
			t.Fatal("model probe failed")
		}
		if out == nil || strings.TrimSpace(out.Content) == "" {
			t.Fatal("model probe empty")
		}
		t.Log("configured report model replied")
		return
	}
	products, err := ReportProducts(ctx, s)
	if err != nil {
		t.Fatal("catalog unavailable")
	}
	t.Logf("profile version=%d products=%d knowledge=%v", s.AgentVersion, len(products), s.KnowledgeEnabled)
	requests := []struct{ code, question, params, want string }{
		{"ziwei", "我想把一个独立负责的项目交给两人合作。现在和一年后，分别要先谈决定权还是分工？请结合官禄与交友相关宫位分析。", `{"birthDate":"1992-05-18","birthTime":"00:30","gender":"male","calendarType":"solar","timeBasis":"true_solar","birthplace":"新疆乌鲁木齐市沙依巴克区","targetDate":"2026-10-28","focusPalace":"官禄"}`, "ziwei_palace"},
		{"bazi", "我平时独立开发，想试着做技术评审，又担心会议挤掉写代码的时间。未来三年该怎样安排？这个月可以做一次什么尝试？", `{"calendarType":"solar","birthDate":"1990-01-15","birthTime":"09:30","timeBasis":"beijing","gender":"male","targetDate":"2026-10-28"}`, "bazi_liunian_scan"},
		{"marriage", "我习惯把行程排满，对方想到了当地再决定。一起旅行时，临时改行程该怎么商量才不会让一个人总在让步？", `{"calendarType":"solar","birthDate":"1990-01-15","birthTime":"09:30","timeBasis":"beijing","gender":"male","partnerCalendarType":"solar","partnerBirthDate":"1992-08-03","partnerBirthTime":"14:00","partnerTimeBasis":"beijing","partnerGender":"female"}`, "bazi_hepan"},
		{"qimen", "新设计需要评审。先约两人看原型，还是整理完整方案再开会？列出值使宫与现场待确认条件。", `{"eventTime":"2026-10-28T14:30","timeBasis":"true_solar","location":"新疆乌鲁木齐市沙依巴克区"}`, "qimen_palace"},
		{"liuyao", "项目先试用还是先讨论全部流程？只比较两种方案成立的条件，团队准备情况未知。", `{"method":"number","numbers":"5 7 2","yongShenTarget":"兄弟","timeBasis":"beijing"}`, "liuyao_line"},
		{"tarot", "是否先试听周末插画课？逐张结合位置给自问和行动，课程时长、价格待核实。", `{"spread":"three"}`, "tarot"},
		{"date_select", "想在这四天里搬家，最好一次把床也安好。物业还没回信，哪天优先约？如果分两次怎么安排？", `{"dateMode":"range","event":"搬家","targetDate":"2026-11-07","endDate":"2026-11-10","weekdayOnly":"all"}`, "almanac_select"},
		{"fortune", "我有一份方案要评审，还想留半天学新工具，前后能挪一天。三天怎么分配更合适？", `{"targetDate":"2026-10-10","fortuneMode":"personal","fortuneWindow":"three","birthDate":"1990-01-15","birthTime":"09:30","timeBasis":"beijing","calendarType":"solar","gender":"male"}`, "fortune"},
		{"fengshui", "向度已实测，说明替卦、宅卦和流年流月的区别。预算五百元，如何先排查桌面反光？", `{"scene":"home","spatialMode":"flying","period":"9","facingDegrees":"185","flyingMethod":"substitute","flightYear":"2026","flightMonth":"9","daylight":"glare"}`, "fengshui"},
		{"naming", "想给陈姓孩子从《诗经》里取一个清雅、叫起来不费劲的名字。喜欢清字，家里已有伟和强，哪个更合适，为什么？", `{"mode":"create","surname":"陈","nameSource":"shijing","avoidChars":"伟强","preferences":"清雅，喜欢清字"}`, "naming"},
		{"dream", "准备汇报期间，我又梦到在车站找不到检票口。这回有人带路，我却发现行李忘了带。为什么快赶上车时反而更急？", `{"dream":"在车站找不到检票口，朋友指路后发现忘带行李","feeling":"先着急，醒来后松了一口气","recentContext":"准备汇报","recurrence":"repeated","dreamChange":"上次一直没找到检票口，这次朋友带我找到了，我才开始担心行李"}`, "dream"},
		{"face_palm", "这是合成掌心图。只比较图中可见线条、相对位置、清晰程度，标出无法辨认的部分。", `{"mode":"palm"}`, ""},
	}
	selected := strings.Split(os.Getenv("WX_TOPICS"), ",")
	for i, req := range requests {
		if !slices.Contains(selected, req.code) {
			continue
		}
		t.Run(req.code, func(t *testing.T) {
			overview := os.Getenv("WX_REPORT_MODE") == "overview"
			if overview {
				req.question = ""
			}
			index := slices.IndexFunc(products, func(p ReportProduct) bool { return p.Code == req.code })
			if index < 0 || !products[index].Ready {
				t.Fatal("topic not ready")
			}
			skill, e := s.SkillModel.FindByCode(ctx, req.code)
			if e != nil {
				t.Fatal("missing skill")
			}
			form := agent.GuidedInputSchema(req.code, skill.InputSchema)
			if len(products[index].InputSchema) > 0 {
				form = string(products[index].InputSchema)
			}
			facts := map[string]any{}
			if json.Unmarshal([]byte(req.params), &facts) != nil {
				t.Fatal("invalid fixture")
			}
			if overview && req.code == "liuyao" {
				facts["yongShenTarget"] = "all"
			}
			if _, e = s.Guard.Validate(form, req.question, facts); e != nil {
				t.Fatalf("fixture validation %v", e)
			}
			profile := *s
			replay := os.Getenv("WX_OVERVIEW_REPLAY")
			if replay != "" {
				if !overview {
					t.Fatal("fixture transport requires overview mode")
				}
				// Actual configured topic, form, calculations and renderer; only the two
				// model endpoints use an explicitly labelled, local synthetic response.
				fixture := overviewReplay(t, req.code, replay)
				profile.Provider = fixture
				profile.Models = provider.NewCatalog(fixture)
				profile.AIConfig.ReportModel = "fixture-vision"
				profile.AgentDefaultModel = "fixture-vision"
			}
			if req.code == "face_palm" {
				photo, e := os.ReadFile(os.Getenv("WX_PALM"))
				if e != nil {
					t.Fatal("synthetic image missing")
				}
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "image/png")
					_, _ = w.Write(photo)
				}))
				defer server.Close()
				profile.ImageLoader = agent.NewImageLoader([]string{"localhost"}, 8<<20)
				facts["_reportImages"] = []types.AIImageAttachment{{URL: strings.Replace(server.URL, "127.0.0.1", "localhost", 1) + "/palm.png", ContentType: "image/png"}}
			}
			encoded, _ := json.Marshal(facts)
			id := time.Now().UnixMilli() + int64(i)
			stages, mock, e := sqlmock.New()
			if e != nil {
				t.Fatal(e)
			}
			defer stages.Close()
			for _, name := range []string{"checking", "calculating", "writing"} {
				mock.ExpectExec("UPDATE ai_report SET generation_stage").WithArgs(name, id).WillReturnResult(sqlmock.NewResult(0, 1))
			}
			profile.DB = sqlx.NewSqlConnFromDB(stages)
			r := &Report{ID: id, UserID: "synthetic-calculation-qa", SkillCode: req.code, Title: products[index].Title, Question: req.question, InputsJSON: string(encoded), ChaptersJSON: products[index].ChaptersJSON}
			runCtx, cancel := context.WithTimeout(ctx, reportExecutionTimeout(profile.AIConfig.TaskTimeoutSeconds))
			defer cancel()
			body, doc, usage, e := executeReport(runCtx, &profile, r)
			tools := []string{}
			for _, ev := range doc.Evidence {
				tools = append(tools, ev.Tool)
			}
			t.Logf("model=%s calls=%d completion=%d tools=%v blocks=%d characters=%d", usage.Model, doc.ModelCalls, usage.CompletionTokens, tools, len(doc.Blocks), utf8.RuneCountInString(body.Content))
			if e != nil {
				reportTestFailure(t, e)
				for _, ev := range doc.Evidence {
					if ev.Tool == "report_calibration" {
						var diag struct {
							Reason string
							Phase  string
							Status string
							Issues []reportCalibrationIssue
						}
						_ = json.Unmarshal([]byte(ev.Text), &diag)
						t.Logf("calibration phase=%s status=%s reason=%.100s count=%d", diag.Phase, diag.Status, diag.Reason, len(diag.Issues))
						for _, issue := range diag.Issues {
							t.Logf("synthetic conflict %q / %q", issue.Quote, issue.Basis)
						}
					}
				}
				t.Fatal("generation failed")
			}
			if overview {
				plan := planOverview(r.SkillCode, doc.Blocks)
				if len(plan.sections) == 0 {
					t.Fatal("missing overview plan")
				}
				if e := plan.validate(body.Content); e != nil {
					t.Fatal(e)
				}
				t.Logf("complete overview sections=%d", len(plan.sections))
			} else if e := validateAnalysis(body.Content); e != nil {
				t.Fatal(e)
			}
			if !validReportBody(body) || s.Guard.ValidateOutput(body.Summary+body.Content) != nil || usage.CompletionTokens == 0 || usage.Model == "mock" || (replay == "" && usage.Model == "fixture-vision") {
				t.Fatal("real report quality check failed")
			}
			if req.want != "" && !slices.Contains(tools, req.want) {
				t.Fatal("missing calculation", req.want)
			}
			if e := mock.ExpectationsWereMet(); e != nil {
				t.Fatal(e)
			}
			if e := validateTopicChapters(r.ChaptersJSON, body.Content); e != nil {
				t.Fatal(e)
			}
			// Save synthetic questions and public charts only, never provider data or raw traces.
			if os.Getenv("WX_EXPECT_LITERATURE") == "yes" && req.code != "face_palm" {
				if !overview && !useCaseAnalysis(s.DetailedReports, s.AnalysisTopics, req.code) {
					t.Error("case analysis disabled")
				}
				if !s.KnowledgeEnabled || !slices.Contains(tools, "search_knowledge") {
					t.Error("topic retrieval missing")
				}
				refs := reportCitationPattern.FindAllString(body.Content, -1)
				t.Logf("verified inline citations=%d", len(refs))
				if len(refs) == 0 {
					t.Error("no inline citations")
				}
			}
			if dest := os.Getenv("WX_SYNTHETIC_OUT"); dest != "" && replay == "" {
				data, _ := json.Marshal(map[string]any{"code": r.SkillCode, "title": products[index].Title, "question": req.question, "summary": body.Summary, "content": body.Content, "blocks": doc.Blocks})
				if err := os.WriteFile(filepath.Join(dest, fmt.Sprint(req.code, ".json")), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

// Only record error categories and response codes, never provider payloads.
func reportTestFailure(t *testing.T, e error) {
	t.Helper()
	var upstream *provider.HTTPError
	if errors.As(e, &upstream) {
		t.Logf("error_type=%T status=%d", e, upstream.StatusCode)
		return
	}
	marker := regexp.MustCompile(`(?i)status(?: code|_code)?[ =:]+[45][0-9]{2}|rate limit|quota|insufficient balance|deadline exceeded|empty content|exhausted|context length|model call limit|connection reset|context budget|reasoning budget`).FindString(e.Error())
	t.Logf("error_type=%T category=%q", e, marker)
}

// This test-only transport verifies the contract. It cannot verify model quality
// or turn a fixture into a real-model acceptance record.
func overviewReplay(t *testing.T, code, path string) *provider.OpenAICompatible {
	t.Helper()
	data, e := os.ReadFile(path)
	var fixtures map[string]reportBody
	if e != nil || json.Unmarshal(data, &fixtures) != nil || !validReportBody(fixtures[code]) {
		t.Fatal("missing overview fixture", code)
	}
	t.Log("OFFLINE REPLAY only: no external model call")
	body, _ := json.Marshal(fixtures[code])
	p := provider.NewOpenAICompatible("http://overview.invalid", "fixture", "fixture-vision", "fixture-vision")
	p.SetHTTPClient(&http.Client{Transport: defaultContextTransport(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		if r.Method == "GET" {
			fmt.Fprint(w, `{"data":[{"id":"fixture-vision","context_window":1048576,"max_output_tokens":32768}]}`)
			return w.Result(), nil
		}
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return nil, err
		}
		raw, _ := json.Marshal(req["messages"])
		text := string(raw)
		if !strings.Contains(text, overviewFocus[code]) || strings.Contains(text, "3至5条事实") {
			t.Errorf("missing complete reading instructions: %s", code)
		}
		if isReportCalibrationFixtureRequest(req) {
			if !strings.Contains(text, "全专题解读审读") {
				t.Error("missing overview review")
			}
			writeReportCalibrationFixture(w, `{"issues":[]}`)
		} else {
			if !strings.Contains(text, "没有附加提问") || strings.Contains(text, "本次关注：") {
				t.Error("personal question was invented")
			}
			if code != "face_palm" && !strings.Contains(text, "以下是平台刚刚完成的本轮计算结果") {
				t.Error("missing calculated evidence")
			}
			delta := map[string]any{"role": "assistant", "content": string(body)}
			event, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": "stop"}}})
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", event)
		}
		return w.Result(), nil
	})})
	return p
}
