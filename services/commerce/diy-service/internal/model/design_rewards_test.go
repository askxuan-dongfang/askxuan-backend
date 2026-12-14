package model

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestDesignRewardsAreScopedToCreatorAndDesign(t *testing.T) {
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	db := sqlx.NewSqlConnFromDB(raw)
	fields := []string{"status", "kind", "orders", "amount_cents"}
	query := "SELECT r.status,r.kind,COUNT.*WHERE r.creator_id=\\? AND r.design_id=\\?.*o.payment_status='success'.*askxuan_payment.refund.*GROUP BY r.status,r.kind"
	mock.ExpectQuery(query).WithArgs("artist", 9).WillReturnRows(sqlmock.NewRows(fields).AddRow("pending", "cash", 1, 100).AddRow("settled", "cash", 3, 475))
	groups, err := DesignRewards(context.Background(), db, "artist", 9)
	if err != nil || len(groups) != 2 || groups[1].AmountCents != 475 || groups[1].Orders != 3 {
		t.Fatal(err, groups)
	}
	mock.ExpectQuery(query).WithArgs("someoneelse", 9).WillReturnRows(sqlmock.NewRows(fields))
	groups, err = DesignRewards(context.Background(), db, "someoneelse", 9)
	if err != nil || groups == nil || len(groups) != 0 {
		t.Fatal(err, groups)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
