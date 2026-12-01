package logic

import (
	"context"
	"errors"
	"github.com/askxuan/auth-service/internal/model"
	"github.com/askxuan/auth-service/internal/svc"
	"github.com/askxuan/common"
	"github.com/askxuan/common/identity"
	"strings"
)

// CurrentCustomerAccess reloads status and its durable revision on every human
// user request. It deliberately does not cache availability or infer an admin
// identity from the numeric ID. Reads failing are never permission to proceed.
func CurrentCustomerAccess(ctx context.Context, s *svc.ServiceContext, c *common.CustomClaims) (common.TokenInfo, error) {
	if !customerClaims(c) {
		return common.TokenInfo{}, common.ErrTokenInvalid
	}
	u, err := s.UserReadonlyModel.FindByID(ctx, c.UserId)
	return customerTokenInfo(c, u, err)
}

func customerClaims(c *common.CustomClaims) bool {
	return c != nil && c.UserType == "user" && !c.IsRefreshToken() && c.UserId > 0 && c.ClientID == "customer" && len(c.Roles) == 1 && c.HasRole("customer")
}

func CustomerAccessBatch(ctx context.Context, s *svc.ServiceContext, tokens []string) []int {
	codes := make([]int, len(tokens))
	claims := make([]*common.CustomClaims, 0, len(tokens))
	positions := make([]int, 0, len(tokens))
	sessions := make([]identity.SessionLookup, 0, len(tokens))
	ids := make([]any, 0, len(tokens))
	for i, token := range tokens {
		c, err := common.ParseToken(s.Config.Auth.AccessSecret, token)
		if err == nil && c.HasRetiredTempleRole() {
			codes[i] = common.ErrSessionRevoked.Code
			continue
		}
		if err != nil || !customerClaims(c) {
			codes[i] = common.ErrTokenInvalid.Code
			continue
		}
		codes[i] = common.ErrDependencyUnavailable.Code
		claims = append(claims, c)
		positions = append(positions, i)
		ids = append(ids, c.UserId)
		sessions = append(sessions, identity.SessionLookup{SID: c.SessionID, Domain: "user", UserID: c.UserId})
	}
	if len(ids) == 0 || s.SessionRedis == nil {
		return codes
	}
	checked := identity.CheckSessions(ctx, s.SessionRedis, sessions)
	var rows []model.User
	query := "SELECT id,status,authz_version FROM askxuan_user.user WHERE id IN (" + strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",") + ")"
	err := s.DB.QueryRowsPartialCtx(ctx, &rows, query, ids...)
	users := make(map[int64]*model.User, len(rows))
	for i := range rows {
		users[rows[i].Id] = &rows[i]
	}
	for j, i := range positions {
		if errors.Is(checked[j], identity.ErrSessionInvalid) {
			codes[i] = common.ErrSessionRevoked.Code
			continue
		}
		if checked[j] != nil || err != nil {
			continue
		}
		c := claims[j]
		if _, e := customerTokenInfo(c, users[c.UserId], nil); e != nil {
			codes[i] = common.ErrSessionRevoked.Code
		} else {
			codes[i] = 0
		}
	}
	return codes
}

func customerTokenInfo(c *common.CustomClaims, u *model.User, err error) (common.TokenInfo, error) {
	if err != nil {
		return common.TokenInfo{}, refreshLookupError(err)
	}
	if u == nil || u.Id != c.UserId || u.Status != 1 || u.AuthzVersion != c.AccountVersion {
		return common.TokenInfo{}, common.ErrSessionRevoked
	}
	return common.TokenInfo{UserId: u.Id, Mobile: u.Mobile, UserType: "user", Roles: []string{model.RoleCodeCustomer}, ClientID: "customer", AccountVersion: u.AuthzVersion}, nil
}
