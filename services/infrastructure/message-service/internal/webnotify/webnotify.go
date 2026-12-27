package webnotify

import (
	"context"
	"crypto/ecdh"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/askxuan/common"
	"github.com/askxuan/common/mqoutbox"
	"github.com/askxuan/common/push"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type Service struct {
	db      sqlx.SqlConn
	options webpush.Options
	apple   appleSender
}

// Browser and Apple notifications share one relay. A configuration error
// on one channel must not disable the other channel.
func FromEnv(db sqlx.SqlConn) (*Service, error) {
	s, webErr := browserFromEnv(db)
	path, key, team := os.Getenv("APNS_KEY_FILE"), os.Getenv("APNS_KEY_ID"), os.Getenv("APNS_TEAM_ID")
	if path == "" && key == "" && team == "" {
		return s, webErr
	}
	client, err := push.NewAPNS(path, key, team)
	if err != nil {
		return s, errors.Join(webErr, errors.New("APNs requires a readable signing key, key ID and team ID"))
	}
	if s == nil {
		s = &Service{db: db}
	}
	s.apple = client.SendUntil
	return s, webErr
}

func browserFromEnv(db sqlx.SqlConn) (*Service, error) {
	pub, priv, subject := os.Getenv("WEB_PUSH_VAPID_PUBLIC_KEY"), os.Getenv("WEB_PUSH_VAPID_PRIVATE_KEY"), os.Getenv("WEB_PUSH_VAPID_SUBJECT")
	if pub == "" && priv == "" && subject == "" {
		return nil, nil
	}
	publicKey, publicErr := base64.RawURLEncoding.DecodeString(pub)
	privateKey, privateErr := base64.RawURLEncoding.DecodeString(priv)
	key, err := ecdh.P256().NewPrivateKey(privateKey)
	subject = strings.TrimPrefix(strings.TrimSpace(subject), "mailto:")
	contactURL, urlErr := url.Parse(subject)
	contactMail, mailErr := mail.ParseAddress(subject)
	validContact := (urlErr == nil && contactURL.Scheme == "https" && contactURL.Hostname() != "" && contactURL.User == nil) ||
		(mailErr == nil && contactMail.Address == subject)
	if publicErr != nil || privateErr != nil || err != nil || string(key.PublicKey().Bytes()) != string(publicKey) || !validContact {
		return nil, errors.New("Web Push requires matching VAPID keys and an HTTPS or email contact")
	}
	return &Service{db: db, options: webpush.Options{
		VAPIDPublicKey: pub, VAPIDPrivateKey: priv, Subscriber: subject, TTL: 3600,
		HTTPClient: &http.Client{
			Timeout:       8 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}}, nil
}

func (s *Service) PublicKey() string {
	if s == nil {
		return ""
	}
	return s.options.VAPIDPublicKey
}

func validEndpoint(endpoint string) bool {
	address, err := url.Parse(endpoint)
	if err != nil || len(endpoint) > 2048 || address.Scheme != "https" || address.User != nil || address.Fragment != "" || address.Port() != "" || address.Path == "" {
		return false
	}
	host := address.Hostname()
	if host == "jmt17.google.com" {
		token, ok := strings.CutPrefix(address.Path, "/fcm/send/")
		return ok && token != "" && !strings.ContainsAny(token, "/.")
	}
	return host == "fcm.googleapis.com" || host == "webpush.googleapis.com" || host == "updates.push.services.mozilla.com" ||
		strings.HasSuffix(host, ".push.apple.com") || strings.HasSuffix(host, ".notify.windows.com")
}

func (s *Service) Subscribe(ctx context.Context, recipient, audience string, sub webpush.Subscription) error {
	if s.PublicKey() == "" {
		return common.ErrNotImplemented
	}
	key, keyErr := base64.RawURLEncoding.DecodeString(sub.Keys.P256dh)
	secret, secretErr := base64.RawURLEncoding.DecodeString(sub.Keys.Auth)
	_, curveErr := ecdh.P256().NewPublicKey(key)
	if !validEndpoint(sub.Endpoint) || keyErr != nil || curveErr != nil || secretErr != nil || len(secret) != 16 {
		return common.ErrParamInvalid
	}
	hash := sha256.Sum256([]byte(sub.Endpoint))
	db, err := s.db.RawDB()
	if err != nil {
		return err
	}
	// Do not include the subscription secrets in sqlx statement logs.
	_, err = db.ExecContext(ctx, `INSERT INTO web_push_subscription (user_id,audience,endpoint_hash,endpoint,p256dh,auth)
		VALUES (?,?,?,?,?,?) ON DUPLICATE KEY UPDATE user_id=VALUES(user_id),audience=VALUES(audience),p256dh=VALUES(p256dh),auth=VALUES(auth)`,
		recipient, audience, hash[:], sub.Endpoint, sub.Keys.P256dh, sub.Keys.Auth)
	return err
}

func (s *Service) Unsubscribe(ctx context.Context, recipient, endpoint string) error {
	if s.PublicKey() == "" {
		return nil
	}
	if endpoint == "" || len(endpoint) > 2048 {
		return common.ErrParamInvalid
	}
	hash := sha256.Sum256([]byte(endpoint))
	_, err := s.db.ExecCtx(ctx, `DELETE FROM web_push_subscription WHERE user_id=? AND endpoint_hash=?`, recipient, hash[:])
	return err
}

// Queue one outbox job per device so a retry only touches the device that failed.
func (s *Service) QueueMessage(ctx context.Context, tx sqlx.Session, recipient string, id int64) error {
	if s == nil {
		return nil
	}
	if s.apple != nil {
		if err := queueAppleMessage(ctx, tx, recipient, id); err != nil {
			return err
		}
	}
	if s.PublicKey() == "" {
		return nil
	}
	_, err := tx.ExecCtx(ctx, `INSERT INTO event_outbox (event_key,aggregate_type,aggregate_id,event_type,exchange_name,payload)
		SELECT CONCAT('message:',?,':',id),'message',?,'message','web_push',JSON_OBJECT('subscriptionId',id,'recipient',user_id,'sourceId',?)
		FROM web_push_subscription WHERE user_id=?`, id, id, id, recipient)
	return err
}

func (s *Service) QueueAnnouncement(ctx context.Context, tx sqlx.Session, id int64) error {
	if s == nil {
		return nil
	}
	if s.apple != nil {
		if err := queueAppleAnnouncement(ctx, tx, id); err != nil {
			return err
		}
	}
	if s.PublicKey() == "" {
		return nil
	}
	_, err := tx.ExecCtx(ctx, `INSERT IGNORE INTO event_outbox (event_key,aggregate_type,aggregate_id,event_type,exchange_name,payload)
		SELECT CONCAT('announcement:',a.id,':',UNIX_TIMESTAMP(a.publish_time),':',s.id),'announcement',a.id,'announcement','web_push',
		JSON_OBJECT('subscriptionId',s.id,'recipient',s.user_id,'sourceId',a.id,'publishedAt',CAST(a.publish_time AS CHAR))
		FROM system_announcement a JOIN web_push_subscription s ON a.target_audience='all' OR a.target_audience=s.audience
		WHERE a.id=? AND a.status='published'`, id)
	return err
}

func (s *Service) Start(ctx context.Context) {
	if s != nil {
		go mqoutbox.NewRelay(s.db, s.deliver).Start(ctx)
	}
}

func (s *Service) deliver(ctx context.Context, job mqoutbox.Message) error {
	if job.Exchange == "apns" {
		return s.deliverApple(ctx, job)
	}
	if job.Exchange != "web_push" || s.PublicKey() == "" {
		return errors.New("notification channel unavailable")
	}
	var target struct {
		SubscriptionID int64  `json:"subscriptionId"`
		Recipient      string `json:"recipient"`
		SourceID       int64  `json:"sourceId"`
		PublishedAt    string `json:"publishedAt"`
	}
	if err := json.Unmarshal([]byte(job.Payload), &target); err != nil {
		return err
	}
	var sub struct {
		Audience string `db:"audience"`
		URL      string `db:"endpoint"`
		Key      string `db:"p256dh"`
		Secret   string `db:"auth"`
	}
	query := `SELECT s.audience,s.endpoint,s.p256dh,s.auth FROM web_push_subscription s `
	args := []any{target.SourceID, target.SubscriptionID, target.Recipient}
	switch job.EventType {
	case "message":
		query += `JOIN message m ON m.id=? AND m.user_id=s.user_id AND m.is_read=0 AND m.create_time>NOW()-INTERVAL 1 HOUR `
	case "announcement":
		query += `JOIN system_announcement a ON a.id=? AND a.status='published' AND (a.target_audience='all' OR a.target_audience=s.audience) `
	default:
		return fmt.Errorf("unexpected Web Push job type %q", job.EventType)
	}
	query += `WHERE s.id=? AND s.user_id=?`
	if job.EventType == "announcement" {
		query += ` AND a.publish_time=? AND a.publish_time>NOW()-INTERVAL 1 HOUR`
		args = append(args, target.PublishedAt)
	}
	if err := s.db.QueryRowCtx(ctx, &sub, query, args...); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil
		}
		return err
	}
	return s.send(ctx, target.SubscriptionID, target.Recipient, job.EventType, sub.Audience, webpush.Subscription{
		Endpoint: sub.URL, Keys: webpush.Keys{P256dh: sub.Key, Auth: sub.Secret},
	})
}

func (s *Service) send(ctx context.Context, id int64, recipient, kind, audience string, sub webpush.Subscription) error {
	if !validEndpoint(sub.Endpoint) {
		return errors.New("invalid stored Web Push endpoint")
	}
	// The browser may display this on a shared lock screen. No business text or IDs leave the site.
	payload, err := json.Marshal(map[string]string{"kind": kind, "audience": audience})
	if err != nil {
		return err
	}
	options := s.options
	options.Topic = "askxuan-" + kind
	response, err := webpush.SendNotificationWithContext(ctx, payload, &sub, &options)
	if err != nil {
		return errors.New("Web Push provider request failed")
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone {
		hash := sha256.Sum256([]byte(sub.Endpoint))
		_, err := s.db.ExecCtx(ctx, `DELETE FROM web_push_subscription WHERE id=? AND user_id=? AND endpoint_hash=?`, id, recipient, hash[:])
		return err
	}
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("Web Push provider returned HTTP %d", response.StatusCode)
}

func ValidRecipient(recipient string) bool {
	id := strings.TrimPrefix(recipient, "m_")
	n, err := strconv.ParseInt(id, 10, 64)
	return err == nil && n > 0 && id == strconv.FormatInt(n, 10)
}
