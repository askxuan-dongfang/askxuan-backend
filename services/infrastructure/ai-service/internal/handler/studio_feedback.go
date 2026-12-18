package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/common"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type issueInput struct {
	Category string `json:"category"`
	Note     string `json:"note"`
}

func (q *issueInput) valid() bool {
	q.Note = strings.TrimSpace(q.Note)
	switch q.Category {
	case "incorrect", "citation", "irrelevant", "unclear", "safety", "other":
		return utf8.RuneCountInString(q.Note) <= 300
	}
	return false
}
func readIssue(w http.ResponseWriter, r *http.Request, dest any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	return decoder.Decode(dest) == nil && decoder.Decode(new(any)) == io.EOF
}

func answerFeedback(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, e := resolveUserID(r, "")
		if e != nil {
			common.JsonError(w, e)
			return
		}
		var path struct {
			ID        int64 `path:"id"`
			MessageID int64 `path:"messageId"`
		}
		var q issueInput
		if httpx.ParsePath(r, &path) != nil || path.ID <= 0 || path.MessageID <= 0 || !readIssue(w, r, &q) || !q.valid() {
			common.JsonError(w, common.ErrParamInvalid)
			return
		}
		res, e := s.DB.ExecCtx(r.Context(), `INSERT INTO ai_assistant_feedback(message_id,run_id,skill_code,category,note)
  SELECT m.id,m.run_id,s.skill_code,?,? FROM ai_message m JOIN ai_session s ON s.id=m.session_id
  WHERE s.id=? AND m.id=? AND s.user_id=? AND s.status='active' AND m.role='assistant' AND m.status='completed'
  ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(ai_assistant_feedback.id)`, q.Category, q.Note, path.ID, path.MessageID, user)
		if e != nil {
			common.JsonError(w, common.ErrSystem)
			return
		}
		id, e := res.LastInsertId()
		if e != nil || id <= 0 {
			common.JsonError(w, common.ErrForbidden)
			return
		}
		common.Ok(w, map[string]bool{"accepted": true})
	}
}

type studioIssue struct {
	ID         int64  `db:"id" json:"id"`
	RunID      int64  `db:"run_id" json:"runId"`
	DebugID    string `db:"debug_id" json:"debugId"`
	SkillCode  string `db:"skill_code" json:"skillCode"`
	Category   string `db:"category" json:"category"`
	Note       string `db:"note" json:"note"`
	Status     string `db:"status" json:"status"`
	Resolution string `db:"resolution" json:"resolution"`
	CreatedAt  string `db:"created_at" json:"createdAt"`
}

func registerStudioFeedback(server *rest.Server, s *svc.ServiceContext) {
	const path = "/api/v1/ai/admin/agent/feedback"
	server.AddRoutes([]rest.Route{
		{Method: "POST", Path: "/api/v1/ai/sessions/:id/messages/:messageId/feedback", Handler: answerFeedback(s)},
		{Method: "GET", Path: path, Handler: studioFeedback(s)},
		{Method: "POST", Path: path, Handler: studioFeedback(s)},
		{Method: "PUT", Path: path + "/:id", Handler: studioFeedback(s)},
	})
}
func studioFeedback(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !reportPricingAdmin(r) {
			common.JsonError(w, common.ErrRoleForbidden)
			return
		}
		ctx := r.Context()
		switch r.Method {
		case "GET":
			status := r.URL.Query().Get("status")
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			if page < 1 {
				page = 1
			}
			if page > 10000 || (status != "open" && status != "resolved") {
				common.JsonError(w, common.ErrParamInvalid)
				return
			}
			rows := []studioIssue{}
			err := s.DB.QueryRowsCtx(ctx, &rows, `SELECT id,run_id,debug_id,skill_code,category,note,status,resolution,created_at FROM ai_assistant_feedback WHERE status=? ORDER BY id DESC LIMIT 21 OFFSET ?`, status, (page-1)*20)
			if err != nil {
				common.JsonError(w, common.ErrSystem)
				return
			}
			common.Ok(w, map[string]any{"list": rows[:min(len(rows), 20)], "hasMore": len(rows) > 20})
		case "POST":
			var q struct {
				issueInput
				DebugID string `json:"debugId"`
			}
			if s.AgentOps == nil || !readIssue(w, r, &q) || !q.valid() || q.DebugID == "" || len(q.DebugID) > 36 {
				common.JsonError(w, common.ErrParamInvalid)
				return
			}
			d, e := s.AgentOps.Debug(ctx, q.DebugID)
			if e != nil || d.Status == "running" || d.Status == "awaiting_input" {
				common.JsonError(w, common.ErrParamInvalid)
				return
			}
			_, e = s.DB.ExecCtx(ctx, "INSERT INTO ai_assistant_feedback(debug_id,skill_code,category,note) VALUES(?,?,?,?)", d.ID, d.SkillCode, q.Category, q.Note)
			if e != nil {
				common.JsonError(w, common.ErrSystem)
				return
			}
			common.Ok(w, true)
		case "PUT":
			var path struct {
				ID int64 `path:"id"`
			}
			var q struct {
				Status     string `json:"status"`
				Resolution string `json:"resolution"`
			}
			if httpx.ParsePath(r, &path) != nil || path.ID <= 0 || !readIssue(w, r, &q) || (q.Status != "open" && q.Status != "resolved") || utf8.RuneCountInString(q.Resolution) > 500 || (q.Status == "resolved" && strings.TrimSpace(q.Resolution) == "") {
				common.JsonError(w, common.ErrParamInvalid)
				return
			}
			res, err := s.DB.ExecCtx(ctx, "UPDATE ai_assistant_feedback SET status=?,resolution=?,handled_by=? WHERE id=? AND status<>?", q.Status, strings.TrimSpace(q.Resolution), r.Header.Get("X-User-Id"), path.ID, q.Status)
			if err != nil {
				common.JsonError(w, common.ErrSystem)
				return
			}
			if n, e := res.RowsAffected(); e != nil || n != 1 {
				common.JsonError(w, common.NewBizError(40901, "反馈已变化，请刷新后重试"))
				return
			}
			common.Ok(w, true)
		}
	}
}
