package model

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"
	"testing"

	"github.com/go-sql-driver/mysql"
)

type orderInsertFunc func(...any) (sql.Result, error)

func (insert orderInsertFunc) ExecCtx(_ context.Context, _ string, args ...any) (sql.Result, error) {
	return insert(args...)
}

type insertedOrder int64

func (id insertedOrder) LastInsertId() (int64, error) { return int64(id), nil }
func (insertedOrder) RowsAffected() (int64, error)    { return 1, nil }

func TestShopOrderNumberConcurrentInserts(t *testing.T) {
	const workers, perWorker = 64, 1024
	model := &defaultShopOrderModel{}
	exec := orderInsertFunc(func(...any) (sql.Result, error) { return insertedOrder(1), nil })
	numbers := make([]string, workers*perWorker)
	var wg sync.WaitGroup
	for worker := range workers {
		wg.Go(func() {
			for i := range perWorker {
				index := worker*perWorker + i
				order, err := model.insert(t.Context(), exec, &ShopOrder{RequestId: fmt.Sprint(index)})
				if err != nil {
					t.Errorf("insert: %v", err)
					return
				}
				numbers[index] = order.OrderNo
			}
		})
	}
	wg.Wait()
	format := regexp.MustCompile(`^O[0-9]{14}$`)
	seen := make(map[string]struct{}, len(numbers))
	for _, number := range numbers {
		if !format.MatchString(number) {
			t.Fatal("expected O + YYYYMMDD + six decimal digits")
		}
		seen[number] = struct{}{}
	}
	if len(seen) != len(numbers) {
		t.Fatalf("got %d unique numbers for %d concurrent inserts", len(seen), len(numbers))
	}
}

func TestShopOrderNumberRetryOnlyGeneratedDuplicates(t *testing.T) {
	conflict := &mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'O20261227000123' for key 'shop_order.uk_order_no'"}
	for _, mismatch := range []error{conflict, fmt.Errorf("insert: %w", &mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'O20261227000123' for key 'uk_order_no'"})} {
		var first []any
		calls := 0
		exec := orderInsertFunc(func(args ...any) (sql.Result, error) {
			calls++
			if calls == 1 {
				first = slices.Clone(args)
				return nil, mismatch
			}
			if args[0] == first[0] || !slices.Equal(args[1:], first[1:]) {
				t.Fatal("retry should change only the generated order_no")
			}
			return insertedOrder(42), nil
		})
		order, err := (&defaultShopOrderModel{}).insert(t.Context(), exec, &ShopOrder{RequestId: "checkout-1", UserId: "9", PayAmount: 3.14})
		if err != nil || calls != 2 || order.Id != 42 || order.OrderNo == first[0] || order.RequestId != "checkout-1" {
			t.Fatalf("failed to resolve order_no conflict, calls=%d err=%v", calls, err)
		}
	}
	requestConflict := &mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'uk_order_no' for key 'shop_order.uk_request_id'"}
	for _, tc := range []struct {
		name, supplied string
		err            error
	}{
		{"idempotency", "", requestConflict},
		{"experience", "EXO-explicit", conflict},
		{"explicit", "O20261227000123", conflict},
		{"other SQL error", "", &mysql.MySQLError{Number: 1213, Message: "deadlock"}},
		{"cancelled", "", context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			exec := orderInsertFunc(func(args ...any) (sql.Result, error) {
				calls++
				if tc.supplied != "" && args[0] != tc.supplied {
					t.Fatal("caller-supplied number was replaced")
				}
				return nil, tc.err
			})
			_, err := (&defaultShopOrderModel{}).insert(t.Context(), exec, &ShopOrder{OrderNo: tc.supplied, RequestId: "checkout-1"})
			if calls != 1 || !errors.Is(err, tc.err) {
				t.Fatalf("unexpected retry, calls=%d err=%v", calls, err)
			}
		})
	}
}

func TestShopOrderNumberRetryBound(t *testing.T) {
	conflict := &mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'O20261227000123' for key 'shop_order.uk_order_no'"}
	calls := 0
	exec := orderInsertFunc(func(...any) (sql.Result, error) {
		calls++
		if calls > 10 {
			t.Fatal("unbounded number retries")
		}
		return nil, conflict
	})
	_, err := (&defaultShopOrderModel{}).insert(t.Context(), exec, &ShopOrder{RequestId: "checkout-1"})
	if calls < 2 || !errors.Is(err, conflict) {
		t.Fatalf("expected bounded retries preserving the original error, calls=%d err=%v", calls, err)
	}
}
