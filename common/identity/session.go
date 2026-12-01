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
	return CheckSessions(ctx, r, []SessionLookup{{sid, domain, id}})[0]
}

type SessionLookup struct {
	SID, Domain string
	UserID      int64
}

// Keep separate key commands so the pipeline also works across Redis Cluster slots.
func CheckSessions(ctx context.Context, r *redis.Redis, lookups []SessionLookup) []error {
	type pair struct{ session, epoch *redis.StringCmd }
	pairs := make([]pair, len(lookups))
	results := make([]error, len(lookups))
	err := r.PipelinedCtx(ctx, func(pipe redis.Pipeliner) error {
		for i, q := range lookups {
			if q.SID == "" {
				results[i] = ErrSessionInvalid
				continue
			}
			pairs[i] = pair{pipe.Get(ctx, "identity:session:"+q.SID), pipe.Get(ctx, EpochKey(q.Domain, q.UserID))}
		}
		return nil
	})
	for i, p := range pairs {
		if results[i] != nil {
			continue
		}
		if err != nil && !errors.Is(err, redis.Nil) {
			results[i] = err
			continue
		}
		if e := p.epoch.Err(); e != nil && !errors.Is(e, redis.Nil) {
			results[i] = e
			continue
		}
		if e := p.session.Err(); e != nil && !errors.Is(e, redis.Nil) {
			results[i] = e
			continue
		}
		var s Session
		q := lookups[i]
		if json.Unmarshal([]byte(p.session.Val()), &s) != nil || s.Domain != q.Domain || s.UserID != q.UserID || s.Epoch != p.epoch.Val() {
			results[i] = ErrSessionInvalid
		}
	}
	return results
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
