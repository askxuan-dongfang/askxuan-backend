package agentops

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/askxuan/ai-service/internal/config"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/settings"
	mysql "github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type fixtureSkills struct{ items []*model.AISkill }

func (s fixtureSkills) List(context.Context, string) ([]*model.AISkill, error) { return s.items, nil }
func (s fixtureSkills) FindByCode(_ context.Context, code string) (*model.AISkill, error) {
	for _, v := range s.items {
		if v.Code == code {
			return v, nil
		}
	}
	return nil, errors.New("missing")
}
func catalog() fixtureSkills {
	return fixtureSkills{[]*model.AISkill{{Code: "general", Name: "日常问事", Version: "1.0.0", Status: "enabled", PromptTemplate: "fixture-original", InputSchema: `{"fields":[]}`, ToolConfig: `{"enabled":false}`}}}
}
func TestFreezeBindsReviewedContracts(t *testing.T) {
	skills := catalog()
	c := Default(skills.items)
	c.Skills[0].UseTool = true
	if _, e := Freeze(c, skills.items); e == nil {
		t.Fatal("unconfigured tool enabled")
	}
	c.Skills[0].UseTool = false
	c.Skills[0].Code = "shell"
	if _, e := Freeze(c, skills.items); e == nil {
		t.Fatal("unregistered skill accepted")
	}
	c = Default(skills.items)
	f, e := Freeze(c, skills.items)
	if e != nil {
		t.Fatal(e)
	}
	skills.items[0].PromptTemplate = "changed outside release"
	if f.Skills[0].PromptTemplate != "fixture-original" {
		t.Fatal("release references mutable source")
	}
	view := &SkillView{Frozen: f, Version: 7}
	v, e := view.FindByCode(context.Background(), "general")
	if e != nil {
		t.Fatal(e)
	}
	v.PromptTemplate = "mutated by caller"
	again, _ := view.FindByCode(context.Background(), "general")
	if again.PromptTemplate != "fixture-original" || !strings.Contains(again.Version, "@a7") {
		t.Fatal("request snapshot changed")
	}
	c.Skills[0].Enabled = false
	if _, e := Freeze(c, skills.items); e == nil {
		t.Fatal("empty capability set accepted")
	}
}

func TestOperationsMySQLLifecycle(t *testing.T) {
	dsn := os.Getenv("AI_AGENT_OPS_TEST_DSN")
	if dsn == "" {
		t.Skip("isolated AI_AGENT_OPS_TEST_DSN not set")
	}
	parsed, e := mysql.ParseDSN(dsn)
	if e != nil || parsed.DBName != "askxuan_agentops_test" || !strings.HasPrefix(parsed.Addr, "127.0.0.1:") {
		t.Fatal("requires dedicated loopback askxuan_agentops_test database")
	}
	db := sqlx.NewMysql(dsn)
	sqlx.DisableLog()
	ctx := context.Background()
	migration, e := os.ReadFile("../../../../../scripts/db/20260928_ai_agent_operations.sql")
	if e != nil {
		t.Fatal(e)
	}
	extra, e := os.ReadFile("../../../../../scripts/db/20260928_ai_agent_runtime.sql")
	if e != nil {
		t.Fatal(e)
	}
	migration = append(migration, extra...)
	for _, stmt := range strings.Split(string(migration), ";") {
		if strings.TrimSpace(stmt) != "" {
			if _, e = db.ExecCtx(ctx, stmt); e != nil {
				t.Fatal(e)
			}
		}
	}
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS ai_skill (code VARCHAR(50) PRIMARY KEY, sort_order INT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS ai_report_product (code VARCHAR(50) PRIMARY KEY, title VARCHAR(80) NOT NULL, chapters_json JSON NOT NULL, enabled TINYINT NOT NULL)`,
	} {
		if _, e = db.ExecCtx(ctx, stmt); e != nil {
			t.Fatal(e)
		}
	}
	for _, table := range []string{"ai_agent_debug", "ai_agent_version", "ai_agent_audit", "ai_agent_checkpoint", "ai_agent_evaluation"} {
		if _, e = db.ExecCtx(ctx, "DELETE FROM "+table); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = db.ExecCtx(ctx, "UPDATE ai_agent_workspace SET revision=0,draft_json=NULL,active_version=0 WHERE id=1"); e != nil {
		t.Fatal(e)
	}
	_, e = db.ExecCtx(ctx, "UPDATE ai_agent_rollout SET version_id=0,stable_version=0,percentage=0,revision=0 WHERE id=1")
	if e != nil {
		t.Fatal(e)
	}
	repo := &SQLRepository{DB: db}
	sm, e := settings.New(config.AIConf{Provider: "mock", MaxInputChars: 2000, MaxOutputTokens: 1024}, "", "")
	if e != nil {
		t.Fatal(e)
	}
	skills := catalog()
	m := New(repo, skills, sm.VersionedSnapshot, nil, true)
	w, e := m.Workspace(ctx)
	if e != nil || w.Tested || w.ActiveVersion != 0 {
		t.Fatalf("initial workspace: %+v %v", w, e)
	}
	w.Draft.Evaluation = []EvaluationCase{{ID: "general-normal", Name: "日常正常回答", SkillCode: "general", Question: "合成测试问题", Inputs: map[string]any{}, MinChars: 20}}
	var success, conflict atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := m.Save(ctx, 0, w.Draft, "1")
			if err == nil {
				success.Add(1)
			} else if errors.Is(err, ErrConflict) {
				conflict.Add(1)
			} else {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if success.Load() != 1 || conflict.Load() != 1 {
		t.Fatal("concurrent editor overwrite")
	}
	s, e := repo.State(ctx)
	if e != nil {
		t.Fatal(e)
	}
	active, version, e := m.ActiveFor(ctx, "user-a")
	if e != nil || active == nil || version == 0 || active.Approval != nil || active.Config.Name != w.Draft.Name {
		t.Fatal("save not live before evaluation", e)
	}
	savedVersion := version
	rollout, e := repo.Rollout(ctx)
	if e != nil || rollout.VersionID != version || rollout.StableVersion != version || rollout.Percentage != 100 {
		t.Fatal("save did not reach all users", rollout, e)
	}
	if _, other, e := m.ActiveFor(ctx, "user-b"); e != nil || other != version {
		t.Fatal("different user did not receive the same configuration", e)
	}
	d, e := m.StartDebug(ctx, "1", DebugRequest{Revision: s.Revision, Kind: "classic", SkillCode: "general", Question: "合成测试问题", Inputs: map[string]any{}})
	if e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		d, e = m.Debug(ctx, d.ID)
		if e != nil {
			t.Fatal(e)
		}
		if d.Status != "running" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if d.Status != "completed" || d.PromptTokens == nil || len(d.Events) < 3 {
		t.Fatalf("debug did not finish: %+v", d)
	}
	if tested, e := repo.Tested(ctx, s.Revision, 0); e != nil || tested {
		t.Fatal("single debug was recorded as a passed evaluation", e)
	}
	trial, err := m.EvaluateConfig(ctx, s.Revision, "1", &w.Draft)
	if err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(4 * time.Second)
	for trial.Status == "running" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		trial, err = repo.Evaluation(ctx, trial.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	if trial.Status != "passed" || !trial.Preview {
		t.Fatal("preview suite", trial.Status)
	}
	if tested, e := repo.Tested(ctx, s.Revision, 0); e != nil || tested {
		t.Fatal("preview marked live revision as tested", e)
	}
	ev, e := m.StartEvaluation(ctx, s.Revision, "1")
	if e != nil {
		t.Fatal(e)
	}
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ev, e = repo.Evaluation(ctx, ev.ID)
		if e != nil {
			t.Fatal(e)
		}
		if ev.Status != "running" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if ev.Status != "passed" {
		t.Fatalf("suite failed: %+v", ev)
	}
	if tested, e := repo.Tested(ctx, s.Revision, 1); e != nil || tested {
		t.Fatal("evaluation from another provider revision accepted", e)
	}
	if after, e := repo.State(ctx); e != nil || after.ActiveVersion != savedVersion || after.Revision != s.Revision {
		t.Fatal("optional evaluation changed live config", e)
	}
	s, _ = repo.State(ctx)
	c := active.Config
	c.Instruction = "changed draft"
	if e = m.Save(ctx, s.Revision, c, "1"); e != nil {
		t.Fatal(e)
	}
	active2, version2, e := m.Active(ctx)
	if e != nil || version2 == savedVersion || active2.Config.Instruction != c.Instruction || active.Config.Instruction == c.Instruction {
		t.Fatal("save did not immediately replace config or changed a pinned request", e)
	}
	s, _ = repo.State(ctx)
	broken := c
	broken.WebSearchEnabled = true
	if e = m.Save(ctx, s.Revision, broken, "1"); e == nil {
		t.Fatal("missing web search dependency allowed")
	}
	if after, e := repo.State(ctx); e != nil || after.ActiveVersion != version2 || after.Revision != s.Revision {
		t.Fatal("invalid change affected live config", e)
	}
	if e = m.Rollback(ctx, s.Revision, 0, "1", "fallback"); e != nil {
		t.Fatal(e)
	}
	f, _, e := m.Active(ctx)
	if e != nil || f != nil {
		t.Fatal("fallback not restored")
	}
	s, _ = repo.State(ctx)
	if e = m.Rollback(ctx, s.Revision, savedVersion, "1", "restore known version"); e != nil {
		t.Fatal(e)
	}
	w, e = m.Workspace(ctx)
	if e != nil || len(w.Versions) != 2 || len(w.Audit) != 4 || w.Draft.Instruction != active.Config.Instruction || w.Active == nil || w.Active.Instruction != w.Draft.Instruction {
		t.Fatalf("audit/version integrity: %+v %v", w, e)
	}
	// Pending records survive restarts but must not promise resumability without
	// the in-memory Eino checkpoint. They are explicitly expired on retrieval.
	pending := DebugRun{ID: "restart-case", Actor: "1", Kind: "eino", Status: "awaiting_input", InterruptID: "owned-id", StartedAt: time.Now().Format(time.RFC3339)}
	if e = repo.PutDebug(ctx, pending); e != nil {
		t.Fatal(e)
	}
	expired, e := m.Debug(ctx, pending.ID)
	if e != nil || expired.Status != "expired" || expired.InterruptID != "" {
		t.Fatal("lost checkpoint presented as resumable")
	}
	pending.ID = "owner-case"
	pending.Status = "awaiting_input"
	if e = repo.PutDebug(ctx, pending); e != nil {
		t.Fatal(e)
	}
	m.mu.Lock()
	m.tasks[pending.ID] = &debugTask{created: time.Now(), run: pending}
	m.mu.Unlock()
	if e = m.ResumeDebug(ctx, "2", pending.ID, "owned-id", map[string]any{}); !errors.Is(e, ErrConflict) {
		t.Fatal("other actor resumed checkpoint")
	}
	if e = m.CancelDebug(ctx, "2", pending.ID); !errors.Is(e, ErrConflict) {
		t.Fatal("other actor cancelled checkpoint")
	}
	if e = m.CancelDebug(ctx, "1", pending.ID); e != nil {
		t.Fatal(e)
	}
	// A failed assertion must never be mistaken for successful execution.
	state, _ := repo.State(ctx)
	bad := w.Draft
	bad.Evaluation[0].Contains = []string{"this-phrase-must-never-occur-in-fixture-output"}
	if e = m.Save(ctx, state.Revision, bad, "1"); e != nil {
		t.Fatal(e)
	}
	state, _ = repo.State(ctx)
	failed, e := m.StartEvaluation(ctx, state.Revision, "1")
	if e != nil {
		t.Fatal(e)
	}
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		failed, e = repo.Evaluation(ctx, failed.ID)
		if e != nil {
			t.Fatal(e)
		}
		if failed.Status != "running" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if failed.Status != "failed" {
		t.Fatal("failed assertion passed", failed)
	}
	if tested, e := repo.Tested(ctx, state.Revision, 0); e != nil || tested {
		t.Fatal("failed evaluation marked as passed", e)
	}
	if after, e := repo.State(ctx); e != nil || after.ActiveVersion != state.ActiveVersion {
		t.Fatal("optional evaluation changed active version", e)
	}
	// The production engine can activate a configuration without a test suite.
	m.RuntimeMode = "harness"
	next := w.Draft
	next.Instruction = "单一助手，保存后立即生效"
	next.Evaluation = nil
	if e = m.Save(ctx, state.Revision, next, "1"); e != nil {
		t.Fatal(e)
	}
	newer, latest, e := m.ActiveFor(ctx, "new-user")
	if e != nil || latest == state.ActiveVersion || newer == nil || newer.Approval != nil || newer.Config.Instruction != next.Instruction {
		t.Fatal("harness direct save unavailable", e)
	}
	if _, e = m.readActive(state.Draft); !errors.Is(e, ErrUntested) {
		t.Fatal("legacy incompatible engine not rejected", e)
	}
	before, err := m.Workspace(ctx)
	if err != nil {
		t.Fatal(err)
	}
	candidate := before.Draft
	candidate.ConversationPolicy = "每次先给一条建议"
	candidate.BlockedTerms = []string{"试答限制词"}
	req := DebugRequest{Revision: before.Revision, Kind: "classic", SkillCode: "general", Question: "试答限制词", Inputs: map[string]any{}, Preview: &candidate}
	if _, err = m.StartDebug(ctx, "1", req); err == nil {
		t.Fatal("preview ignored new content policy")
	}
	req.Question = "合成测试问题"
	invalid := candidate
	invalid.Skills = append([]SkillPolicy{}, candidate.Skills...)
	invalid.Skills = append(invalid.Skills, SkillPolicy{Code: "invalid-skill", Enabled: true, UseTool: true})
	req.Preview = &invalid
	if _, err = m.StartDebug(ctx, "1", req); err == nil {
		t.Fatal("unregistered skill accepted for preview")
	}
	req.Preview = &candidate
	for _, source := range []string{"preview", "live"} {
		if source == "live" {
			req.Preview = nil
			req.UseLive = true
		}
		run, err := m.StartDebug(ctx, "1", req)
		if err != nil {
			t.Fatal(source, err)
		}
		deadline = time.Now().Add(3 * time.Second)
		for run.Status == "running" && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
			run, err = m.Debug(ctx, run.ID)
			if err != nil {
				t.Fatal(err)
			}
		}
		if run.Status != "completed" || run.Result == "" || run.Source != source || run.LiveVersion != latest {
			t.Fatalf("unexpected %s: %+v", source, run)
		}
	}
	after, err := m.Workspace(ctx)
	if err != nil || after.Revision != before.Revision || after.ActiveVersion != latest || len(after.Versions) != len(before.Versions) || after.Active.ConversationPolicy != "" || after.Draft.ConversationPolicy != "" {
		t.Fatal("preview changed saved configuration", err)
	}
	if err = m.Save(ctx, before.Revision, candidate, "1"); err != nil {
		t.Fatal(err)
	}
	if _, err = m.StartDebug(ctx, "1", req); !errors.Is(err, ErrConflict) {
		t.Fatal("stale comparison accepted", err)
	}
	applied, version, err := m.ActiveFor(ctx, "another-user")
	if err != nil || version == latest || !strings.Contains(applied.Config.Guidance(), candidate.ConversationPolicy) || applied.Config.Guard(500, nil).ValidateOutput("试答限制词") == nil {
		t.Fatal("saved policies did not take effect", err)
	}
	checkpointLifecycle(t, repo)
	raw, _ := json.Marshal(w)
	if strings.Contains(string(raw), "definition_json") || strings.Contains(string(raw), "apiKey") {
		t.Fatal("private persistence data exposed")
	}
}
