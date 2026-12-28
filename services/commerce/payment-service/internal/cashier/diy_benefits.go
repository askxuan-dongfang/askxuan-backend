package cashier

import (
	"context"
	"slices"

	"github.com/askxuan/payment-service/internal/points"
)

// DIYBenefits is a public preview, never a checkout authorization. It exposes
// neither the material allowlist nor account or withdrawal details.
type DIYBenefits struct {
	SimulatedRewards  bool   `db:"-" json:"simulatedRewards"`
	Enabled           bool   `db:"enabled" json:"enabled"`
	Kind              string `db:"kind" json:"kind"`
	RateBps           int64  `db:"rate_bps" json:"rateBps"`
	CapCents          int64  `db:"cap_cents" json:"capCents"`
	WaitDays          int    `db:"wait_days" json:"waitDays"`
	Mode              string `db:"-" json:"mode"`
	EligibleMaterials bool   `db:"-" json:"eligibleMaterials"`
	PointsEveryCents  int64  `db:"-" json:"pointsEveryCents"`
}

func (s *Store) DIYBenefits(ctx context.Context, ids []int64) (DIYBenefits, error) {
	var info DIYBenefits
	err := s.DB.QueryRowPartialCtx(ctx, &info, `SELECT enabled,kind,rate_bps,cap_cents,wait_days FROM askxuan_diy.creator_reward_policy WHERE id=1`)
	if err != nil {
		return DIYBenefits{}, err
	}
	info.Mode = "unavailable"
	info.PointsEveryCents = points.CentsPerPoint
	switch {
	case s.Mock:
		info.Mode = "simulation"
		info.SimulatedRewards = true
	case s.Stripe != nil && !s.Stripe.Live:
		info.Mode = "test"
	case s.Stripe != nil && len(s.Stripe.MaterialIDs) > 0:
		info.Mode = "live"
		info.EligibleMaterials = approvedMaterials(ids, s.Stripe.MaterialIDs)
	}
	return info, nil
}

func approvedMaterials(items, allowed []int64) bool {
	for _, id := range items {
		if id <= 0 || !slices.Contains(allowed, id) {
			return false
		}
	}
	return len(items) > 0
}
