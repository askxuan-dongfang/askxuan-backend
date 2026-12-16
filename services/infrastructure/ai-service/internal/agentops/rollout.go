package agentops

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
)

// A stable bucket keeps one account on the same configuration across devices.
type Rollout struct {
	VersionID     int64 `db:"version_id" json:"versionId"`
	StableVersion int64 `db:"stable_version" json:"stableVersion"`
	Percentage    int   `db:"percentage" json:"percentage"`
	Revision      int64 `db:"revision" json:"revision"`
}

func (r Rollout) Select(subject string) int64 {
	if r.Percentage >= 100 {
		return r.VersionID
	}
	if subject != "" && r.Percentage > 0 {
		h := sha256.Sum256([]byte("askxuan-agent-v1:" + subject))
		if int(binary.BigEndian.Uint32(h[:4])%100) < r.Percentage {
			return r.VersionID
		}
	}
	return r.StableVersion
}
func (r *SQLRepository) Rollout(ctx context.Context) (Rollout, error) {
	var v Rollout
	err := r.DB.QueryRowCtx(ctx, &v, `SELECT version_id,stable_version,percentage,revision FROM ai_agent_rollout WHERE id=1`)
	return v, err
}
