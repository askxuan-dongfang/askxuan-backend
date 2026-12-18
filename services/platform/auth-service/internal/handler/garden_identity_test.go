package handler

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/askxuan/auth-service/internal/svc"
	"github.com/askxuan/common/identity"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// This test uses a process-local signer and public key set. No browser or identity provider participates.
func TestVisitorVerifiedIdentity(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	keys := &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}
	client := "test-client.apps.googleusercontent.com"
	nonce := identity.RandomID()
	verifier := oidc.NewVerifier("https://accounts.google.com", keys, &oidc.Config{ClientID: client, SupportedSigningAlgs: []string{oidc.RS256}})
	sign := func(changes jwt.MapClaims) string {
		c := jwt.MapClaims{"iss": "https://accounts.google.com", "aud": client, "exp": time.Now().Add(time.Minute).Unix(), "sub": "fixture", "email": "person@example.test", "email_verified": true, "nonce": nonce}
		for k, v := range changes {
			c[k] = v
		}
		value, err := jwt.NewWithClaims(jwt.SigningMethodRS256, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	if id, mail, e := verifiedGoogle(ctx, verifier, client, nonce, sign(nil)); e != nil || id != "fixture" || mail != "person@example.test" {
		t.Fatal(e)
	}
	for _, wrong := range []jwt.MapClaims{{"nonce": "mismatch"}, {"sub": ""}, {"iss": "https://invalid.example"}, {"azp": "different"}, {"aud": "other"}, {"email_verified": false}, {"exp": 1}} {
		if _, _, e := verifiedGoogle(ctx, verifier, client, nonce, sign(wrong)); e == nil {
			t.Fatal("expected rejected identity")
		}
	}
}

type localMail struct {
	code    string
	purpose string
}

func (*localMail) Ready() bool { return true }
func (m *localMail) Send(_ context.Context, _ string, code, purpose string) error {
	m.code = code
	m.purpose = purpose
	return nil
}

func TestGardenEmailAndGoogleMySQL(t *testing.T) {
	dsn, host := os.Getenv("IDENTITY_TEST_MYSQL"), os.Getenv("IDENTITY_TEST_REDIS")
	if dsn == "" || host == "" || os.Getenv("GARDEN_IDENTITY_SANDBOX") != "1" {
		t.Skip("requires isolated email identity database")
	}
	ctx := context.Background()
	db := sqlx.NewMysql(dsn)
	ch := &identity.Challenges{Redis: redis.MustNewRedis(redis.RedisConf{Host: host, Type: "node"}), Secret: identity.RandomID()}
	mail := &localMail{}
	sc := &svc.ServiceContext{DB: db, Accounts: &identity.Accounts{DB: db, Challenges: ch, Mailer: mail}}
	const address = "pilgrim@example.test"
	if _, e := db.ExecCtx(ctx, "INSERT INTO auth_identity(domain,user_id,username,email,password_hash,verified_at) VALUES('user',90001,'pilgrim',?,'fixture',NOW())", address); e != nil {
		t.Fatal(e)
	}
	if e := sc.Accounts.SendCode(ctx, "admin", address, "login"); e == nil {
		t.Fatal("unexpected staff access")
	}
	if e := sc.Accounts.SendCode(ctx, "user", "other@example.test", "login"); e != nil || mail.code != "" {
		t.Fatal("unregistered recipient")
	}
	if e := sc.Accounts.SendCode(ctx, "user", address, "login"); e != nil || mail.purpose != "登录" {
		t.Fatal(e)
	}
	if _, e := sc.Accounts.ConfirmEmail(ctx, address, "google_link", mail.code); e == nil {
		t.Fatal("wrong purpose")
	}
	a, e := sc.Accounts.ConfirmEmail(ctx, strings.ToUpper(address), "login", mail.code)
	if e != nil || a.UserID != 90001 || a.Domain != "user" {
		t.Fatal("did not resolve expected customer")
	}
	if _, e = sc.Accounts.ConfirmEmail(ctx, address, "login", mail.code); e == nil {
		t.Fatal("should consume once")
	}
	if _, e = googleAccount(ctx, sc, "subject", address, googleRequest{Action: "login"}); e == nil {
		t.Fatal("silent association")
	}
	proof := googleRequest{Action: "link", Email: address, Code: "148025"}
	if e = ch.Save(ctx, "email", "user:google_link:"+address, proof.Code, 300); e != nil {
		t.Fatal(e)
	}
	if _, e = googleAccount(ctx, sc, "subject", "different@example.test", proof); e == nil {
		t.Fatal("mismatched account")
	}
	if _, e = googleAccount(ctx, sc, "subject", address, proof); e != nil {
		t.Fatal(e)
	}
	same, e := googleAccount(ctx, sc, "subject", address, googleRequest{Action: "login"})
	if e != nil || same.UserID != a.UserID {
		t.Fatal("Google did not resolve to existing customer")
	}
	if _, e = googleAccount(ctx, sc, "another-subject", address, googleRequest{Action: "login"}); e == nil {
		t.Fatal("email alone is not an identity")
	}
}
