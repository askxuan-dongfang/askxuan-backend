package points

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var ErrQuestionPrice = errors.New("问答兑换规则已变化，请刷新后再确认")

type QuestionRequest struct {
	RequestKey    string `json:"requestKey"`
	ExpectedPrice int    `json:"expectedPrice"`
}

type QuestionReceipt struct {
	Available int64 `json:"available"`
	Balance   int64 `json:"balance"`
}

// RedeemQuestion issues one persistent question credit. The account lock
// serializes retries before the first snapshot read. The ledger entry, debit and
// credit share the same MySQL transaction as the existing points store.
func (s Store) RedeemQuestion(ctx context.Context, user string, req QuestionRequest) (QuestionReceipt, error) {
	var result QuestionReceipt
	key, err := uuid.Parse(req.RequestKey)
	if err != nil || key == uuid.Nil || key.String() != strings.ToLower(req.RequestKey) || req.ExpectedPrice < 1 || req.ExpectedPrice > 10000 {
		return result, ErrInvalid
	}
	err = s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		if e := tx.QueryRowCtx(ctx, &result.Balance, "SELECT balance FROM points_account WHERE user_id=? FOR UPDATE", user); e != nil {
			if errors.Is(e, sqlx.ErrNotFound) {
				return ErrBalance
			}
			return e
		}
		var prior struct {
			Replayed  int64 `db:"replayed"`
			Available int64 `db:"available"`
		}
		if e := tx.QueryRowCtx(ctx, &prior, `SELECT COALESCE(MAX(request_key=?),0) replayed,COUNT(IF(message_id IS NULL,1,NULL)) available FROM askxuan_ai.ai_question_credit WHERE user_id=?`, key.String(), user); e != nil {
			return e
		}
		result.Available = prior.Available
		if prior.Replayed != 0 {
			return nil
		}
		var price int
		if e := tx.QueryRowCtx(ctx, &price, "SELECT point_price FROM askxuan_ai.ai_quota_policy WHERE id=1 FOR SHARE"); e != nil {
			return e
		}
		if price != req.ExpectedPrice {
			return ErrQuestionPrice
		}
		ref := "AQ" + strings.ReplaceAll(uuid.NewString(), "-", "")
		if e := Change(ctx, tx, user, "ai_question:"+user+":"+key.String(), "ai_question", ref, -int64(price)); e != nil {
			return e
		}
		if _, e := tx.ExecCtx(ctx, `INSERT INTO askxuan_ai.ai_question_credit(user_id,request_key,reference_no,points) VALUES(?,?,?,?)`, user, key.String(), ref, price); e != nil {
			return e
		}
		result.Balance -= int64(price)
		result.Available++
		return nil
	})
	if err != nil {
		return QuestionReceipt{}, err
	}
	return result, nil
}
