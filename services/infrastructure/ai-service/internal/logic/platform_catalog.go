package logic

import (
	"context"

	"github.com/askxuan/ai-service/internal/agentops"
	"github.com/askxuan/ai-service/internal/platformcatalog"
	"github.com/askxuan/ai-service/internal/settings"
	"github.com/askxuan/ai-service/internal/svc"
)

// WirePlatformCatalog lets the admin workbench use its frozen draft when resolving report products.
func WirePlatformCatalog(s *svc.ServiceContext) {
	if s.PlatformCatalog == nil || s.AgentOps == nil {
		return
	}
	s.AgentOps.PlatformCatalog = func(ctx context.Context, frozen agentops.Frozen, snapshot *settings.Snapshot, query platformcatalog.Constraints) (platformcatalog.Result, error) {
		if query.Kind != "topic" {
			return s.PlatformCatalog.Lookup(ctx, query, nil)
		}
		draft := *s
		draft.SkillModel = &agentops.SkillView{Frozen: frozen}
		draft.PublishedAgent = &frozen.Config
		draft.AIConfig, draft.Provider, draft.Models = snapshot.Config, snapshot.Provider, snapshot.Models
		draft.CustomerModelIDs = snapshot.CustomerModelIDs
		return platformLookup(&draft)(ctx, query)
	}
}

func platformLookup(s *svc.ServiceContext) platformcatalog.LookupFunc {
	if s.PlatformCatalog == nil {
		return nil
	}
	return func(ctx context.Context, query platformcatalog.Constraints) (platformcatalog.Result, error) {
		return s.PlatformCatalog.Lookup(ctx, query, func(ctx context.Context) ([]platformcatalog.Topic, error) {
			products, err := ReportProducts(ctx, s)
			if err != nil {
				return nil, err
			}
			topics := make([]platformcatalog.Topic, 0, len(products))
			for _, item := range products {
				topics = append(topics, platformcatalog.Topic{Code: item.Code, Title: item.Title, Ready: item.Ready, PriceCents: item.PriceCents})
			}
			return topics, nil
		})
	}
}
