package logic

import (
	"context"
	"time"

	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/types"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type UsageLine struct {
	Label    string `json:"label" db:"label"`
	Purpose  string `json:"purpose" db:"purpose"`
	Attempts int64  `json:"attempts" db:"attempts"`
	Tokens   int64  `json:"tokens" db:"tokens"`
	Cost     int64  `json:"costMicros" db:"cost"`
	Missing  int64  `json:"unmetered" db:"missing"`
}

type QuotaView struct {
	Policy  model.QuotaPolicy       `json:"policy"`
	Cost    int64                   `json:"costMicros"`
	Warning bool                    `json:"warning"`
	Paused  bool                    `json:"paused"`
	Day     int                     `json:"day"`
	Users   []UsageLine             `json:"users"`
	Models  []UsageLine             `json:"models"`
	UserID  string                  `json:"userId,omitempty"`
	Expires int64                   `json:"expiresAt,omitempty"`
	Balance *types.UsageSummaryResp `json:"balance,omitempty"`
}

func chatSummary(ctx context.Context, db sqlx.Session, user string, reportID int64, now time.Time) (*types.UsageSummaryResp, error) {
	policy, err := model.ReadQuotaPolicy(ctx, db)
	if err != nil {
		return nil, err
	}
	until, err := model.MemberUntil(ctx, db, user)
	if err != nil {
		return nil, err
	}
	key, day := model.QuotaDay(now)
	counts, err := model.ReadBalance(ctx, db, user, reportID, now)
	if err != nil {
		return nil, err
	}
	var spent struct {
		Tokens int64 `db:"tokens"`
		Cost   int64 `db:"cost"`
	}
	if err = db.QueryRowCtx(ctx, &spent, "SELECT COALESCE(SUM(prompt_tokens+completion_tokens),0) tokens,COALESCE(SUM(cost_micros),0) cost FROM ai_quota_spend WHERE day_key=? AND user_id=?", key, user); err != nil {
		return nil, err
	}
	member := until > now.Unix()
	result := &types.UsageSummaryResp{Member: member, MinuteRequests: counts.MinuteRequests, MinuteLimit: policy.ChatMinute,
		DailyRequests: counts.DailyRequests, DailyLimit: policy.Daily(member), DailyTokens: spent.Tokens, DailyCostMicros: spent.Cost,
		ResetAt: day.AddDate(0, 0, 1).Unix()}
	if !member && policy.BudgetCents > 0 {
		cost, e := model.SpendToday(ctx, db, key)
		if e != nil {
			return nil, e
		}
		result.FreePaused = policy.Paused(cost)
	}
	if reportID > 0 {
		result.ReportLimit = policy.ReportGift
		result.ReportUsed = counts.ReportUsed
	}
	return result, nil
}

func AdminQuota(ctx context.Context, db sqlx.Session, user string, at time.Time) (QuotaView, error) {
	v := QuotaView{Users: []UsageLine{}, Models: []UsageLine{}, UserID: user}
	var err error
	v.Policy, err = model.ReadQuotaPolicy(ctx, db)
	if err != nil {
		return v, err
	}
	v.Day, _ = model.QuotaDay(at)
	const fields = `SUM(attempts) attempts,SUM(prompt_tokens+completion_tokens) tokens,SUM(cost_micros) cost,SUM(unmetered) missing FROM ai_quota_spend WHERE day_key=?`
	if err = db.QueryRowsCtx(ctx, &v.Models, "SELECT model AS label,purpose,"+fields+" GROUP BY model,purpose ORDER BY cost DESC,attempts DESC", v.Day); err != nil {
		return v, err
	}
	for _, line := range v.Models {
		v.Cost += line.Cost
	}
	v.Paused = v.Policy.Paused(v.Cost)
	v.Warning = v.Policy.BudgetCents > 0 && v.Cost >= v.Policy.BudgetCents*100*int64(v.Policy.WarningPercent)
	args := []any{v.Day}
	filter := ""
	if user != "" {
		filter = " AND user_id=?"
		args = append(args, user)
		v.Expires, err = model.MemberUntil(ctx, db, user)
		if err != nil {
			return v, err
		}
		v.Balance, err = chatSummary(ctx, db, user, 0, at)
		if err != nil {
			return v, err
		}
	}
	err = db.QueryRowsCtx(ctx, &v.Users, "SELECT user_id AS label,'' AS purpose,"+fields+filter+" GROUP BY user_id ORDER BY cost DESC,attempts DESC LIMIT 50", args...)
	return v, err
}
