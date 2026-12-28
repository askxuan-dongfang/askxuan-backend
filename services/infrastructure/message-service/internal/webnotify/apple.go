package webnotify

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/askxuan/common/mqoutbox"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type appleSender func(ctx context.Context, token, bundle, environment, collapse string, payload any, expires time.Time) (permanent bool, err error)

// Use the identity written by RegisterDeviceTokenLogic. The master's login
// user ID is not the master ID. Only the role-specific app may receive a job.
const activeIOS = `d.platform='ios' AND d.status='active' AND d.apns_environment IN ('production','sandbox')
	AND ((d.client_type='customer' AND d.bundle_id='com.dongfang.customer' AND d.chat_identity=CONCAT('u_',d.user_id))
	OR (d.client_type='master' AND d.bundle_id='com.askxuan.master' AND d.chat_identity REGEXP '^m_[1-9][0-9]*$'))`

func queueAppleMessage(ctx context.Context, tx sqlx.Session, recipient string, id int64) error {
	if !ValidRecipient(recipient) {
		return nil
	}
	identity := recipient
	if !strings.HasPrefix(identity, "m_") {
		identity = "u_" + recipient
	}
	_, err := tx.ExecCtx(ctx, `INSERT IGNORE INTO event_outbox (event_key,aggregate_type,aggregate_id,event_type,exchange_name,payload)
		SELECT CONCAT('apns:message:',?,':',d.id),'message',?,'message','apns',
		JSON_OBJECT('deviceId',d.id,'owner',d.chat_identity,'sourceId',?)
		FROM device_token d WHERE d.chat_identity=? AND `+activeIOS, id, id, id, identity)
	return err
}

func queueAppleAnnouncement(ctx context.Context, tx sqlx.Session, id int64) error {
	_, err := tx.ExecCtx(ctx, `INSERT IGNORE INTO event_outbox (event_key,aggregate_type,aggregate_id,event_type,exchange_name,payload)
		SELECT CONCAT('apns:announcement:',a.id,':',UNIX_TIMESTAMP(a.publish_time),':',d.id),'announcement',a.id,'announcement','apns',
		JSON_OBJECT('deviceId',d.id,'owner',d.chat_identity,'sourceId',a.id,'publishedAt',CAST(a.publish_time AS CHAR))
		FROM system_announcement a JOIN device_token d ON a.target_audience='all' OR a.target_audience=d.client_type
		WHERE a.id=? AND a.status='published' AND `+activeIOS, id)
	return err
}

type appleDevice struct {
	Token       string `db:"device_token"`
	Bundle      string `db:"bundle_id"`
	Environment string `db:"apns_environment"`
	Role        string `db:"client_type"`
	Expires     int64  `db:"expires_at"`
}

func (s *Service) deliverApple(ctx context.Context, job mqoutbox.Message) error {
	if s.apple == nil {
		return errors.New("APNs unavailable")
	}
	var target struct {
		DeviceID    int64  `json:"deviceId"`
		Owner       string `json:"owner"`
		SourceID    int64  `json:"sourceId"`
		PublishedAt string `json:"publishedAt"`
	}
	if err := json.Unmarshal([]byte(job.Payload), &target); err != nil {
		return err
	}

	// Check ownership and the source record again at delivery, including on
	// retries. Tokens and private message contents never enter the outbox.
	query := `SELECT d.device_token,d.bundle_id,d.apns_environment,d.client_type,`
	args := []any{target.SourceID, target.DeviceID, target.Owner}
	body := "你收到一条新消息"
	switch job.EventType {
	case "message":
		query += `UNIX_TIMESTAMP(m.create_time + INTERVAL 1 HOUR) AS expires_at
			FROM device_token d JOIN message m ON m.id=? AND m.user_id=IF(d.client_type='master',d.chat_identity,d.user_id)
			WHERE d.id=? AND d.chat_identity=? AND m.is_read=0 AND m.create_time>NOW()-INTERVAL 1 HOUR AND `
	case "announcement":
		body = "有一条新公告"
		query += `UNIX_TIMESTAMP(a.publish_time + INTERVAL 1 HOUR) AS expires_at
			FROM device_token d JOIN system_announcement a ON a.id=? AND (a.target_audience='all' OR a.target_audience=d.client_type)
			WHERE d.id=? AND d.chat_identity=? AND a.status='published' AND a.publish_time=?
			AND a.publish_time>NOW()-INTERVAL 1 HOUR AND `
		args = append(args, target.PublishedAt)
	default:
		return errors.New("unknown APNs event")
	}
	var device appleDevice
	if err := s.db.QueryRowCtx(ctx, &device, query+activeIOS, args...); err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil
		}
		return err
	}
	title := "问玄东方"
	if device.Role == "master" {
		title = "问玄大师"
	}
	payload := map[string]any{
		"kind": job.EventType, "audience": device.Role,
		"aps": map[string]any{"alert": map[string]string{"title": title, "body": body}, "sound": "default"},
	}
	permanent, err := s.apple(ctx, device.Token, device.Bundle, device.Environment,
		"askxuan-"+job.EventType, payload, time.Unix(device.Expires, 0))
	if permanent {
		_, err = s.db.ExecCtx(ctx, `UPDATE device_token SET status='inactive' WHERE id=? AND chat_identity=?`, target.DeviceID, target.Owner)
		return err
	}
	if err != nil {
		// Provider errors can include the device token in the request URL.
		return errors.New("APNs provider request failed")
	}
	return nil
}
