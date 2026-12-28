package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/askxuan/auth-service/internal/logic"
	"github.com/askxuan/auth-service/internal/svc"
	"github.com/askxuan/common"
	"github.com/askxuan/common/identity"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/zeromicro/go-zero/rest"
)

const googleCookie = "__Host-wenxuan-google"

func issueVisitor(w http.ResponseWriter, r *http.Request, sc *svc.ServiceContext, a *identity.Account) {
	result, err := logic.NewLoginLogic(r.Context(), sc).IssueCustomer(a.UserID, a.PasswordHash)
	if err != nil {
		common.JsonError(w, err)
		return
	}
	common.Ok(w, result)
}

type googleRequest struct {
	Channel     string `json:"channel"`
	Action      string `json:"action"`
	Credential  string `json:"credential"`
	Code        string `json:"code"`
	Email       string `json:"email"`
	CaptchaID   string `json:"captchaId"`
	CaptchaCode string `json:"captchaCode"`
}

func readGoogle(w http.ResponseWriter, r *http.Request, in *googleRequest) bool {
	w.Header().Set("Cache-Control", "no-store")
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") ||
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(in) != nil ||
		(in.Action != "login" && in.Action != "link") {
		common.JsonError(w, common.ErrParam)
		return false
	}
	return true
}

type googleVerification interface {
	Verify(context.Context, string) (*oidc.IDToken, error)
}

func verifiedGoogle(ctx context.Context, verifier googleVerification, client, nonce, value string) (string, string, error) {
	invalid := errors.New("Google 登录验证未通过，请重试")
	if len(nonce) != 48 || value == "" {
		return "", "", invalid
	}
	token, err := verifier.Verify(ctx, value)
	if err != nil || token.Subject == "" || len(token.Subject) > 255 || token.Nonce != nonce || len(token.Audience) != 1 || token.Audience[0] != client {
		return "", "", invalid
	}
	var claims struct {
		Email           string `json:"email"`
		Verified        bool   `json:"email_verified"`
		AuthorizedParty string `json:"azp"`
	}
	if token.Claims(&claims) != nil || !claims.Verified || (claims.AuthorizedParty != "" && claims.AuthorizedParty != client) {
		return "", "", invalid
	}
	email, err := identity.NormalizeEmail(claims.Email)
	if err != nil {
		return "", "", invalid
	}
	return token.Subject, email, nil
}

func googleAccount(ctx context.Context, sc *svc.ServiceContext, subject, verified string, in googleRequest) (*identity.Account, error) {
	if in.Action == "link" {
		mail, err := identity.NormalizeEmail(in.Email)
		if err != nil || mail != verified {
			return nil, errors.New("请使用与问玄账号一致的 Google 邮箱")
		}
		a, err := sc.Accounts.ConfirmEmail(ctx, mail, "google_link", in.Code)
		if err != nil {
			return nil, err
		}
		// The first association requires both forms of proof. Do not replace a prior binding.
		if _, err = sc.DB.ExecCtx(ctx, `INSERT INTO google_customer_identity(subject,user_id)
    SELECT ?,user_id FROM auth_identity WHERE domain='user' AND user_id=? AND email=? AND verified_at IS NOT NULL`, subject, a.UserID, mail); err != nil {
			return nil, errors.New("未能绑定，请检查是否已经关联账号")
		}
	}
	var account identity.Account
	err := sc.DB.QueryRowCtx(ctx, &account, `SELECT i.domain,i.user_id,i.username,i.email,i.password_hash
 FROM google_customer_identity g JOIN auth_identity i ON i.domain='user' AND i.user_id=g.user_id
 WHERE g.subject=? AND i.email=? AND i.verified_at IS NOT NULL`, subject, verified)
	if err != nil {
		return nil, errors.New("请先使用问玄已验证邮箱关联 Google 账号")
	}
	return &account, nil
}

// Each client has its own Google audience, cookie and challenge purpose.
// Existing browsers send no channel and retain their original login contract.
type googleClient struct {
	id, cookie, purposePrefix string
	verifier                  googleVerification
}

func googleClients(keys oidc.KeySet) map[string]googleClient {
	web := strings.TrimSpace(os.Getenv("AUTH_GOOGLE_WEB_CLIENT_ID"))
	ios := strings.TrimSpace(os.Getenv("AUTH_GOOGLE_IOS_CLIENT_ID"))
	const suffix = ".apps.googleusercontent.com"
	valid := func(id string) bool {
		return len(id) > len(suffix) && strings.HasSuffix(id, suffix) && !strings.ContainsAny(id, " /?#\\")
	}
	if !valid(web) {
		return nil
	}
	makeClient := func(id, cookie, prefix string) googleClient {
		return googleClient{
			id: id, cookie: cookie, purposePrefix: prefix,
			verifier: oidc.NewVerifier("https://accounts.google.com", keys, &oidc.Config{ClientID: id, SupportedSigningAlgs: []string{oidc.RS256}}),
		}
	}
	clients := map[string]googleClient{"": makeClient(web, googleCookie, "")}
	if valid(ios) && ios != web {
		clients["ios"] = makeClient(ios, googleCookie+"-ios", "ios:")
	}
	return clients
}

func registerGoogle(server *rest.Server, sc *svc.ServiceContext) map[string]googleClient {
	if sc.Accounts == nil {
		return nil
	}
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), &http.Client{Timeout: 6 * time.Second}), "https://www.googleapis.com/oauth2/v3/certs")
	clients := googleClients(keys)
	if len(clients) == 0 {
		return nil
	}
	server.AddRoute(rest.Route{Method: "POST", Path: "/api/v1/auth/google/start", Handler: func(w http.ResponseWriter, r *http.Request) {
		var in googleRequest
		if !readGoogle(w, r, &in) {
			return
		}
		client, ok := clients[in.Channel]
		if !ok {
			common.JsonError(w, common.ErrParam)
			return
		}
		if !checkHuman(w, r, sc, in.CaptchaID, in.CaptchaCode) {
			return
		}
		nonce := identity.RandomID()
		if err := sc.Accounts.Challenges.Save(r.Context(), "google", nonce, client.purposePrefix+in.Action, 300); err != nil {
			common.JsonError(w, common.ErrSystem)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: client.cookie, Value: nonce, Path: "/", MaxAge: 300, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		common.Ok(w, map[string]string{"clientId": client.id, "nonce": nonce})
	}})
	server.AddRoute(rest.Route{Method: "POST", Path: "/api/v1/auth/google/finish", Handler: func(w http.ResponseWriter, r *http.Request) {
		var in googleRequest
		if !readGoogle(w, r, &in) {
			return
		}
		client, ok := clients[in.Channel]
		if !ok {
			common.JsonError(w, common.ErrParam)
			return
		}
		cookie, err := r.Cookie(client.cookie)
		if err != nil || len(cookie.Value) != 48 {
			common.JsonError(w, common.ErrParam)
			return
		}
		if err = sc.Accounts.Challenges.Consume(r.Context(), "google", cookie.Value, client.purposePrefix+in.Action, 1); err != nil {
			identityError(w, errors.New("登录已超时，请重新开始"))
			return
		}
		http.SetCookie(w, &http.Cookie{Name: client.cookie, Path: "/", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		subject, email, err := verifiedGoogle(r.Context(), client.verifier, client.id, cookie.Value, in.Credential)
		if err != nil {
			identityError(w, err)
			return
		}
		account, err := googleAccount(r.Context(), sc, subject, email, in)
		if err != nil {
			identityError(w, err)
			return
		}
		issueVisitor(w, r, sc, account)
	}})
	return clients
}
