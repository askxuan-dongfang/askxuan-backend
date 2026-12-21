package identity

import (
	"context"
	"fmt"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"os"
	"strings"
	"testing"
	"time"
)

type testMailer struct {
	code string
	fail bool
}

func (m *testMailer) Ready() bool { return true }
func (m *testMailer) Send(_ context.Context, _, code, _ string) error {
	m.code = code
	if m.fail {
		return fmt.Errorf("delivery failed")
	}
	return nil
}

// Opt-in integration uses only a disposable database with the auth migration.
func TestAccountsIntegration(t *testing.T) {
	dsn, host := os.Getenv("IDENTITY_TEST_MYSQL"), os.Getenv("IDENTITY_TEST_REDIS")
	if dsn == "" || host == "" {
		t.Skip("set disposable IDENTITY_TEST_MYSQL and IDENTITY_TEST_REDIS")
	}
	ctx := context.Background()
	db := sqlx.NewMysql(dsn)
	r := redis.MustNewRedis(redis.RedisConf{Host: host, Type: "node"})
	mail := &testMailer{}
	s := Accounts{DB: db, Challenges: &Challenges{Redis: r, Secret: RandomID()}, Mailer: mail}
	name := "qa" + RandomID()[:20]
	email := name + "@example.test"
	password := "Account-integration-2026!"
	if e := s.SendCode(ctx, "admin", email, "register"); e == nil {
		t.Fatal("privileged registration")
	}
	if e := s.SendCode(ctx, "user", email, "register"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Register(ctx, email, name, password, mail.code, ""); e == nil {
		t.Fatal("missing agreement")
	}
	id, e := s.Register(ctx, email, name, password, mail.code, AgreementVersion)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		db.ExecCtx(ctx, "DELETE FROM auth_identity WHERE domain='user' AND user_id=?", id)
		db.ExecCtx(ctx, "DELETE FROM askxuan_user.user_profile WHERE user_id=?", id)
		db.ExecCtx(ctx, "DELETE FROM askxuan_user.user WHERE id=?", id)
	}()
	if _, e = s.Register(ctx, email, name, password, mail.code, AgreementVersion); e == nil {
		t.Fatal("replayed registration")
	}
	a, e := s.PasswordLogin(ctx, "user", email, password)
	if e != nil || a.UserID != id {
		t.Fatal("email login", e)
	}
	if _, e = s.PasswordLogin(ctx, "user", name, password); e != nil {
		t.Fatal("username login", e)
	}
	if _, e = s.PasswordLogin(ctx, "admin", name, password); e == nil {
		t.Fatal("domain crossover")
	}
	if _, e = s.PasswordLogin(ctx, "user", name, "1234"); e == nil {
		t.Fatal("demo password bypass")
	}
	sid, e := s.IssueSession(ctx, "user", id, a.PasswordHash, 60)
	if e != nil {
		t.Fatal(e)
	}
	var nickname string
	if err := db.QueryRowCtx(ctx, &nickname, "SELECT nickname FROM askxuan_user.user WHERE id=?", id); err != nil || nickname == "" || nickname == name {
		t.Fatal("random nickname", err)
	}
	if !s.TakeNicknamePrompt(ctx, id) || s.TakeNicknamePrompt(ctx, id) {
		t.Fatal("nickname prompt should appear once")
	}
	before, err := s.Settings(ctx, "user", id, 30)
	if err != nil || before.Username != name || before.NextChange != "" || before.ChangeDays != 30 {
		t.Fatal("initial settings", before, err)
	}
	if _, err = s.ChangeUsername(ctx, "user", id, strings.ToUpper(name), 30); err == nil {
		t.Fatal("no-op rename")
	}
	taken := "other" + RandomID()[:10]
	if _, err = db.ExecCtx(ctx, "INSERT INTO auth_identity(domain,user_id,username,email,password_hash,verified_at) VALUES('user',?,?,?,'test',NOW())", -id, taken, taken+"@example.test"); err != nil {
		t.Fatal(err)
	}
	defer db.ExecCtx(ctx, "DELETE FROM auth_identity WHERE domain='user' AND user_id=?", -id)
	if _, err = s.ChangeUsername(ctx, "user", id, taken, 30); err == nil || !strings.Contains(err.Error(), "已被使用") {
		t.Fatal("duplicate username", err)
	}
	changed := name + "new"
	after, err := s.ChangeUsername(ctx, "user", id, strings.ToUpper(changed), 30)
	when, parseErr := time.Parse(time.RFC3339, after.NextChange)
	if err != nil || parseErr != nil || after.Username != changed || time.Until(when) < 29*24*time.Hour {
		t.Fatal("rename", after, err, parseErr)
	}
	if _, err = s.ChangeUsername(ctx, "user", id, name, 30); err == nil {
		t.Fatal("cooldown")
	}
	if _, err = s.PasswordLogin(ctx, "user", name, password); err == nil {
		t.Fatal("old name accepted")
	}
	if other, err := s.PasswordLogin(ctx, "user", changed, password); err != nil || other.UserID != id {
		t.Fatal("new name login", err)
	}
	if _, err = db.ExecCtx(ctx, "UPDATE auth_identity SET username_changed_at=UTC_TIMESTAMP()-INTERVAL 30 DAY WHERE domain='user' AND user_id=?", id); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ChangeUsername(ctx, "user", id, name, 90); err == nil {
		t.Fatal("custom cooldown")
	}
	if _, err = s.ChangeUsername(ctx, "user", id, name, 30); err != nil {
		t.Fatal("expired cooldown", err)
	}
	if e = s.ChangePassword(ctx, "user", id, "incorrect", password); e == nil {
		t.Fatal("accepted incorrect current password")
	}
	if e = s.ChangePassword(ctx, "user", id, password, password); e == nil {
		t.Fatal("accepted same password")
	}
	if e = CheckSession(ctx, r, sid, "user", id); e != nil {
		t.Fatal("unsuccessful change or rename invalidated session", e)
	}
	changedPassword := "Current-password-changed-2026!"
	if e = s.ChangePassword(ctx, "user", id, password, changedPassword); e != nil {
		t.Fatal(e)
	}
	if CheckSession(ctx, r, sid, "user", id) == nil {
		t.Fatal("retained session after password change")
	}
	if _, e = s.PasswordLogin(ctx, "user", email, password); e == nil {
		t.Fatal("old password accepted")
	}
	password = changedPassword
	a, e = s.PasswordLogin(ctx, "user", email, password)
	if e != nil || a.UserID != id {
		t.Fatal("changed credential", e)
	}
	sid, e = s.IssueSession(ctx, "user", id, a.PasswordHash, 60)
	if e != nil {
		t.Fatal(e)
	}
	// Fresh challenge namespace avoids waiting on the preceding email cooldown.
	s.Challenges.Secret = RandomID()
	if e = s.SendCode(ctx, "user", email, "reset"); e != nil {
		t.Fatal(e)
	}
	next := "Changed-integration-2026!"
	if e = s.Reset(ctx, "user", email, next, mail.code); e != nil {
		t.Fatal(e)
	}
	if CheckSession(ctx, r, sid, "user", id) == nil {
		t.Fatal("reset retained old session")
	}
	if _, e = s.IssueSession(ctx, "user", id, a.PasswordHash, 60); e == nil {
		t.Fatal("old credential crossed reset boundary")
	}
	if _, e = s.PasswordLogin(ctx, "user", name, password); e == nil {
		t.Fatal("old password")
	}
	if _, e = s.PasswordLogin(ctx, "user", name, next); e != nil {
		t.Fatal(e)
	}
	if e = s.Reset(ctx, "user", email, password, mail.code); e == nil {
		t.Fatal("reset replay")
	}
	mail.fail = true
	s.Challenges.Secret = RandomID()
	if e = s.SendCode(ctx, "user", email, "reset"); e == nil {
		t.Fatal("SMTP failure reported success")
	}
	if e = s.Reset(ctx, "user", email, password, mail.code); e == nil {
		t.Fatal("undelivered code retained")
	}
}

// Placeholder accounts retain password login without pretending to own a mailbox.
func TestUnverifiedPlaceholderIntegration(t *testing.T) {
	dsn, host := os.Getenv("IDENTITY_TEST_MYSQL"), os.Getenv("IDENTITY_TEST_REDIS")
	if dsn == "" || host == "" {
		t.Skip("disposable integration database required")
	}
	ctx := context.Background()
	db := sqlx.NewMysql(dsn)
	r := redis.MustNewRedis(redis.RedisConf{Host: host, Type: "node"})
	mail := &testMailer{}
	s := Accounts{DB: db, Challenges: &Challenges{Redis: r, Secret: RandomID()}, Mailer: mail}
	name := "demo_" + RandomID()[:18]
	address := name + "@demo.askxuan.invalid"
	password := "Demo-placeholder-2026!"
	hash, _ := HashPassword(password)
	result, e := db.ExecCtx(ctx, "INSERT INTO askxuan_user.user(mobile,nickname,password,status) VALUES(NULL,?,?,1)", name, hash)
	if e != nil {
		t.Fatal(e)
	}
	id, _ := result.LastInsertId()
	defer func() {
		db.ExecCtx(ctx, "DELETE FROM auth_identity WHERE domain='user' AND user_id=?", id)
		db.ExecCtx(ctx, "DELETE FROM askxuan_user.user WHERE id=?", id)
	}()
	if _, e = db.ExecCtx(ctx, "INSERT INTO auth_identity(domain,user_id,username,email,password_hash,verified_at) VALUES('user',?,?,?,?,NULL)", id, name, address, hash); e != nil {
		t.Fatal(e)
	}
	if _, e = s.PasswordLogin(ctx, "user", name, password); e != nil {
		t.Fatal("username login", e)
	}
	if _, e = s.PasswordLogin(ctx, "user", address, password); e == nil {
		t.Fatal("unverified email accepted")
	}
	if e = s.SendCode(ctx, "user", address, "reset"); e == nil || mail.code != "" {
		t.Fatal("placeholder sent email")
	}
	real := name + "@example.test"
	if e = s.Enroll(ctx, "user", id, real, name, "", "", true); e != nil {
		t.Fatal(e)
	}
	if e = s.Enroll(ctx, "user", id, real, name, password, mail.code, false); e != nil {
		t.Fatal("upgrade placeholder", e)
	}
	if _, e = s.PasswordLogin(ctx, "user", real, password); e != nil {
		t.Fatal("verified email login", e)
	}
	another := name + "_other@example.test"
	if e = s.Enroll(ctx, "user", id, another, name, "", "", true); e != nil {
		t.Fatal(e)
	}
	if e = s.Enroll(ctx, "user", id, another, name, password, mail.code, false); e == nil {
		t.Fatal("overwrote verified identity")
	}
}

func TestMasterAccountSettingsIntegration(t *testing.T) {
	dsn, host := os.Getenv("IDENTITY_TEST_MYSQL"), os.Getenv("IDENTITY_TEST_REDIS")
	if dsn == "" || host == "" {
		t.Skip("requires disposable onboarding schema")
	}
	db := sqlx.NewMysql(dsn)
	ctx := context.Background()
	r := redis.MustNewRedis(redis.RedisConf{Host: host, Type: "node"})
	s := Accounts{DB: db, Challenges: &Challenges{Redis: r, Secret: RandomID()}}
	username := "master" + RandomID()[:8]
	email := username + "@example.test"
	password := "Master-fixture-" + RandomID()
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	result, err := db.ExecCtx(ctx, "INSERT INTO admin_account(account,password,name) VALUES (?,?,'清和')", username, hash)
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	defer db.ExecCtx(ctx, "DELETE FROM admin_account WHERE id=?", id)
	if _, err = db.ExecCtx(ctx, "INSERT INTO auth_identity(domain,user_id,username,email,password_hash,verified_at) VALUES ('admin',?,?,?,?,NOW())", id, username, email, hash); err != nil {
		t.Fatal(err)
	}
	defer db.ExecCtx(ctx, "DELETE FROM auth_identity WHERE domain='admin' AND user_id=?", id)
	if _, err = db.ExecCtx(ctx, "INSERT INTO master_invitation(account_id,temple_code,master_code,email,username,status,created_by) VALUES (?,'temple',?,?,?,'activated',1)", id, username, email, username); err != nil {
		t.Fatal(err)
	}
	defer db.ExecCtx(ctx, "DELETE FROM master_invitation WHERE account_id=?", id)
	updated := username + "new"
	if _, err = s.ChangeUsername(ctx, "admin", id, updated, 50); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Find(ctx, "admin", username); err == nil {
		t.Fatal("old master username retained")
	}
	if err = s.ChangePassword(ctx, "admin", id, password, password+"new"); err != nil {
		t.Fatal(err)
	}
	var count int
	err = db.QueryRowCtx(ctx, &count, `SELECT COUNT(*) FROM admin_account a JOIN master_invitation i ON i.account_id=a.id
        JOIN auth_identity u ON u.domain='admin' AND u.user_id=a.id
        WHERE a.id=? AND a.name='清和' AND a.account=? AND i.username=a.account AND u.username=a.account AND a.password=u.password_hash`, id, updated)
	if err != nil || count != 1 {
		t.Fatal("master identity and login diverged", err)
	}
	if _, err = s.PasswordLogin(ctx, "admin", updated, password+"new"); err != nil {
		t.Fatal(err)
	}
}

func TestLegacyMasterSettingsIntegration(t *testing.T) {
	dsn, host := os.Getenv("IDENTITY_TEST_MYSQL"), os.Getenv("IDENTITY_TEST_REDIS")
	if dsn == "" || host == "" {
		t.Skip("requires disposable onboarding schema")
	}
	db := sqlx.NewMysql(dsn)
	ctx := context.Background()
	r := redis.MustNewRedis(redis.RedisConf{Host: host, Type: "node"})
	s := Accounts{DB: db, Challenges: &Challenges{Redis: r, Secret: RandomID()}}
	name := "old_" + RandomID()[:10]
	pwd := "Old-fixture-" + RandomID()
	hash, err := HashPassword(pwd)
	if err != nil {
		t.Fatal(err)
	}
	row, err := db.ExecCtx(ctx, "INSERT INTO admin_account(account,password,name) VALUES(?,?,'静心')", name, hash)
	if err != nil {
		t.Fatal(err)
	}
	id, err := row.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	defer db.ExecCtx(ctx, "DELETE FROM admin_account WHERE id=?", id)
	before, err := s.Settings(ctx, "admin", id, 30)
	if err != nil || before.Username != name || before.EmailVerified {
		t.Fatal("legacy master settings", err)
	}
	sid, err := s.IssueSession(ctx, "admin", id, hash, 60)
	if err != nil {
		t.Fatal(err)
	}
	changed := "new" + RandomID()[:10]
	out, err := s.ChangeUsername(ctx, "admin", id, changed, 30)
	if err != nil || out.Username != changed || out.NextChange == "" || out.EmailVerified {
		t.Fatal("legacy rename", err)
	}
	if _, err = s.ChangeUsername(ctx, "admin", id, changed+"x", 30); err == nil {
		t.Fatal("legacy cooldown not enforced")
	}
	if err = s.ChangePassword(ctx, "admin", id, "wrong", pwd+"next"); err == nil {
		t.Fatal("accepted incorrect password")
	}
	if err = s.ChangePassword(ctx, "admin", id, pwd, pwd+"next"); err != nil {
		t.Fatal(err)
	}
	if CheckSession(ctx, r, sid, "admin", id) == nil {
		t.Fatal("retained old master session")
	}
	var updated string
	if err = db.QueryRowCtx(ctx, &updated, "SELECT password FROM admin_account WHERE id=? AND account=? AND name='静心'", id, changed); err != nil || !CheckPassword(updated, pwd+"next") {
		t.Fatal("legacy credential", err)
	}
	var n int
	if err = db.QueryRowCtx(ctx, &n, "SELECT COUNT(*) FROM auth_identity WHERE domain='admin' AND user_id=?", id); err != nil || n != 0 {
		t.Fatal("unexpected identity created")
	}
}
