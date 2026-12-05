package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/askxuan/ai-service/internal/agentops"
	"github.com/askxuan/ai-service/internal/config"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/platformcatalog"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/ai-service/internal/types"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestPlatformCapabilityDiscoveryRespectsCustomerVersionAndClassicMode(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn := sqlx.NewSqlConnFromDB(db)
	rollout := agentops.Rollout{VersionID: 8, StableVersion: 7, Percentage: 50, Revision: 3}
	client, err := platformcatalog.New("")
	if err != nil {
		t.Fatal(err)
	}
	s := &svc.ServiceContext{
		AgentOps:        &agentops.Manager{Repo: &agentops.SQLRepository{DB: conn}, RuntimeMode: "harness", LiveEnabled: true},
		PlatformCatalog: client,
		AIConfig:        config.AIConf{HarnessEnabled: true},
	}
	request := func(user, role string) (int, types.AIPlatformCapabilitiesResp) {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/ai/platform-capabilities", nil)
		r.Header.Set("X-User-Id", user)
		r.Header.Set("X-User-Type", role)
		w := httptest.NewRecorder()
		platformCapabilitiesHandler(s)(w, r)
		var out struct {
			Code int
			Data types.AIPlatformCapabilitiesResp
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "internal operator guidance") {
			t.Fatalf("unsafe discovery response: %s %v", w.Body.String(), err)
		}
		return out.Code, out.Data
	}
	for _, denied := range []struct{ id, role string }{{"", "user"}, {"1", "admin"}, {"1", "service"}} {
		if code, _ := request(denied.id, denied.role); code == 0 {
			t.Fatal("discovery accepted a noncustomer identity")
		}
	}
	for _, test := range []struct {
		version  int64
		policies []platformcatalog.CapabilityPolicy
		count    int
		harness  bool
	}{
		{7, nil, 7, true},
		{8, []platformcatalog.CapabilityPolicy{{Code: "temple_service", Enabled: true, Guidance: "internal operator guidance"}}, 1, true},
		{8, []platformcatalog.CapabilityPolicy{}, 0, true},
		{8, []platformcatalog.CapabilityPolicy{{Code: "temple_service", Enabled: true}}, 0, false},
	} {
		s.AIConfig.HarnessEnabled = test.harness
		if test.harness {
			s.AgentOps.RuntimeMode = "harness"
		} else {
			s.AgentOps.RuntimeMode = "classic"
		}
		frozen := agentops.Frozen{
			Config:   agentops.Config{Name: "版本", PlatformCapabilities: test.policies},
			Skills:   []model.AISkill{{Code: "general", Status: model.SkillStatusEnabled}},
			Approval: &agentops.EvaluationApproval{Engine: s.AgentOps.RuntimeMode},
		}
		raw, _ := json.Marshal(frozen)
		mock.ExpectQuery("SELECT version_id,stable_version,percentage,revision FROM ai_agent_rollout").WillReturnRows(sqlmock.NewRows([]string{"version_id", "stable_version", "percentage", "revision"}).AddRow(rollout.VersionID, rollout.StableVersion, rollout.Percentage, rollout.Revision))
		mock.ExpectQuery("SELECT id,definition_json,actor,note,create_time FROM ai_agent_version").WithArgs(test.version).WillReturnRows(sqlmock.NewRows([]string{"id", "definition_json", "actor", "note", "create_time"}).AddRow(test.version, string(raw), "fixture", "fixture", "2026-12-05"))
		user := ""
		for i := 1; i < 1000; i++ {
			if subject := strconv.Itoa(i); rollout.Select(subject) == test.version {
				user = subject
				break
			}
		}
		code, got := request(user, "user")
		if code != 0 || got.Version != test.version || got.List == nil || len(got.List) != test.count {
			t.Fatalf("discovery missed selected policy: code=%d result=%+v", code, got)
		}
		if test.count == 1 && (got.List[0].Code != "temple_service" || got.List[0].ToolName != platformcatalog.LookupToolName || got.List[0].Destination != "/c/temples/:templeId/booking") {
			t.Fatalf("booking is missing its public metadata: %+v", got.List[0])
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
