package model

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestClaimOutsideWindowRollsBack(t *testing.T) {
	conn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	previous := db
	db = sqlx.NewSqlConnFromDB(conn)
	defer func() { db = previous }()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* FROM coupon_record r LEFT JOIN coupon c .* FOR UPDATE").
		WithArgs(int64(3), "7").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	coupon := sqlmock.NewRows([]string{
		"id", "coupon_no", "name", "type", "value", "min_amount", "category_id",
		"start_time", "end_time", "total_count", "received_count", "status", "created_at",
	}).AddRow(3, "TEST3", "本机测试", "full_reduce", 1, 10, "", "2025-01-01 00:00:00", "2025-01-02 00:00:00", 2, 0, "enabled", "2025-01-01 00:00:00")
	mock.ExpectQuery("SELECT .* FROM coupon WHERE id=\\? FOR UPDATE").WithArgs(int64(3)).WillReturnRows(coupon)
	mock.ExpectExec("UPDATE coupon SET .*start_time<=.*UTC_TIMESTAMP.*end_time>=.*UTC_TIMESTAMP").
		WithArgs(int64(3)).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	if _, err = ReceiveCoupon(3, "7"); err == nil || err.Error() != "优惠券不在领取时间内" {
		t.Fatalf("claim outside window returned %v", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
