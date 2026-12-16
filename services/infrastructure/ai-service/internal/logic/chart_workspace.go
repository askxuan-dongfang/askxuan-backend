package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/bits"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/askxuan/ai-service/internal/agent"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/reportdoc"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/ai-service/internal/types"
	"github.com/askxuan/common"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ChartRequest struct {
	Tosses     []int          `json:"tosses,omitempty"`
	Skill      string         `json:"skill"`
	Title      string         `json:"title"`
	Inputs     map[string]any `json:"inputs"`
	MessageID  int64          `json:"messageId"`
	ReportID   int64          `json:"reportId"`
	RequestKey string         `json:"requestKey"`
}
type Chart struct {
	ID       int64             `db:"id" json:"id"`
	Title    string            `db:"title" json:"title"`
	Skill    string            `db:"skill_code" json:"skill"`
	Origin   string            `db:"origin" json:"origin"`
	SourceID int64             `db:"source_id" json:"sourceId,omitempty"`
	Created  string            `db:"created_at" json:"createdAt"`
	Raw      string            `db:"payload" json:"-"`
	Blocks   []reportdoc.Block `db:"-" json:"blocks,omitempty"`
}

const chartColumns = "id,title,skill_code,origin,source_id,created_at"

func ChartList(ctx context.Context, s *svc.ServiceContext, user string, before int64) ([]Chart, error) {
	rows := []Chart{}
	if before < 0 {
		return nil, common.ErrParam
	}
	err := s.DB.QueryRowsPartialCtx(ctx, &rows, "SELECT "+chartColumns+" FROM ai_chart_snapshot WHERE user_id=? AND (?=0 OR id<?) ORDER BY id DESC LIMIT 40", user, before, before)
	return rows, err
}

func ChartGet(ctx context.Context, s *svc.ServiceContext, user string, id int64) (Chart, error) {
	var row Chart
	e := s.DB.QueryRowPartialCtx(ctx, &row, "SELECT "+chartColumns+",CAST(blocks AS CHAR) payload FROM ai_chart_snapshot WHERE user_id=? AND id=?", user, id)
	if errors.Is(e, sqlx.ErrNotFound) {
		return Chart{}, common.ErrForbidden
	}
	if e != nil {
		return Chart{}, e
	}
	if row.Origin == "report" {
		r, err := ReportGet(ctx, s, user, row.SourceID)
		if err != nil || !r.Unlocked || r.Document == nil {
			return Chart{}, common.ErrForbidden
		}
		row.Blocks = r.Document.Blocks
	} else if e = json.Unmarshal([]byte(row.Raw), &row.Blocks); e != nil {
		return Chart{}, e
	}
	row.Raw = ""
	return row, nil
}

// New charts are calculated here. Neither chat text nor an uploaded JSON
// document can supply the facts used by a follow-up.
func ChartSave(ctx context.Context, s *svc.ServiceContext, user string, req ChartRequest) (Chart, error) {
	req.Title = strings.TrimSpace(req.Title)
	if user == "" || utf8.RuneCountInString(req.Title) > 100 || req.MessageID < 0 || req.ReportID < 0 || req.MessageID > 0 && req.ReportID > 0 {
		return Chart{}, common.ErrParamInvalid
	}
	origin, source, key := "direct", int64(0), "direct:"+req.RequestKey
	if req.ReportID > 0 {
		origin, source, key = "report", req.ReportID, fmt.Sprintf("report:%d", req.ReportID)
	} else if req.MessageID > 0 {
		origin, source, key = "chat", req.MessageID, fmt.Sprintf("chat:%d", req.MessageID)
	} else if len(req.RequestKey) < 8 || len(req.RequestKey) > 64 {
		return Chart{}, common.ErrParamInvalid
	}
	var id int64
	lookup := "SELECT id FROM ai_chart_snapshot WHERE user_id=? AND request_key=?"
	err := s.DB.QueryRowCtx(ctx, &id, lookup, user, key)
	if err == nil {
		return ChartGet(ctx, s, user, id)
	}
	if !errors.Is(err, sqlx.ErrNotFound) {
		return Chart{}, err
	}
	blocks := []reportdoc.Block{}
	var skill, title string
	switch origin {
	case "report":
		r, e := ReportGet(ctx, s, user, source)
		if e != nil || !r.Unlocked || r.Document == nil || len(r.Document.Blocks) == 0 {
			return Chart{}, common.ErrForbidden
		}
		title, skill = r.Title, r.SkillCode
	case "chat":
		var raw string
		e := s.DB.QueryRowCtx(ctx, &raw, `SELECT CAST(m.input_json AS CHAR) FROM ai_message m JOIN ai_session s ON m.session_id=s.id WHERE m.id=? AND s.user_id=? AND s.status='active' AND m.role='assistant' AND m.status='completed'`, source, user)
		if e != nil {
			return Chart{}, common.ErrForbidden
		}
		state := types.AssistantAgentState(raw)
		if state == nil || len(state.Charts) == 0 {
			return Chart{}, common.ErrParamInvalid
		}
		blocks = state.Charts
		for _, b := range blocks {
			if b.Title != "排盘时间核对" && b.Title != "采用的地区坐标" {
				skill, title = b.Source, b.Title
				break
			}
		}
		if skill == "" {
			return Chart{}, common.ErrParamInvalid
		}
	default:
		if !slices.Contains([]string{"bazi", "ziwei", "qimen", "liuyao", "tarot", "meihua", "taiyi", "xiaoliuren", "daliuren", "astrology", "almanac", "naming", "fengshui", "date_select", "fortune"}, req.Skill) {
			return Chart{}, common.ErrParamInvalid
		}
		sk, e := s.SkillModel.FindByCode(ctx, req.Skill)
		if e != nil || sk.Status != model.SkillStatusEnabled {
			return Chart{}, common.ErrForbidden
		}
		cfg, e := agent.ParseToolConfig(sk.ToolConfig)
		if e != nil || !cfg.Enabled || cfg.Tool != req.Skill {
			return Chart{}, common.ErrForbidden
		}
		var receipt reportdoc.Block
		if req.Tosses != nil {
			if sk.Code != "liuyao" {
				return Chart{}, common.ErrParamInvalid
			}
			req.Inputs, receipt, e = coinCast(req.Tosses, req.Inputs)
			if e != nil {
				return Chart{}, e
			}
		}
		fields, e := s.Guard.Validate(agent.GuidedInputSchema(sk.Code, sk.InputSchema), agent.OverviewTask, req.Inputs)
		if e != nil {
			return Chart{}, common.ErrParamInvalid
		}
		args, e := agent.BuildToolArguments(sk.Code, agent.OverviewTask, fields, time.Now())
		if e != nil || args == "" {
			return Chart{}, common.NewBizError(40001, "请核对排盘资料和时间")
		}
		if e = s.UsageModel.Acquire(ctx, user, s.AIConfig.MinuteRequestLimit, s.AIConfig.DailyRequestLimit); e != nil {
			return Chart{}, common.ErrTooManyRequest
		}
		m := &reportMCP{s: s, cache: map[string]string{}, doc: reportdoc.New()}
		raw, e := m.Call(ctx, sk.ToolConfig, args)
		if e != nil || len(m.doc.Blocks) == 0 {
			return Chart{}, common.NewBizError(50301, "未取得有效盘面，请检查资料后重试")
		}
		var params map[string]any
		if err := json.Unmarshal([]byte(args), &params); err != nil {
			return Chart{}, err
		}
		c := computedChart{sk.Code, params, reportdoc.Structured(raw)}
		if note := chartConvention(sk.Code, c.args, c.data); note != "" {
			m.doc.Blocks = append(m.doc.Blocks, reportdoc.Block{Kind: "pairs", Title: "排盘口径", Source: sk.Code, Items: []reportdoc.Item{{Label: "核对提示", Value: note}}})
		}
		if s.DetailedReports {
			if _, e = m.details(ctx, &Report{SkillCode: sk.Code}, []computedChart{c}, req.Inputs); e != nil {
				return Chart{}, common.NewBizError(50301, "主盘和详查未通过核对，请稍后重试")
			}
		}
		if req.Tosses != nil {
			m.doc.Blocks = append(m.doc.Blocks, receipt)
		}
		title, skill, blocks = sk.Name, sk.Code, m.doc.Blocks
	}
	if req.Title != "" {
		title = req.Title
	}
	raw, e := json.Marshal(blocks)
	if e != nil {
		return Chart{}, e
	}
	res, e := s.DB.ExecCtx(ctx, `INSERT INTO ai_chart_snapshot(user_id,request_key,title,skill_code,origin,source_id,blocks) VALUES(?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)`, user, key, title, skill, origin, source, string(raw))
	if e != nil {
		return Chart{}, e
	}
	id, e = res.LastInsertId()
	if e != nil {
		return Chart{}, e
	}
	return ChartGet(ctx, s, user, id)
}

func ChartRemove(ctx context.Context, s *svc.ServiceContext, user string, id int64) error {
	r, err := s.DB.ExecCtx(ctx, "DELETE FROM ai_chart_snapshot WHERE user_id=? AND id=?", user, id)
	if err != nil {
		return err
	}
	if n, e := r.RowsAffected(); e != nil || n != 1 {
		return common.ErrForbidden
	}
	return nil
}

func attachCharts(ctx context.Context, s *svc.ServiceContext, user, raw string, ids []int64) (string, error) {
	if len(ids) == 0 {
		return raw, nil
	}
	if !s.AIConfig.HarnessEnabled || len(ids) > 2 || len(ids) == 2 && ids[0] == ids[1] {
		return "", common.ErrParamInvalid
	}
	for _, id := range ids {
		if id < 1 {
			return "", common.ErrParamInvalid
		}
		if _, e := ChartGet(ctx, s, user, id); e != nil {
			return "", e
		}
	}
	fields := map[string]any{}
	if err := json.Unmarshal([]byte(raw), &fields); err != nil || fields == nil {
		return "", common.ErrParamInvalid
	}
	fields["_chartIds"] = ids
	b, err := json.Marshal(fields)
	return string(b), err
}

// Each low bit is one coin, 0 means 字 (2), 1 means 背 (3). The existing
// select-mode MCP accepts the six lines in bottom-to-top order.
func coinCast(throws []int, fields map[string]any) (map[string]any, reportdoc.Block, error) {
	var block reportdoc.Block
	if len(throws) != 6 {
		return nil, block, common.ErrParamInvalid
	}
	block = reportdoc.Block{Kind: "table", Title: "六次投币", Source: "liuyao", Columns: []string{"爻位", "三枚铜钱", "合计", "爻象"}}
	var original, changed strings.Builder
	for i, mask := range throws {
		if mask < 0 || mask > 7 {
			return nil, reportdoc.Block{}, common.ErrParamInvalid
		}
		value := 6 + bits.OnesCount(uint(mask))
		line := byte('0' + value%2)
		original.WriteByte(line)
		if value == 6 || value == 9 {
			line ^= 1
		}
		changed.WriteByte(line)
		faces := make([]string, 3)
		for j := range faces {
			faces[j] = []string{"字", "背"}[(mask>>j)&1]
		}
		block.Rows = append(block.Rows, []string{[]string{"初爻", "二爻", "三爻", "四爻", "五爻", "上爻"}[i], strings.Join(faces, " · "), fmt.Sprint(value), []string{"老阴", "少阳", "少阴", "老阳"}[value-6]})
	}
	args := map[string]any{"method": "select", "hexagramName": original.String()}
	for _, key := range []string{"yongShenTarget", "timeBasis", "location"} {
		if v, ok := fields[key]; ok {
			args[key] = v
		}
	}
	if changed.String() != original.String() {
		args["changedHexagramName"] = changed.String()
	}
	return args, block, nil
}
