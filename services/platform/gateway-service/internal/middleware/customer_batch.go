package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/askxuan/common"
)

type accessCheck struct {
	token string
	reply chan error
}
type accessGroup struct{ checks []accessCheck }

// Only requests already waiting at dispatch share a trip to the authority.
type CustomerAccessBatch struct {
	mu      sync.Mutex
	pending *accessGroup
}

var errLegacyAccess = errors.New("authority has no batch endpoint")
var errTemporaryAccess = errors.New("customer authority temporarily unavailable")

func (s *SecurityClient) checkCustomer(ctx context.Context, token string) error {
	if ctx.Err() != nil {
		return common.ErrDependencyUnavailable
	}
	q := s.CustomerBatch
	check := accessCheck{token, make(chan error, 1)}
	q.mu.Lock()
	group := q.pending
	if group == nil {
		group = &accessGroup{}
		q.pending = group
		time.AfterFunc(12*time.Millisecond, func() {
			q.mu.Lock()
			if q.pending == group {
				q.pending = nil
			}
			q.mu.Unlock()
			codes, err := s.customerBatchResult(group.checks)
			for i, c := range group.checks {
				result := err
				if result == nil {
					switch *codes[i] {
					case 0:
					case common.ErrSessionRevoked.Code:
						result = common.ErrSessionRevoked
					case common.ErrTokenInvalid.Code:
						result = common.ErrTokenInvalid
					case common.ErrDependencyUnavailable.Code:
						result = errTemporaryAccess
					default:
						result = common.ErrDependencyUnavailable
					}
				}
				c.reply <- result
			}
		})
	}
	group.checks = append(group.checks, check)
	if len(group.checks) == 64 {
		q.pending = nil
	}
	q.mu.Unlock()
	select {
	case <-ctx.Done():
		return common.ErrDependencyUnavailable
	case err := <-check.reply:
		if ctx.Err() != nil {
			return common.ErrDependencyUnavailable
		}
		return err
	}
}

func (s *SecurityClient) customerBatchResult(group []accessCheck) ([]*int, error) {
	timeout := 3 * time.Second
	if s.Client != nil && s.Client.Timeout > 0 {
		timeout = s.Client.Timeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	// One live database read occupies one slot, regardless of how many customers it covers.
	if s.AccessSlots != nil {
		select {
		case s.AccessSlots <- struct{}{}:
			defer func() { <-s.AccessSlots }()
		case <-ctx.Done():
			return nil, common.ErrDependencyUnavailable
		}
	}
	tokens := make([]string, len(group))
	for i, c := range group {
		tokens[i] = c.token
	}
	body, err := json.Marshal(tokens)
	if err != nil {
		return nil, common.ErrDependencyUnavailable
	}
	token, err := common.SignServiceToken(s.Secret, "gateway-service")
	if err != nil {
		return nil, common.ErrDependencyUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.AuthURL, "/")+"/internal/gateway/customer-access", bytes.NewReader(body))
	if err != nil {
		return nil, common.ErrDependencyUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, errTemporaryAccess
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusNotFound, http.StatusMethodNotAllowed:
		return nil, errLegacyAccess
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return nil, errTemporaryAccess
	}
	var codes []*int
	if res.StatusCode != http.StatusOK || res.Header.Get("X-AskXuan-Session-Checked") != "1" || json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&codes) != nil || len(codes) != len(group) {
		return nil, common.ErrDependencyUnavailable
	}
	for _, code := range codes {
		if code == nil {
			return nil, common.ErrDependencyUnavailable
		}
	}
	return codes, nil
}
