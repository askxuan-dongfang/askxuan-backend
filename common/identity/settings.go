package identity

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var newUsernamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{3,31}$`)

func normalizeUsername(value string) (string, error) {
	value = strings.TrimSpace(value)
	if !newUsernamePattern.MatchString(value) {
		return "", fmt.Errorf("用户名需为 4–32 位英文字母或数字，以字母开头")
	}
	return strings.ToLower(value), nil
}

func randomNickname() string {
	places := [...]string{"山间", "松下", "溪畔", "林间", "云中", "湖畔", "南山", "竹里", "山前", "江上", "月下", "庭前"}
	moments := [...]string{"听雨", "观云", "听风", "拾光", "听泉", "望月", "寻梅", "看山", "赏雪", "听竹", "观星", "煮茶"}
	return places[rand.IntN(len(places))] + moments[rand.IntN(len(moments))] + digits(3)
}

// Called only after a successful customer login. A skipped prompt keeps the stored nickname.
func (s *Accounts) TakeNicknamePrompt(ctx context.Context, id int64) bool {
	result, err := s.DB.ExecCtx(ctx, "UPDATE auth_identity SET nickname_pending=0 WHERE domain='user' AND user_id=? AND nickname_pending=1", id)
	if err != nil {
		return false
	}
	n, err := result.RowsAffected()
	return err == nil && n == 1
}

type AccountSettings struct {
	EmailVerified bool   `db:"email_verified" json:"emailVerified"`
	Username      string `db:"username" json:"username"`
	NextChange    string `db:"next_change" json:"nextUsernameChangeAt,omitempty"`
	ChangeDays    int    `db:"change_days" json:"usernameChangeDays"`
}

func (s *Accounts) Settings(ctx context.Context, domain string, id int64, days int) (AccountSettings, error) {
	return readSettings(ctx, s.DB, domain, id, days)
}

func readSettings(ctx context.Context, db sqlx.Session, domain string, id int64, days int) (AccountSettings, error) {
	var out AccountSettings
	// Master accounts also support the original admin_account login without an email identity.
	source := `SELECT username, username_changed_at, verified_at FROM auth_identity WHERE domain='user' AND user_id=?`
	if domain == "admin" {
		source = `SELECT COALESCE(i.username,a.account) AS username, a.username_changed_at, i.verified_at
            FROM admin_account a LEFT JOIN auth_identity i ON i.domain='admin' AND i.user_id=a.id WHERE a.id=?`
	}
	err := db.QueryRowCtx(ctx, &out, `SELECT username, verified_at IS NOT NULL AS email_verified, ? AS change_days,
        IF(username_changed_at > UTC_TIMESTAMP() - INTERVAL ? DAY,
            DATE_FORMAT(username_changed_at + INTERVAL ? DAY, '%Y-%m-%dT%H:%i:%sZ'), '') AS next_change
        FROM (`+source+`) login`, days, days, days, id)
	if err != nil {
		return out, fmt.Errorf("暂时无法读取登录账号")
	}
	return out, nil
}

func (s *Accounts) ChangeUsername(ctx context.Context, domain string, id int64, value string, days int) (AccountSettings, error) {
	username, err := normalizeUsername(value)
	if err != nil {
		return AccountSettings{}, err
	}
	var out AccountSettings
	taken := errors.New("该用户名已被使用")
	unavailable := errors.New("请使用不同的用户名，并确认已到可修改时间")
	err = s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		query := `UPDATE auth_identity SET username=?,username_changed_at=UTC_TIMESTAMP()
            WHERE domain='user' AND user_id=? AND username<>?
            AND (username_changed_at IS NULL OR username_changed_at <= UTC_TIMESTAMP() - INTERVAL ? DAY)`
		if domain == "admin" {
			// Keep the same cooldown when a legacy master later verifies an email.
			query = `UPDATE admin_account a LEFT JOIN auth_identity i ON i.domain='admin' AND i.user_id=a.id
                SET a.account=?,a.username_changed_at=UTC_TIMESTAMP()
                WHERE a.id=? AND COALESCE(i.username,a.account)<>?
                AND (a.username_changed_at IS NULL OR a.username_changed_at <= UTC_TIMESTAMP() - INTERVAL ? DAY)`
			var used int
			if err := tx.QueryRowCtx(ctx, &used, "SELECT COUNT(*) FROM auth_identity WHERE domain='admin' AND username=? AND user_id<>?", username, id); err != nil {
				return err
			}
			if used != 0 {
				return taken
			}
		}
		result, err := tx.ExecCtx(ctx, query, username, id, username, days)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return unavailable
		}
		if domain == "admin" {
			// A master without a linked email keeps using admin_account alone.
			if _, err = tx.ExecCtx(ctx, "UPDATE auth_identity SET username=? WHERE domain='admin' AND user_id=?", username, id); err != nil {
				return err
			}
			if _, err = tx.ExecCtx(ctx, "UPDATE master_invitation SET username=? WHERE account_id=?", username, id); err != nil {
				return err
			}
		}
		out, err = readSettings(ctx, tx, domain, id, days)
		return err
	})
	if errors.Is(err, unavailable) {
		return AccountSettings{}, unavailable
	}
	if err != nil {
		var duplicate *mysql.MySQLError
		if errors.Is(err, taken) || (errors.As(err, &duplicate) && duplicate.Number == 1062) {
			return AccountSettings{}, taken
		}
		return AccountSettings{}, fmt.Errorf("修改用户名失败，请稍后重试")
	}
	return out, nil
}
