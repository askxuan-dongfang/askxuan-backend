package model

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestFavoriteTemplesReturnTraditions(t *testing.T) {
	dsn := os.Getenv("IDENTITY_TEST_MYSQL")
	if dsn == "" {
		t.Skip("requires isolated MySQL temple fixture")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = "askxuan_temple"
	db := sqlx.NewMysql(cfg.FormatDSN())
	ctx := context.Background()
	model := NewTempleModel(db)
	var seed [5]byte
	if _, err := rand.Read(seed[:]); err != nil {
		t.Fatal(err)
	}
	code := "fav" + hex.EncodeToString(seed[:])
	user := time.Now().UnixNano()
	_, err = db.ExecCtx(ctx, "INSERT INTO temple (code,name,region,type,belief_code,sect,status,auth_status,shelf_status,platform_status) VALUES (?, '收藏验收', '测试地区', '汉传佛教','han_buddhism','禅宗','正常','certified','on_shelf','normal')", code)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.ExecCtx(ctx, "DELETE FROM temple_favorite WHERE user_id=? AND temple_code=?", user, code)
		db.ExecCtx(ctx, "DELETE FROM provider_directory_tag WHERE provider_kind='temple' AND provider_code=?", code)
		db.ExecCtx(ctx, "DELETE FROM temple WHERE code=?", code)
	})
	if _, err := db.ExecCtx(ctx, "INSERT INTO provider_directory_tag (provider_kind,provider_code,tag_code) VALUES ('temple',?,?)", code, code); err != nil {
		t.Fatal(err)
	}
	if _, err := model.SetTempleFavorite(ctx, user, code, true); err != nil {
		t.Fatal(err)
	}
	items, err := model.ListFavoriteTemples(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Id != code || !slices.Equal(items[0].TraditionCodes, []string{code}) {
		t.Fatal("favorite did not preserve its historical tradition")
	}
	if _, err := model.SetTempleFavorite(ctx, user, code, false); err != nil {
		t.Fatal(err)
	}
	if rows, err := model.ListFavoriteTemples(ctx, user); err != nil || len(rows) != 0 {
		t.Fatalf("after removing favorite: count=%d err=%v", len(rows), err)
	}
}
