package cashier

import (
	"context"
	"encoding/json"

	"github.com/askxuan/common"
	"github.com/askxuan/payment-service/internal/model"
	"github.com/askxuan/payment-service/internal/points"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func simulatedPurchase(kind, no string) bool {
	switch kind {
	case "shop_order", "diy_order", "booking", "consultation", "ai_report":
		return !common.IsExperienceOrder(no)
	}
	return false
}

// Insert once in the mock payment transaction, including the creator's side.
// The unique payment ID and the cashier's replay path prevent duplicate awards.
func recordSimulation(ctx context.Context, tx sqlx.Session, p *model.Payment, paid int64) error {
	if p.Channel != "mock" || !simulatedPurchase(p.OrderType, p.OrderNo) {
		return nil
	}
	var reward common.SimulatedDesignReward
	if p.OrderType == "diy_order" {
		var raw string
		if err := tx.QueryRowCtx(ctx, &raw, "SELECT COALESCE(JSON_EXTRACT(IF(JSON_VALID(pricing_snapshot),pricing_snapshot,'{}'),'$.simulatedReward'),'') FROM askxuan_diy.diy_order WHERE order_no=? AND user_id=?", p.OrderNo, p.UserId); err != nil {
			return err
		}
		// Previous orders have no simulation snapshot. Never infer a creator
		// from an editable design, a link parameter or a client estimate.
		if raw != "" {
			var r common.SimulatedDesignReward
			if err := json.Unmarshal([]byte(raw), &r); err != nil {
				return err
			}
			if r.CreatorID != "" && r.CreatorID != p.UserId && r.DesignID > 0 && r.PublicationID > 0 && r.AmountCents > 0 && r.AmountCents <= r.BaseCents && r.BaseCents <= paid {
				reward = r
			}
		}
	}
	earned := points.Earned(paid)
	if earned == 0 && reward.AmountCents == 0 {
		return nil
	}
	_, err := tx.ExecCtx(ctx, `INSERT INTO demo_purchase_reward(payment_id,buyer_id,paid_cents,points_every_cents,points,creator_id,design_id,publication_id,material_cents,reward_cents)
 VALUES(?,?,?,?,?,?,?,?,?,?)`, p.Id, p.UserId, paid, points.CentsPerPoint, earned, reward.CreatorID, reward.DesignID, reward.PublicationID, reward.BaseCents, reward.AmountCents)
	return err
}

type SimulationEntry struct {
	DesignID       int64  `db:"design_id" json:"designId,omitempty"`
	OrderNo        string `db:"order_no" json:"orderNo,omitempty"`
	BaseCents      int64  `db:"base_cents" json:"baseCents"`
	Points         int64  `db:"points" json:"points"`
	RewardCents    int64  `db:"reward_cents" json:"rewardCents"`
	ReversedPoints int64  `db:"reversed_points" json:"reversedPoints"`
	Refunded       bool   `db:"refunded" json:"refunded"`
	CreatedAt      string `db:"created_at" json:"createdAt"`
}

type SimulationHistory struct {
	Mode        string            `json:"mode"`
	Points      int64             `db:"points" json:"points"`
	RewardCents int64             `db:"reward_cents" json:"rewardCents"`
	Orders      int64             `db:"orders" json:"orders"`
	Total       int64             `db:"total" json:"total"`
	List        []SimulationEntry `json:"list"`
}

// Successful refund rows are the reversal record. Reading from the same
// receipts covers partial refunds and later full refunds without a second job.
// A creator sees only their design, material base and award, never buyer IDs.
func (s *Store) SimulationHistory(ctx context.Context, user, kind string, designID int64, page int) (SimulationHistory, error) {
	out := SimulationHistory{Mode: "channel", List: []SimulationEntry{}}
	if s.Mock {
		out.Mode = "simulation"
	}
	if user == "" || user == "0" || page < 1 || page > 100000 || designID < 0 || (kind != "creator" && kind != "points") || (kind != "creator" && designID > 0) {
		return out, common.ErrParam
	}
	args := []any{user}
	where := "r.buyer_id=? AND r.points>0"
	fields := "0 design_id,p.order_no,r.paid_cents base_cents,r.points,r.points_every_cents,0 reward_cents"
	if kind == "creator" {
		where = "r.creator_id=? AND r.creator_id<>r.buyer_id AND r.reward_cents>0"
		fields = "r.design_id,'' order_no,r.material_cents base_cents,0 points,r.points_every_cents,r.reward_cents"
		if designID > 0 {
			where += " AND r.design_id=?"
			args = append(args, designID)
		}
	}
	// The threshold is frozen with each grant. A refund recalculates buyer
	// points on net spend and cancels the entire same-design reward.
	source := ` FROM (SELECT r.payment_id,` + fields + `,r.created_at,
 COALESCE((SELECT CAST(ROUND(SUM(f.amount)*100) AS SIGNED) FROM refund f WHERE f.payment_id=r.payment_id AND f.status='success'),0) refunded_cents
 FROM demo_purchase_reward r JOIN payment p ON p.id=r.payment_id AND p.channel='mock' AND p.user_id=r.buyer_id
 WHERE ` + where + `) d`
	net := `LEAST(points,GREATEST(0,base_cents-refunded_cents) DIV points_every_cents)`
	if err := s.DB.QueryRowPartialCtx(ctx, &out, `SELECT COUNT(*) total, COALESCE(SUM(`+net+`),0) points,
 COALESCE(SUM(IF(refunded_cents>0,0,reward_cents)),0) reward_cents,
 COUNT(IF(refunded_cents=0,1,NULL)) orders`+source, args...); err != nil {
		return out, err
	}
	if out.Total == 0 {
		return out, nil
	}
	err := s.DB.QueryRowsCtx(ctx, &out.List, `SELECT design_id,order_no,base_cents,points,reward_cents,points-`+net+` reversed_points,
 refunded_cents>0 refunded,DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s') created_at`+source+` ORDER BY payment_id DESC LIMIT 20 OFFSET ?`, append(args, (page-1)*20)...)
	return out, err
}
