package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/askxuan/ai-service/internal/agent"
	"github.com/askxuan/ai-service/internal/askagent"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/reportdoc"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/ai-service/internal/types"
	"github.com/askxuan/common"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"strings"
	"time"
)

type ReportProduct struct {
	InputSchema   json.RawMessage `json:"inputSchema,omitempty" db:"-"`
	ToolConfig    string          `json:"-" db:"tool_config"`
	Ready         bool            `json:"ready" db:"-"`
	ExecutionNote string          `json:"executionNote" db:"-"`
	Code          string          `json:"code" db:"code"`
	Title         string          `json:"title" db:"title"`
	Subtitle      string          `json:"subtitle" db:"subtitle"`
	PriceCents    int64           `json:"priceCents" db:"price_cents"`
	PointsPrice   int64           `json:"pointsPrice" db:"points_price"`
	ChaptersJSON  string          `json:"-" db:"chapters_json"`
	Chapters      []string        `json:"chapters" db:"-"`
	Version       string          `json:"version" db:"version"`
}
type Report struct {
	DocumentJSON    string              `json:"-" db:"document_json"`
	Document        *reportdoc.Document `json:"document,omitempty" db:"-"`
	GenerationStage string              `json:"generationStage" db:"generation_stage"`
	ID              int64               `json:"id" db:"id"`
	ReportNo        string              `json:"reportNo" db:"report_no"`
	UserID          string              `json:"-" db:"user_id"`
	SkillCode       string              `json:"skillCode" db:"skill_code"`
	Title           string              `json:"title" db:"title"`
	Version         string              `json:"version" db:"version"`
	Question        string              `json:"question" db:"question"`
	InputsJSON      string              `json:"-" db:"inputs_json"`
	ChaptersJSON    string              `json:"-" db:"chapters_json"`
	Chapters        []string            `json:"chapters" db:"-"`
	PriceCents      int64               `json:"priceCents" db:"price_cents"`
	PointsPrice     int64               `json:"pointsPrice" db:"points_price"`
	Status          string              `json:"status" db:"status"`
	Summary         string              `json:"summary" db:"summary"`
	Content         string              `json:"content" db:"content"`
	ErrorMessage    string              `json:"errorMessage" db:"error_message"`
	PointsPaid      int64               `json:"-" db:"points_paid"`
	Unlocked        bool                `json:"unlocked" db:"-"`
	CreatedAt       string              `json:"createdAt" db:"created_at"`
}

const reportCols = `document_json,generation_stage,id,report_no,user_id,skill_code,title,version,question,inputs_json,chapters_json,price_cents,points_price,status,summary,content,error_message,points_paid,created_at`

// Only settled cash or a funded isolated demo-wallet payment unlocks content.
// A refund in progress or completed
// revokes access; failed refunds do not. Growth discounts use their frozen gross
// and paid snapshot rather than comparing discounted cash with the list price.
const reportCashEntitlementSQL = `SELECT COUNT(*) FROM askxuan_payment.payment p
 WHERE p.order_type='ai_report' AND p.order_no=? AND p.user_id=? AND p.status='success'
 AND (p.channel IN ('balance','wechat','alipay','stripe') OR (p.channel='mock' AND p.trade_no=CONCAT('SIM-',p.payment_no)) OR (p.channel='demo_balance' AND EXISTS (
 SELECT 1 FROM askxuan_payment.demo_wallet_ledger d WHERE d.user_id=p.user_id AND d.event_key=CONCAT('pay:',p.payment_no)
 AND d.reference_no=p.payment_no AND d.kind='payment' AND d.available_delta=-CAST(ROUND(p.amount*100) AS SIGNED)))) AND p.amount>0
 AND NOT EXISTS (SELECT 1 FROM askxuan_payment.refund r WHERE r.payment_id=p.id AND r.status IN ('pending','processing','success'))
 AND (CAST(ROUND(p.amount*100) AS SIGNED)=? OR EXISTS (
 SELECT 1 FROM askxuan_payment.growth_transaction g WHERE g.payment_id=p.id AND g.user_id=p.user_id
 AND g.order_type=p.order_type AND g.order_no=p.order_no AND g.gross_cents=?
 AND g.paid_cents=CAST(ROUND(p.amount*100) AS SIGNED) AND g.refund_cents=0))`

var reportSelectCols = strings.Replace(reportCols, "document_json", "COALESCE(document_json,'') document_json", 1)

type ReportRequest struct {
	Attachments []types.AIImageAttachment `json:"attachments,omitempty"`
	SkillCode   string                    `json:"skillCode"`
	Question    string                    `json:"question"`
	Inputs      map[string]interface{}    `json:"inputs"`
	RequestKey  string                    `json:"requestKey"`
}

func ReportProducts(ctx context.Context, s *svc.ServiceContext) ([]ReportProduct, error) {
	list := make([]ReportProduct, 0)
	err := s.DB.QueryRowsPartialCtx(ctx, &list, `SELECT p.code,p.title,p.subtitle,p.price_cents,p.points_price,p.chapters_json,p.version,COALESCE(CAST(s.tool_config AS CHAR),'{}') tool_config FROM ai_report_product p JOIN ai_skill s ON s.code=p.code WHERE p.enabled=1 AND s.status='enabled' ORDER BY s.sort_order`)
	if err != nil {
		return nil, err
	}
	if s.AgentVersion > 0 || s.PublishedAgent != nil {
		skills, err := s.SkillModel.List(ctx, model.SkillStatusEnabled)
		if err != nil {
			return nil, err
		}
		enabled := make(map[string]*model.AISkill, len(skills))
		for _, skill := range skills {
			enabled[skill.Code] = skill
		}
		filtered := make([]ReportProduct, 0, len(list))
		for _, product := range list {
			skill := enabled[product.Code]
			if skill == nil {
				continue
			}
			product.ToolConfig = skill.ToolConfig
			product.Version = reportAgentVersion(product.Version, s.AgentVersion)
			if topic := s.PublishedAgent.Topic(product.Code); topic != nil {
				form, err := topic.Form(enabled)
				if err != nil {
					return nil, err
				}
				product.InputSchema, _ = json.Marshal(form)
				chapters, _ := json.Marshal(topic.Chapters)
				product.ChaptersJSON = string(chapters)
			}
			filtered = append(filtered, product)
		}
		list = filtered
	}
	for i := range list {
		list[i].PointsPrice = 0 // Legacy response key only; AI has no points price.
		_ = json.Unmarshal([]byte(list[i].ChaptersJSON), &list[i].Chapters)
		cfg, e := agent.ParseToolConfig(list[i].ToolConfig)
		list[i].Ready = e == nil
		list[i].ExecutionNote = "AI 文化参考 · 不含计算图盘"
		if e != nil {
			list[i].ExecutionNote = "配置暂不可用"
		}
		if cfg.Enabled {
			list[i].Ready = s.MCP.Configured(cfg)
			list[i].ExecutionNote = "解读前调用计算工具"
			if !list[i].Ready {
				list[i].ExecutionNote = "计算工具尚未配置，请稍后再试"
			}
		}
	}
	for i := range list {
		requiredTools := agent.RequiredReportTools(list[i].Code)
		for _, code := range requiredTools {
			if s.SkillModel == nil {
				list[i].Ready = false
				list[i].ExecutionNote = "计算能力暂不可用"
				break
			}
			skill, e := s.SkillModel.FindByCode(ctx, code)
			if e != nil || skill.Status != model.SkillStatusEnabled {
				list[i].Ready = false
				list[i].ExecutionNote = "计算能力暂未开放"
				break
			}
			cfg, e := agent.ParseToolConfig(skill.ToolConfig)
			if e != nil || !cfg.Enabled || !s.MCP.Configured(cfg) {
				list[i].Ready = false
				list[i].ExecutionNote = "计算能力暂不可用"
				break
			}
		}
		if list[i].Ready && len(requiredTools) > 0 {
			list[i].ExecutionNote = "排盘图表 + AI 专题解读"
			if agent.IsTopicTool(list[i].Code) {
				list[i].ExecutionNote = "工具核验依据 + AI 专题解读"
			}
		}
		if list[i].Code == "face_palm" {
			if _, e := reportVisionModel(ctx, s); e != nil {
				list[i].Ready = false
				list[i].ExecutionNote = "图片分析模型暂未开放"
			}
		}
	}

	return list, err
}
func ReportGet(ctx context.Context, s *svc.ServiceContext, user string, id int64) (*Report, error) {
	var r Report
	if err := s.DB.QueryRowPartialCtx(ctx, &r, `SELECT `+reportSelectCols+` FROM ai_report WHERE id=? AND user_id=?`, id, user); err != nil {
		return nil, common.ErrForbidden
	}
	// A refund revokes cash access immediately. Client claims never grant access.
	var paid int64
	if err := s.DB.QueryRowCtx(ctx, &paid, reportCashEntitlementSQL, r.ReportNo, user, r.PriceCents, r.PriceCents); err != nil {
		return nil, err
	}
	r.Question = personalQuestion(r.Title, r.Question)
	r.Unlocked = r.Status == "ready" && paid > 0
	r.PointsPrice = 0
	_ = json.Unmarshal([]byte(r.ChaptersJSON), &r.Chapters)
	r.Document = nil // SQL reflection can allocate nested pointers even for db:"-" fields.
	if !r.Unlocked {
		r.Content = ""
	} else if r.DocumentJSON != "" {
		var doc reportdoc.Document
		if json.Unmarshal([]byte(r.DocumentJSON), &doc) == nil {
			// Raw evidence stays private; the reader receives normalized chart blocks.
			doc.Evidence = nil
			r.Document = &doc
		}
	}
	return &r, nil
}
func ReportList(ctx context.Context, s *svc.ServiceContext, user string, page int) ([]Report, error) {
	if page < 1 {
		page = 1
	}
	if page > 10000 {
		return nil, common.ErrParam
	}
	rows := make([]Report, 0)
	// List never contains paid content or personal structured inputs.
	err := s.DB.QueryRowsPartialCtx(ctx, &rows, `SELECT id,report_no,user_id,skill_code,title,version,question,'{}' inputs_json,chapters_json,price_cents,points_price,status,summary,'' content,error_message,points_paid,created_at FROM ai_report WHERE user_id=? ORDER BY id DESC LIMIT 20 OFFSET ?`, user, (page-1)*20)
	for i := range rows {
		rows[i].Question = personalQuestion(rows[i].Title, rows[i].Question)
		rows[i].PointsPrice = 0
		var paid int64
		if err == nil {
			err = s.DB.QueryRowCtx(ctx, &paid, reportCashEntitlementSQL, rows[i].ReportNo, user, rows[i].PriceCents, rows[i].PriceCents)
		}
		rows[i].Unlocked = rows[i].Status == "ready" && paid > 0
		_ = json.Unmarshal([]byte(rows[i].ChaptersJSON), &rows[i].Chapters)
	}
	return rows, err
}
func ReportCreate(ctx context.Context, s *svc.ServiceContext, user string, req ReportRequest) (*Report, error) {
	if len(req.RequestKey) < 8 || len(req.RequestKey) > 64 {
		return nil, common.ErrParam
	}
	var existing int64
	err := s.DB.QueryRowCtx(ctx, &existing, `SELECT id FROM ai_report WHERE user_id=? AND request_key=?`, user, req.RequestKey)
	if err == nil {
		return ReportGet(ctx, s, user, existing)
	}
	if !errors.Is(err, sqlx.ErrNotFound) {
		return nil, err
	}
	products, err := ReportProducts(ctx, s)
	if err != nil {
		return nil, err
	}
	var p *ReportProduct
	for i := range products {
		if products[i].Code == req.SkillCode {
			p = &products[i]
		}
	}
	if p == nil {
		return nil, common.ErrParam
	}
	if !p.Ready {
		return nil, common.NewBizError(50301, p.ExecutionNote)
	}
	req.Question = personalQuestion(p.Title, req.Question)
	if req.Question == "" && overviewFocus[req.SkillCode] == "" {
		return nil, common.ErrParam
	}
	skill, err := s.SkillModel.FindByCode(ctx, req.SkillCode)
	if err != nil {
		return nil, err
	}
	skillSchema := agent.GuidedInputSchema(skill.Code, skill.InputSchema)
	form := string(p.InputSchema)
	if form == "" {
		form = skillSchema
	}
	inputs, err := s.Guard.Validate(form, req.Question, req.Inputs)
	if err != nil {
		return nil, common.ErrParamInvalid
	}
	toolInputs := inputs
	if len(p.InputSchema) > 0 {
		raw, _ := json.Marshal(askagent.FilterFacts(skillSchema, req.Inputs))
		toolInputs = string(raw)
	}
	if _, err := agent.BuildToolArguments(req.SkillCode, req.Question, toolInputs, time.Now()); err != nil {
		return nil, common.ErrParamInvalid
	}
	if req.SkillCode == "marriage" {
		for _, facts := range []map[string]any{req.Inputs, reportPartnerFacts(req.Inputs)} {
			raw, _ := json.Marshal(facts)
			args, e := agent.BuildToolArguments("bazi", req.Question, string(raw), time.Now())
			if e != nil || args == "" {
				return nil, common.ErrParamInvalid
			}
		}
	}
	if len(req.Attachments) > 0 || req.SkillCode == "face_palm" {
		if len(req.Attachments) != 1 || req.SkillCode != "face_palm" {
			return nil, common.ErrParamInvalid
		}
		if _, e := encodeAttachments(req.Attachments); e != nil {
			return nil, common.ErrParamInvalid
		}
		if _, e := reportVisionModel(ctx, s); e != nil {
			return nil, common.NewBizError(50301, "图片分析模型暂不可用，请稍后再试")
		}
		stored := map[string]any{}
		_ = json.Unmarshal([]byte(inputs), &stored)
		stored["_reportImages"] = req.Attachments
		raw, _ := json.Marshal(stored)
		inputs = string(raw)
	}
	if err = s.UsageModel.Acquire(ctx, user, s.AIConfig.MinuteRequestLimit, s.AIConfig.DailyRequestLimit); err != nil {
		return nil, common.ErrTooManyRequest
	}
	result, err := s.DB.ExecCtx(ctx, `INSERT INTO ai_report(report_no,user_id,request_key,skill_code,title,version,question,inputs_json,chapters_json,price_cents,points_price,summary,content) VALUES(?,?,?,?,?,?,?,?,?,?,?,'','')`, "AR"+strings.ReplaceAll(uuid.NewString(), "-", ""), user, req.RequestKey, p.Code, p.Title, p.Version, req.Question, inputs, p.ChaptersJSON, p.PriceCents, p.PointsPrice)
	if err != nil {
		if e := s.DB.QueryRowCtx(ctx, &existing, `SELECT id FROM ai_report WHERE user_id=? AND request_key=?`, user, req.RequestKey); e == nil {
			return ReportGet(ctx, s, user, existing)
		}
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	go generateReport(s, id)
	return ReportGet(ctx, s, user, id)
}
func ReportRetry(ctx context.Context, s *svc.ServiceContext, user string, id int64) (*Report, error) {
	// Expired jobs can be retried after process termination; CAS prevents concurrent retries.
	r, err := ReportGet(ctx, s, user, id)
	if err != nil {
		return nil, err
	}
	if r.Status == "ready" {
		return r, nil
	}
	if err = s.UsageModel.Acquire(ctx, user, s.AIConfig.MinuteRequestLimit, s.AIConfig.DailyRequestLimit); err != nil {
		return nil, common.ErrTooManyRequest
	}
	// Reports can run for up to ten minutes; only reclaim after that deadline
	// and a recovery buffer, never while a reasoning/tool generation is active.
	res, err := s.DB.ExecCtx(ctx, `UPDATE ai_report SET status='generating',version=?,error_message='',updated_at=CURRENT_TIMESTAMP WHERE id=? AND user_id=? AND (status='failed' OR (status='generating' AND updated_at<DATE_SUB(NOW(),INTERVAL 15 MINUTE)))`, reportAgentVersion(r.Version, s.AgentVersion), id, user)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		go generateReport(s, id)
	}
	return ReportGet(ctx, s, user, id)
}
func generateReport(s *svc.ServiceContext, id int64) {
	ctx, cancel := context.WithTimeout(context.Background(), reportExecutionTimeout(s.AIConfig.TaskTimeoutSeconds))
	defer cancel()
	var r Report
	if err := s.DB.QueryRowPartialCtx(ctx, &r, `SELECT `+reportSelectCols+` FROM ai_report WHERE id=?`, id); err != nil {
		return
	}
	body, doc, usage, err := executeReport(ctx, s, &r)
	if s.UsageModel != nil {
		audit, finish := context.WithTimeout(context.Background(), 5*time.Second)
		e := model.RecordSpend(audit, s.DB, "report", model.UsageRecord{UserID: r.UserID, Model: usage.Model, PromptTokens: usage.PromptTokens, CompletionTokens: usage.CompletionTokens})
		finish()
		if e != nil {
			logx.Errorf("报告用量记录失败 id=%d: %v", id, e)
		}
	}
	if err != nil || !validReportBody(body) || s.Guard.ValidateOutput(body.Content+body.Summary) != nil {
		failureCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		privateAudit, _ := json.Marshal(reportFailureAudit(doc))
		_, _ = s.DB.ExecCtx(failureCtx, `UPDATE ai_report SET status='failed',generation_stage='failed',document_json=?,provider=?,model=?,prompt_tokens=?,completion_tokens=?,cost_micros=?,error_message='报告暂未生成成功，请免费重试；尚未扣款' WHERE id=? AND status='generating'`, string(privateAudit), s.Provider.Name(), usage.Model, usage.PromptTokens, usage.CompletionTokens, modelCostMicros(s, usage.Model, usage), id)
		return
	}
	raw, _ := json.Marshal(doc)
	_, _ = s.DB.ExecCtx(ctx, `UPDATE ai_report SET status='ready',generation_stage='complete',summary=?,content=?,document_json=?,provider=?,model=?,prompt_tokens=?,completion_tokens=?,cost_micros=?,error_message='' WHERE id=? AND status='generating'`, body.Summary, body.Content, string(raw), s.Provider.Name(), usage.Model, usage.PromptTokens, usage.CompletionTokens, modelCostMicros(s, usage.Model, usage), id)
}

type reportBody struct {
	Summary string `json:"summary"`
	Content string `json:"content"`
}

func validReportBody(b reportBody) bool {
	return len([]rune(strings.TrimSpace(b.Content))) >= 300 && len([]rune(strings.TrimSpace(b.Summary))) >= 20 && len([]rune(b.Summary)) <= 500 && strings.Count(b.Content, "## ") >= 3
}

// A report-linked conversation is created only after server-side entitlement verification.
func ReportConversation(ctx context.Context, s *svc.ServiceContext, user string, id int64) (map[string]int64, error) {
	r, err := ReportGet(ctx, s, user, id)
	if err != nil {
		return nil, err
	}
	if !r.Unlocked || r.Status != "ready" {
		return nil, common.ErrForbidden
	}
	var sid int64
	err = s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		if err := tx.QueryRowCtx(ctx, &sid, `SELECT chat_session_id FROM ai_report WHERE id=? AND user_id=? FOR UPDATE`, id, user); err != nil {
			return err
		}
		if sid > 0 {
			var status string
			err := tx.QueryRowCtx(ctx, &status, `SELECT status FROM ai_session WHERE id=? AND user_id=? FOR UPDATE`, sid, user)
			if err == nil && status == model.SessionStatusActive {
				return nil
			}
			if err != nil && !errors.Is(err, sqlx.ErrNotFound) {
				return err
			}
			// A deleted follow-up must never be resurrected. The purchased report remains available.
		}
		result, err := tx.ExecCtx(ctx, `INSERT INTO ai_session(session_no,user_id,skill_code,selection_mode,skill_version,title,status) VALUES(?,?,'general','explicit','1.0',?,'active')`, strings.ReplaceAll(uuid.NewString(), "-", ""), user, "报告追问 · "+r.Title)
		if err != nil {
			return err
		}
		sid, err = result.LastInsertId()
		if err != nil {
			return err
		}
		_, err = tx.ExecCtx(ctx, `INSERT INTO ai_message(session_id,role,content,input_json,attachments_json,status) VALUES(?,'assistant',?,'{}','[]','completed')`, sid, "已关联《"+r.Title+"》报告及原始资料。请直接提出你想深入了解的问题；需要新增计算时，我会选择相应工具。")
		if err != nil {
			return err
		}
		_, err = tx.ExecCtx(ctx, `UPDATE ai_report SET chat_session_id=? WHERE id=?`, sid, id)
		return err
	})
	return map[string]int64{"sessionId": sid}, err
}

// ai_report.version is VARCHAR(20); retain the product prefix when it fits.
func reportAgentVersion(base string, version int64) string {
	base = strings.Split(base, "@a")[0]
	if version <= 0 {
		return base
	}
	suffix := fmt.Sprintf("@a%d", version)
	if len(suffix) >= 20 {
		return suffix[1:]
	}
	runes := []rune(base)
	if len(runes) > 20-len(suffix) {
		runes = runes[:20-len(suffix)]
	}
	return string(runes) + suffix
}

func reportVisionModel(ctx context.Context, s *svc.ServiceContext) (string, error) {
	if s.Models == nil {
		return "", provider.ErrModelNeedsVision
	}
	models, err := s.Models.CustomerList(ctx, nil)
	if err != nil {
		return "", err
	}
	if models.DefaultVisionModel == "" {
		return "", provider.ErrModelNeedsVision
	}
	return models.DefaultVisionModel, nil
}

// Failed drafts and raw tool payloads never become readable reports.
func reportFailureAudit(doc reportdoc.Document) reportdoc.Document {
	audit := reportdoc.Document{Version: doc.Version, Runtime: doc.Runtime, ModelCalls: doc.ModelCalls, ToolCalls: doc.ToolCalls, Blocks: []reportdoc.Block{}}
	for _, evidence := range doc.Evidence {
		if evidence.Tool == "report_calibration" {
			audit.Evidence = append(audit.Evidence, evidence)
		}
	}
	return audit
}
