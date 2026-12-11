package logic

import (
	"context"
	"encoding/json"

	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/ai-service/internal/types"
	"github.com/askxuan/common"
)

func selectChatModel(ctx context.Context, s *svc.ServiceContext, sessionID int64, id string, images bool, customer bool) (string, error) {
	if sessionID > 0 {
		history, err := s.ConversationModel.ListAllMessages(ctx, sessionID)
		if err != nil {
			return "", common.ErrSystem
		}
		completed := make([]*model.AIMessage, 0, len(history))
		for _, m := range history {
			if m.Status == model.MessageStatusCompleted {
				completed = append(completed, m)
			}
		}
		if max := s.AIConfig.MaxHistoryMessages; max > 0 && len(completed) > max {
			completed = completed[len(completed)-max:]
		}
		for _, m := range completed {
			if m.Role != model.RoleUser {
				continue
			}
			var attachments []types.AIImageAttachment
			if json.Unmarshal([]byte(m.AttachmentsJSON), &attachments) == nil && len(attachments) > 0 {
				images = true
			}
		}
	}
	catalog := s.Models
	if customer {
		// Customers use the assigned model or the text/image defaults in the configured pool.
		id = ""
	}
	if catalog == nil {
		catalog = provider.NewCatalog(s.Provider)
	}
	var selected string
	var err error
	if id == "" && !images && s.AgentDefaultModel != "" && (!customer || len(s.CustomerModelIDs) == 0) {
		selected, err = catalog.Select(ctx, s.AgentDefaultModel, false)
	} else if customer {
		selected, err = catalog.SelectForCustomer(ctx, s.CustomerModelIDs, id, images)
	} else {
		selected, err = catalog.Select(ctx, id, images)
	}
	if err != nil {
		return "", common.NewBizError(40001, err.Error())
	}
	return selected, nil
}
