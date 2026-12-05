package agentops

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/platformcatalog"
	"github.com/askxuan/ai-service/internal/settings"
)

func TestPlatformPolicyFreezePreservesLegacyInheritanceAndExplicitEmpty(t *testing.T) {
	skills := catalog().items
	draft := Default(skills)
	legacy := `{"config":{"name":"旧版问事"},"skills":[{"code":"general","status":"enabled"}]}`
	old, err := Decode(legacy)
	if err != nil || old.Config.PlatformCapabilities != nil || len(platformcatalog.EnabledCapabilities(old.Config.PlatformCapabilities)) != 7 {
		t.Fatalf("unreadable inherited policy: %+v %v", old.Config, err)
	}
	if got, err := Freeze(draft, skills); err != nil || got.Config.PlatformCapabilities != nil {
		t.Fatalf("ordinary saves materialized the inherited policy: %+v %v", got.Config, err)
	}
	draft.PlatformCapabilities = []platformcatalog.CapabilityPolicy{}
	frozen, err := Freeze(draft, skills)
	if err != nil || frozen.Config.PlatformCapabilities == nil || len(frozen.Config.PlatformCapabilities) != 0 {
		t.Fatalf("explicit empty policy was lost: %+v %v", frozen.Config, err)
	}
	raw, _ := json.Marshal(frozen)
	if !strings.Contains(string(raw), `"platformCapabilities":[]`) {
		t.Fatalf("explicit empty policy didn't survive storage: %s", raw)
	}
	loaded, err := Decode(string(raw))
	if err != nil || loaded.Config.PlatformCapabilities == nil || len(platformcatalog.EnabledCapabilities(loaded.Config.PlatformCapabilities)) != 0 {
		t.Fatalf("decoded empty policy enabled inherited capabilities: %+v %v", loaded.Config, err)
	}
}

func TestPlatformPolicyValidationRejectsUnknownAndNormalizesGuidance(t *testing.T) {
	skills := catalog().items
	draft := Default(skills)
	for _, policies := range [][]platformcatalog.CapabilityPolicy{
		{{Code: "diy", Enabled: true}},
		{{Code: "temple_service"}, {Code: "temple_service", Enabled: true}},
		{{Code: "temple_service", Guidance: strings.Repeat("字", 241)}},
	} {
		draft.PlatformCapabilities = policies
		if _, err := Freeze(draft, skills); err == nil {
			t.Fatalf("invalid registry policy was accepted: %+v", policies)
		}
	}
	draft.PlatformCapabilities = []platformcatalog.CapabilityPolicy{
		{Code: "topic", Enabled: false},
		{Code: "temple_service", Enabled: true, Guidance: "  " + strings.Repeat("字", 240) + "\n"},
	}
	frozen, err := Freeze(draft, skills)
	if err != nil || len(frozen.Config.PlatformCapabilities) != 2 || frozen.Config.PlatformCapabilities[0].Code != "temple_service" || frozen.Config.PlatformCapabilities[0].Guidance != strings.Repeat("字", 240) {
		t.Fatalf("unexpected normalized policy: %+v %v", frozen.Config.PlatformCapabilities, err)
	}
	raw, _ := json.Marshal(frozen)
	invalid := strings.Replace(string(raw), `"code":"temple_service"`, `"code":"fabricated"`, 1)
	if _, err := Decode(invalid); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("invalid persisted policy should fail closed: %v", err)
	}
}

type platformCapabilityWorkspace struct {
	capabilityRepo
	active string
}

func (r platformCapabilityWorkspace) State(context.Context) (State, error) {
	return State{Revision: 1, Draft: r.draft, ActiveVersion: 2}, nil
}

func (r platformCapabilityWorkspace) Version(_ context.Context, version int64) (Version, error) {
	return Version{ID: version, Definition: r.active}, nil
}

func TestPlatformWorkspaceSeparatesDraftPolicyFromPublishedSnapshot(t *testing.T) {
	skills := catalog()
	draft, active := Default(skills.items), Default(skills.items)
	draft.PlatformCapabilities = []platformcatalog.CapabilityPolicy{{Code: "temple_service", Enabled: true}}
	active.PlatformCapabilities = []platformcatalog.CapabilityPolicy{{Code: "product", Enabled: true}}
	encode := func(config Config) string {
		payload, err := json.Marshal(Frozen{Config: config, Skills: []model.AISkill{*skills.items[0]}})
		if err != nil {
			t.Fatal(err)
		}
		return string(payload)
	}
	repo := platformCapabilityWorkspace{capabilityRepo: capabilityRepo{draft: encode(draft)}, active: encode(active)}
	m := New(repo, skills, func() (*settings.Snapshot, int64) { return nil, 1 }, nil, true)
	got, err := m.Workspace(context.Background())
	if err != nil || len(got.PlatformCatalog) != 7 || got.Active == nil || got.Draft.PlatformCapabilities[0].Code != "temple_service" || got.Active.PlatformCapabilities[0].Code != "product" {
		t.Fatalf("workspace mixed up draft and published platforms: %+v %v", got, err)
	}
}
