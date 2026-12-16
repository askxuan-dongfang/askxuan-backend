package points

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestRedeemAIQuestion(t *testing.T) {
	rejected := errors.New("credit issue failed")
	for _, tc := range []struct {
		name                  string
		balance, price, prior int
		want                  error
	}{
		{"accepted", 1, 1, 0, nil}, {"replay", 0, 1, 1, nil}, {"price changed", 2, 2, 0, ErrQuestionPrice}, {"disabled", 3, 0, 0, ErrQuestionPrice}, {"insufficient", 0, 1, 0, ErrBalance}, {"rollback", 1, 1, 0, rejected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, m, e := sqlmock.New()
			if e != nil {
				t.Fatal(e)
			}
			defer db.Close()
			key := uuid.NewString()
			m.ExpectBegin()
			m.ExpectQuery("SELECT balance FROM points_account.*FOR UPDATE").WithArgs("101").WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(tc.balance))
			m.ExpectQuery("SELECT COALESCE.*ai_question_credit").WithArgs(key, "101").WillReturnRows(sqlmock.NewRows([]string{"replayed", "available"}).AddRow(tc.prior, tc.prior))
			if tc.prior == 0 {
				m.ExpectQuery("SELECT point_price .*FOR SHARE").WillReturnRows(sqlmock.NewRows([]string{"price"}).AddRow(tc.price))
				if tc.price == 1 {
					m.ExpectExec("INSERT INTO points_account").WithArgs("101").WillReturnResult(sqlmock.NewResult(0, 0))
					m.ExpectQuery("SELECT balance FROM points_account").WithArgs("101").WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(tc.balance))
					ledgerKey := "ai_question:101:" + key
					m.ExpectQuery("SELECT COUNT.*points_ledger").WithArgs(ledgerKey).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
					if tc.balance > 0 {
						m.ExpectExec("UPDATE points_account").WithArgs(-1, "101").WillReturnResult(sqlmock.NewResult(0, 1))
						m.ExpectExec("INSERT INTO points_ledger").WithArgs("101", ledgerKey, "ai_question", -1, tc.balance-1, sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(7, 1))
						insert := m.ExpectExec("INSERT INTO askxuan_ai.ai_question_credit").WithArgs("101", key, sqlmock.AnyArg(), 1)
						if tc.want == rejected {
							insert.WillReturnError(rejected)
						} else {
							insert.WillReturnResult(sqlmock.NewResult(8, 1))
						}
					}
				}
			}
			if tc.want != nil {
				m.ExpectRollback()
			} else {
				m.ExpectCommit()
			}
			got, e := (Store{DB: sqlx.NewSqlConnFromDB(db)}).RedeemQuestion(context.Background(), "101", QuestionRequest{RequestKey: key, ExpectedPrice: 1})
			if !errors.Is(e, tc.want) {
				t.Fatalf("got %v want %v", e, tc.want)
			}
			if tc.want == nil && (got.Available != 1 || got.Balance != 0) {
				t.Fatal(got)
			}
			if err := m.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, q := range []QuestionRequest{{RequestKey: ""}, {RequestKey: uuid.NewString(), ExpectedPrice: -1}, {RequestKey: "wrong", ExpectedPrice: 1}} {
		if _, e := (Store{}).RedeemQuestion(context.Background(), "101", q); !errors.Is(e, ErrInvalid) {
			t.Fatal(q, e)
		}
	}
}
