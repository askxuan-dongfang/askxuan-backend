package model

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestBookingChatLegacyAttachment(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	chat := NewBookingChatModel(sqlx.NewSqlConnFromDB(db))
	// SQLMock returns the projected values, so also verify that the SELECT
	// defaults only SQL NULL and keeps the original column name for sqlx.
	projection := regexp.QuoteMeta("COALESCE(attachment_json,'{}') AS attachment_json")
	const attachment = "{\"id\":\"sample\",\"name\":\"photo.png\"}"
	mock.ExpectQuery("SELECT .*"+projection+".* FROM booking_chat_message WHERE booking_id=\\? AND status='sent' ORDER BY id DESC LIMIT \\?").
		WithArgs("B1", 3).WillReturnRows(sqlmock.NewRows([]string{
		"id", "booking_id", "source_type", "client_message_id", "openim_server_msg_id", "sender_type",
		"sender_id", "receiver_id", "content", "kind", "attachment_json", "status", "create_time",
	}).AddRow(2, "B1", "booking", "m2", "", "temple", "a", "b", "", "image", attachment, "sent", "2026-12-01 12:00:01").
		AddRow(1, "B1", "booking", "m1", "", "user", "b", "a", "text", "text", "{}", "sent", "2026-12-01 12:00:00"))

	rows, more, err := chat.MessagesCursor(context.Background(), "B1", 0, nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	if more || len(rows) != 2 || rows[0].Id != 1 || rows[0].AttachmentJSON != "{}" ||
		rows[1].Id != 2 || rows[1].AttachmentJSON != attachment {
		t.Fatal("expected chronological messages with legacy empty and intact populated attachments")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
