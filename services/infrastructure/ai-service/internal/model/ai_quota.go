package model

import (
	"context"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var (
	ErrChatDay      = errors.New("今日问答次数已用完，北京时间零点恢复")
	ErrChatMinute   = errors.New("提问较快，请下一分钟再试")
	ErrBudgetPaused = errors.New("今日免费问答已暂停，已保存的命盘和报告仍可查看")
	ErrOffTopic     = errors.New("这里提供问玄咨询、排盘解读和平台帮助，请换个相关问题")
	ErrQuotaChanged = errors.New("额度规则已更新，请刷新后再保存")
)

// Quota refusal is a normal transaction rollback, not a database outage.
// Do not count repeated limit hits towards go-zero's database circuit breaker.
func QuotaRejection(err error) bool {
	return errors.Is(err, ErrQuotaExceeded) || errors.Is(err, ErrChatDay) || errors.Is(err, ErrChatMinute) || errors.Is(err, ErrBudgetPaused) || errors.Is(err, ErrOffTopic)
}

type QuotaPolicy struct {
	Revision       int64   `json:"revision" db:"revision"`
	FreeDaily      int     `json:"freeDaily" db:"free_daily"`
	PointPrice     int     `json:"pointPrice" db:"point_price"`
	ReportGift     int     `json:"reportGift" db:"report_gift"`
	ChatMinute     int     `json:"chatMinute" db:"chat_minute"`
	ChartMinute    int     `json:"chartMinute" db:"chart_minute"`
	BudgetCents    int64   `json:"budgetCents" db:"budget_cents"`
	WarningPercent int     `json:"warningPercent" db:"warning_percent"`
	ScopeFilter    bool    `json:"scopeFilter" db:"scope_filter"`
	InputRate      float64 `json:"inputRate" db:"input_rate"`
	OutputRate     float64 `json:"outputRate" db:"output_rate"`
}

func (p QuotaPolicy) Valid() bool {
	return p.Revision > 0 && p.FreeDaily >= 0 && p.FreeDaily <= 10000 && p.PointPrice >= 0 && p.PointPrice <= 10000 &&
		p.ReportGift >= 0 && p.ReportGift <= 1000 && p.ChatMinute >= 1 && p.ChatMinute <= 600 && p.ChartMinute >= 1 && p.ChartMinute <= 600 &&
		p.BudgetCents >= 0 && p.BudgetCents <= 100000000 && p.WarningPercent >= 1 && p.WarningPercent <= 99 &&
		p.InputRate >= 0.0001 && p.InputRate <= 100000 && p.OutputRate >= 0.0001 && p.OutputRate <= 100000
}

const quotaColumns = "revision,free_daily,point_price,report_gift,chat_minute,chart_minute,budget_cents,warning_percent,scope_filter,input_rate,output_rate"

func ReadQuotaPolicy(ctx context.Context, db sqlx.Session) (p QuotaPolicy, err error) {
	err = db.QueryRowCtx(ctx, &p, "SELECT "+quotaColumns+" FROM ai_quota_policy WHERE id=1")
	if err == nil && !p.Valid() {
		err = errors.New("invalid quota policy")
	}
	return
}

func SaveQuotaPolicy(ctx context.Context, db sqlx.Session, p QuotaPolicy, actor string) error {
	if !p.Valid() {
		return errors.New("invalid quota policy")
	}
	res, err := db.ExecCtx(ctx, `UPDATE ai_quota_policy SET revision=revision+1,free_daily=?,point_price=?,report_gift=?,chat_minute=?,chart_minute=?,budget_cents=?,warning_percent=?,scope_filter=?,input_rate=?,output_rate=?,updated_by=? WHERE id=1 AND revision=?`, p.FreeDaily, p.PointPrice, p.ReportGift, p.ChatMinute, p.ChartMinute, p.BudgetCents, p.WarningPercent, p.ScopeFilter, p.InputRate, p.OutputRate, actor, p.Revision)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return ErrQuotaChanged
	}
	return err
}

var quotaZone = time.FixedZone("CST", 8*3600)

func QuotaDay(at time.Time) (int, time.Time) {
	t := at.In(quotaZone)
	y, m, d := t.Date()
	return y*10000 + int(m)*100 + d, time.Date(y, m, d, 0, 0, 0, 0, quotaZone)
}

func (p QuotaPolicy) Paused(cost int64) bool { return p.BudgetCents > 0 && cost >= p.BudgetCents*10000 }

func PointCredits(ctx context.Context, db sqlx.Session, user string) (int64, error) {
	var credits int64
	err := db.QueryRowCtx(ctx, &credits, "SELECT COUNT(*) FROM ai_question_credit WHERE user_id=? AND message_id IS NULL", user)
	return credits, err
}

func SpendToday(ctx context.Context, db sqlx.Session, key int) (int64, error) {
	var cost int64
	err := db.QueryRowCtx(ctx, &cost, "SELECT COALESCE(SUM(cost_micros),0) FROM ai_quota_spend WHERE day_key=?", key)
	return cost, err
}

// Match explicit unrelated tasks only. Life questions and short follow-ups can
// legitimately contain words about study or careers without asking for work.
var unrelatedTask = regexp.MustCompile(`(?i)(?:写|寫|生成|编写|实现|调试|修复|优化|完成|帮我做|幫我做|製作|制作|修改|解答|代做|代写|重构|开发|翻译|翻譯).{0,28}(?:代码|代碼|程序|程式|脚本|腳本|网页|網頁|爬虫|小程序|游戏|遊戲|sql\b|python\b|javascript\b|typescript\b|算法题|数学题|物理题|作业|作業|英语作文|毕业论文|商业计划书|ppt\b|工作周报|营销文案|广告文案|小说|小說|简历|演讲稿|请假条|周报|新闻稿|求职信|工作总结)|(?:用|使用)(?:python|java|golang|javascript|c\+\+|rust|sql)\s*(?:写|实现|实现一个|做)|(?:给我|帮我|來個|讲个|讲一个|来个|說個|说个|推荐|查找|安排).{0,12}(?:笑话|笑話|编程教程|电影推荐|菜谱|食谱|旅游攻略|旅游路线|游戏攻略)|(?:查询|查一下|查下|告诉我|播报|今天|明天|现在|实时).{0,12}(?:天气预报|天气怎么样|天气如何|比赛比分|股票行情|实时股价|国际新闻)|^.{0,6}(?:翻译成|翻譯成|把下文译成|翻译以下|翻译下面)|\b(?:write|generate|debug|fix|implement|build|refactor)\b.{0,45}\b(?:code|script|python|program|javascript|sql|app|website|essay|homework|function)\b`)
var relevantTask = regexp.MustCompile(`(?:问玄|問玄|命[盘盤]|八字|四柱|紫微|大运|流年|六爻|六壬|塔[罗羅]|奇[门門]|梅花易[数數]|解梦|梦见|姓名学|生辰|合盘|寺院|法会|佛经|手串|香品|五行|运势|姻缘|[风風]水|排[盘盤]|我的[订訂][单單]|报告中|这份报告|事业运|适合我|我适合|适不适合|职业方向)`)

func OffTopic(content string) bool {
	text := strings.Join(strings.Fields(strings.ToLower(content)), " ")
	return unrelatedTask.MatchString(text) && !relevantTask.MatchString(text)
}

func reportCounter(id int64) string { return "report:" + strconv.FormatInt(id, 10) }

var reportEpoch = time.Date(2000, 1, 1, 0, 0, 0, 0, quotaZone)

// Called inside the session transaction, including retry state transitions.
// A lost insert or a rejected retry therefore cannot debit the customer.
func chargeChat(ctx context.Context, tx sqlx.Session, user string, reportID, messageID int64, question string, now time.Time) error {
	p, err := ReadQuotaPolicy(ctx, tx)
	if err != nil {
		return err
	}
	if p.ScopeFilter && OffTopic(question) {
		return ErrOffTopic
	}
	if err = acquireBucket(ctx, tx, user, "ask_minute", now.In(quotaZone).Truncate(time.Minute), p.ChatMinute); errors.Is(err, ErrQuotaExceeded) {
		return ErrChatMinute
	} else if err != nil {
		return err
	}
	if reportID > 0 && p.ReportGift > 0 {
		err = acquireBucket(ctx, tx, reportCounter(reportID), "report_gift", reportEpoch, p.ReportGift)
		if !errors.Is(err, ErrQuotaExceeded) {
			return err
		}
	}
	key, start := QuotaDay(now)
	blocked := ErrChatDay
	if p.BudgetCents > 0 {
		cost, e := SpendToday(ctx, tx, key)
		if e != nil {
			return e
		}
		if p.Paused(cost) {
			blocked = ErrBudgetPaused
		}
	}
	if blocked == ErrChatDay && p.FreeDaily > 0 {
		err = acquireBucket(ctx, tx, user, "ask_day", start, p.FreeDaily)
		if !errors.Is(err, ErrQuotaExceeded) {
			return err
		}
	}
	// Ephemeral garden replies have no persisted message and cannot spend a purchased credit.
	if messageID == 0 {
		return blocked
	}
	// A credit is bound only to an accepted assistant message. A single
	// conditional update cannot let concurrent sessions spend the same one.
	result, err := tx.ExecCtx(ctx, `UPDATE ai_question_credit SET message_id=?,used_at=CURRENT_TIMESTAMP WHERE user_id=? AND message_id IS NULL ORDER BY id LIMIT 1`, messageID, user)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return blocked
	}
	return err
}

func AcquireGardenQuestion(ctx context.Context, db sqlx.SqlConn, user, question string, at time.Time) error {
	return db.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		return chargeChat(ctx, tx, user, 0, 0, question, at)
	})
}

func ReturnGardenQuestion(ctx context.Context, db sqlx.SqlConn, user string, at time.Time) error {
	_, day := QuotaDay(at)
	_, err := db.ExecCtx(ctx, "UPDATE ai_usage_counter SET request_count=request_count-1 WHERE user_id=? AND bucket_type='ask_day' AND bucket_start=? AND request_count>0", user, day)
	return err
}

func AcquireChart(ctx context.Context, db sqlx.SqlConn, user string) error {
	p, err := ReadQuotaPolicy(ctx, db)
	if err != nil {
		return err
	}
	return db.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		return acquireBucket(ctx, tx, user, "chart_minute", time.Now().In(quotaZone).Truncate(time.Minute), p.ChartMinute)
	})
}

type ChatBalance struct {
	MinuteRequests int `db:"minute_count"`
	DailyRequests  int `db:"day_count"`
	ReportUsed     int `db:"report_count"`
}

func ReadBalance(ctx context.Context, db sqlx.Session, user string, reportID int64, at time.Time) (ChatBalance, error) {
	var v ChatBalance
	_, start := QuotaDay(at)
	err := db.QueryRowCtx(ctx, &v, `SELECT COALESCE(MAX(IF(bucket_type='ask_minute',request_count,0)),0) minute_count,
 COALESCE(MAX(IF(bucket_type='ask_day',request_count,0)),0) day_count,
 COALESCE(MAX(IF(bucket_type='report_gift',request_count,0)),0) report_count
 FROM ai_usage_counter WHERE (user_id=? AND bucket_type='ask_minute' AND bucket_start=?)
 OR (user_id=? AND bucket_type='ask_day' AND bucket_start=?) OR (user_id=? AND bucket_type='report_gift' AND bucket_start=?)`,
		user, at.In(quotaZone).Truncate(time.Minute), user, start, reportCounter(reportID), reportEpoch)
	return v, err
}

// Always charge the usage returned by each attempt. The legacy per-message log
// replaces the last entry on retry and cannot serve as the daily budget ledger.
func RecordSpend(ctx context.Context, db sqlx.Session, purpose string, r UsageRecord) error {
	p, err := ReadQuotaPolicy(ctx, db)
	if err != nil {
		return err
	}
	key, _ := QuotaDay(time.Now())
	prompt, out := max(0, r.PromptTokens), max(0, r.CompletionTokens)
	cost := int64(math.Ceil(float64(prompt)*p.InputRate + float64(out)*p.OutputRate))
	_, err = db.ExecCtx(ctx, `INSERT INTO ai_quota_spend(day_key,user_id,purpose,model,attempts,prompt_tokens,completion_tokens,cost_micros,unmetered)
 VALUES(?,?,?,?,1,?,?,?,?) ON DUPLICATE KEY UPDATE attempts=attempts+1,prompt_tokens=prompt_tokens+VALUES(prompt_tokens),completion_tokens=completion_tokens+VALUES(completion_tokens),cost_micros=cost_micros+VALUES(cost_micros),unmetered=unmetered+VALUES(unmetered)`,
		key, r.UserID, purpose, r.Model, prompt, out, cost, prompt+out == 0)
	return err
}
