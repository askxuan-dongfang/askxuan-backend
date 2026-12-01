package identity

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"strconv"
	"strings"
)

// ErrSessionInvalid distinguishes revoked/missing sessions from a Redis outage.
var ErrSessionInvalid = errors.New("会话已失效")

type Session struct {
	Domain string `json:"domain"`
	UserID int64  `json:"userId"`
	Epoch  string `json:"epoch"`
}

func EpochKey(domain string, id int64) string {
	return "identity:epoch:" + domain + ":" + strconv.FormatInt(id, 10)
}
func CreateSession(ctx context.Context, r *redis.Redis, domain string, id int64, ttl int) (string, error) {
	epoch, e := r.GetCtx(ctx, EpochKey(domain, id))
	if e != nil {
		return "", e
	}
	sid := RandomID()
	b, _ := json.Marshal(Session{domain, id, epoch})
	e = r.SetexCtx(ctx, "identity:session:"+sid, string(b), ttl)
	return sid, e
}
func CheckSession(ctx context.Context, r *redis.Redis, sid, domain string, id int64) error {
	if sid == "" {
		return ErrSessionInvalid
	}
	var session, epoch *redis.StringCmd
	err := r.PipelinedCtx(ctx, func(pipe redis.Pipeliner) error {
		session = pipe.Get(ctx, "identity:session:"+sid)
		epoch = pipe.Get(ctx, EpochKey(domain, id))
		return nil
	})
	if err != nil && !errors.Is(err, redis.Nil) {
		return err
	}
	// A missing epoch is the initial revision. Keep a Redis failure distinct from it.
	if err := epoch.Err(); err != nil && !errors.Is(err, redis.Nil) {
		return err
	}
	if err := session.Err(); err != nil && !errors.Is(err, redis.Nil) {
		return err
	}
	var s Session
	if json.Unmarshal([]byte(session.Val()), &s) != nil || s.Domain != domain || s.UserID != id || s.Epoch != epoch.Val() {
		return ErrSessionInvalid
	}
	return nil
}
func SessionDomain(userType string, roles []string) string {
	if userType == "user" {
		return "user"
	}
	return "admin"
}
func RevokeSession(ctx context.Context, r *redis.Redis, sid string) error {
	if sid == "" || strings.Contains(sid, ":") {
		return nil
	}
	_, e := r.DelCtx(ctx, "identity:session:"+sid)
	return e
}
