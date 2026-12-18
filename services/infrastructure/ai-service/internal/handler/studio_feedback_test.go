package handler

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/askxuan/ai-service/internal/svc"
	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func TestStudioFeedbackOwnership(t *testing.T) {
	dsn := os.Getenv("AI_AGENT_OPS_TEST_DSN")
	if dsn == "" {
		t.Skip("requires local feedback database")
	}
	cfg, e := mysql.ParseDSN(dsn)
	if e != nil || cfg.DBName != "askxuan_agentops_test" || !strings.HasPrefix(cfg.Addr, "127.0.0.1:") {
		t.Fatal("requires isolated database")
	}
	db := sqlx.NewMysql(dsn)
	sqlx.DisableLog()
	migration, e := os.ReadFile("../../../../../scripts/db/20261218_ai_studio_feedback.sql")
	if e != nil {
		t.Fatal(e)
	}
	for _, stmt := range []string{
		strings.ReplaceAll(string(migration), "askxuan_ai.", ""),
		"TRUNCATE TABLE ai_assistant_feedback",
		"CREATE TEMPORARY TABLE ai_session (id bigint,user_id varchar(10),skill_code varchar(32),status varchar(10))",
		"CREATE TEMPORARY TABLE ai_message (id bigint,session_id bigint,run_id bigint,role varchar(15),status varchar(15))",
		"INSERT INTO ai_session VALUES (9,'4','general','active')",
		"INSERT INTO ai_message VALUES (18,9,20,'assistant','completed'),(19,9,21,'assistant','running'),(22,9,21,'user','completed')",
	} {
		if _, e = db.Exec(stmt); e != nil {
			t.Fatal(e)
		}
	}
	s := &svc.ServiceContext{DB: db}
	submit := func(user, msg, note string) bool {
		r := httptest.NewRequest("POST", "/", strings.NewReader(`{"category":"incorrect","note":"`+note+`"}`))
		r.Header.Set("X-User-Id", user)
		r.Header.Set("X-User-Type", "user")
		w := httptest.NewRecorder()
		answerFeedback(s)(w, pathvar.WithVars(r, map[string]string{"id": "9", "messageId": msg}))
		return strings.Contains(w.Body.String(), `"accepted":true`)
	}
	if submit("5", "18", "拒绝") || submit("4", "19", "未完成") || submit("4", "22", "非助手") || !submit("4", "18", "核对") || !submit("4", "18", "重复") || submit("5", "18", "越权") {
		t.Fatal("feedback acceptance mismatch")
	}
	manage := func(method, role, status, body string) string {
		r := httptest.NewRequest(method, "/?status="+status, strings.NewReader(body))
		r.Header.Set("X-User-Id", "1")
		r.Header.Set("X-User-Type", "admin")
		r.Header.Set("X-User-Roles", role)
		w := httptest.NewRecorder()
		studioFeedback(s)(w, pathvar.WithVars(r, map[string]string{"id": "1"}))
		return w.Body.String()
	}
	result := manage("GET", "platform_super", "open", "")
	if !strings.Contains(result, "核对") || strings.Contains(result, "重复") || strings.Contains(manage("GET", "staff", "open", ""), "核对") {
		t.Fatal("unexpected queue", result)
	}
	manage("PUT", "platform_super", "", `{"status":"resolved","resolution":"已复查"}`)
	if !strings.Contains(manage("GET", "platform_super", "resolved", ""), "已复查") {
		t.Fatal("resolution not recorded")
	}
}
