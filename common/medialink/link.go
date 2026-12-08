// Package medialink signs short-lived grants for one media object and operation.
package medialink

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const Prefix = "/api/v1/media/transfer/"
const Lifetime = 5 * time.Minute

func Key(secret, method string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte("askxuan-media-v1/" + method))
	return hex.EncodeToString(h.Sum(nil))
}

// SharedURL is a stable capability for media its publisher shares with other people.
func SharedURL(secret string, id int64, object string) string {
	return "/api/v1/media/shared/" + strconv.FormatInt(id, 10) + "/" + sign(Key(secret, "shared"), "GET", id, "shared", object, "")
}

func sign(key, method string, id int64, kind, owner, expires string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(strings.Join([]string{method, strconv.FormatInt(id, 10), kind, owner, expires}, "\n")))
	return hex.EncodeToString(h.Sum(nil))
}
func URL(key, method string, id int64, kind, owner string, now time.Time) string {
	exp := strconv.FormatInt(now.Add(Lifetime).Unix(), 10)
	q := url.Values{"account": {kind}, "owner": {owner}, "exp": {exp}, "sig": {sign(key, method, id, kind, owner, exp)}}
	return Prefix + strconv.FormatInt(id, 10) + "?" + q.Encode()
}
func Valid(key, method string, id int64, kind, owner string, q url.Values, now time.Time) bool {
	exp, err := strconv.ParseInt(q.Get("exp"), 10, 64)
	return len(key) >= 32 && id > 0 && owner != "" && q.Get("account") == kind && q.Get("owner") == owner && err == nil && exp >= now.Unix() && exp <= now.Add(Lifetime).Unix() && hmac.Equal([]byte(sign(key, method, id, kind, owner, q.Get("exp"))), []byte(q.Get("sig")))
}
