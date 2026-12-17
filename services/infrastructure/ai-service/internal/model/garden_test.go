package model

import (
	"context"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"testing"
	"time"
)

func TestGardenReturnOnlyReservedDay(t *testing.T) {
	db, mock, e := sqlmock.New()
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	when := time.Date(2026, 12, 17, 23, 59, 59, 0, quotaZone)
	_, day := QuotaDay(when)
	mock.ExpectExec("UPDATE ai_usage_counter SET request_count=request_count-1 WHERE user_id=.+bucket_type='ask_day'.+request_count>0").WithArgs("synthetic", day).WillReturnResult(sqlmock.NewResult(0, 1))
	if e := ReturnGardenQuestion(context.Background(), sqlx.NewSqlConnFromDB(db), "synthetic", when); e != nil {
		t.Fatal(e)
	}
	if e := mock.ExpectationsWereMet(); e != nil {
		t.Fatal(e)
	}
}
