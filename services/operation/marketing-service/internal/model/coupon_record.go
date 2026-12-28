package model

import (
	"context"
	"errors"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

const (
	CouponRecordUnused  = "unused"
	CouponRecordUsed    = "used"
	CouponRecordExpired = "expired"
)

type CouponRecord struct {
	Id        int64  `db:"id" json:"id"`
	CouponId  int64  `db:"coupon_id" json:"couponId"`
	CouponNo  string `db:"coupon_no" json:"couponNo"`
	UserId    string `db:"user_id" json:"userId"`
	Status    string `db:"status" json:"status"`
	OrderNo   string `db:"order_no" json:"orderNo"`
	UseTime   string `db:"use_time" json:"useTime"`
	CreatedAt string `db:"created_at" json:"createdAt"`
}

// Campaign times are local to China. The connection's timezone may differ.
const campaignNow = "(UTC_TIMESTAMP(6) + INTERVAL 8 HOUR)"
const effectiveStatus = `CASE WHEN r.status='unused' AND c.end_time < ` + campaignNow + ` THEN 'expired' ELSE r.status END`
const recordColumns = `r.id,r.coupon_id,r.coupon_no,r.user_id,` + effectiveStatus + ` AS status,
    r.order_no,IFNULL(DATE_FORMAT(r.use_time,'%Y-%m-%d %H:%i:%s'),'') use_time,
    DATE_FORMAT(r.create_time,'%Y-%m-%d %H:%i:%s') created_at`
const recordJoin = ` FROM coupon_record r LEFT JOIN coupon c ON c.id=r.coupon_id `

func ReceiveCoupon(couponId int64, userId string) (CouponRecord, error) {
	if userId == "" {
		return CouponRecord{}, fmt.Errorf("用户不能为空")
	}
	ctx := context.Background()
	var out CouponRecord
	err := db.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		var existing CouponRecord
		err := session.QueryRowCtx(ctx, &existing, `SELECT `+recordColumns+recordJoin+`WHERE r.coupon_id=? AND r.user_id=? LIMIT 1 FOR UPDATE`, couponId, userId)
		if err == nil {
			out = existing
			return nil
		}
		if !errors.Is(err, sqlx.ErrNotFound) {
			return err
		}
		coupon, err := findCouponForUpdate(ctx, session, couponId)
		if err != nil {
			return fmt.Errorf("优惠券不存在")
		}
		if coupon.Status != StatusEnabled {
			return fmt.Errorf("优惠券已下架")
		}
		if coupon.ReceivedCount >= coupon.TotalCount {
			return fmt.Errorf("优惠券已领完")
		}
		result, err := session.ExecCtx(ctx, `UPDATE coupon SET received_count=received_count+1
            WHERE id=? AND received_count<total_count
            AND (start_time IS NULL OR start_time<=`+campaignNow+`)
            AND (end_time IS NULL OR end_time>=`+campaignNow+`)`, couponId)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if changed != 1 {
			return errors.New("优惠券不在领取时间内")
		}
		res, err := session.ExecCtx(ctx, `INSERT INTO coupon_record(coupon_id,coupon_no,user_id,status) VALUES(?,?,?,?)`, couponId, coupon.CouponNo, userId, CouponRecordUnused)
		if err != nil {
			return err
		}
		out = CouponRecord{CouponId: couponId, CouponNo: coupon.CouponNo, UserId: userId, Status: CouponRecordUnused, CreatedAt: nowStr()}
		out.Id, _ = res.LastInsertId()
		return nil
	})
	return out, err
}

func ListMyCoupons(userId, status string, page, size int) ([]CouponRecord, int64) {
	where, args := "WHERE r.user_id=?", []interface{}{userId}
	if status != "" {
		where += " AND " + effectiveStatus + "=?"
		args = append(args, status)
	}
	var total int64
	if db.QueryRowCtx(context.Background(), &total, "SELECT COUNT(1)"+recordJoin+where, args...) != nil {
		return []CouponRecord{}, 0
	}
	offset, limit := pageArgs(page, size)
	var list []CouponRecord
	if db.QueryRowsCtx(context.Background(), &list, `SELECT `+recordColumns+recordJoin+where+` ORDER BY r.id DESC LIMIT ?,?`, append(args, offset, limit)...) != nil {
		return []CouponRecord{}, 0
	}
	return list, total
}
