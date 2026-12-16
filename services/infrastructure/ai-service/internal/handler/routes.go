package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/askxuan/ai-service/internal/logic"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/platformcatalog"
	"github.com/askxuan/ai-service/internal/provider"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/ai-service/internal/types"
	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// RegisterHandlers 注册 ai 服务路由
func RegisterHandlers(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.Use(middleware.CorsFunc)
	customer := (&middleware.AuthConfig{Secret: svcCtx.Config.Auth.AccessSecret}).CustomerFunc
	server.Use(func(next http.HandlerFunc) http.HandlerFunc {
		verified := customer(func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set("X-User-Type", "user")
			r.Header.Set("X-User-Id", strconv.FormatInt(middleware.UserIDFromCtx(r.Context()), 10))
			next(w, r)
		})
		return func(w http.ResponseWriter, r *http.Request) {
			for _, prefix := range []string{"/api/v1/ai/garden", "/api/v1/ai/usage", "/api/v1/ai/sessions", "/api/v1/ai/reports", "/api/v1/ai/floor-plan", "/api/v1/ai/charts", "/api/v1/ai/memory"} {
				if r.URL.Path == prefix || strings.HasPrefix(r.URL.Path, prefix+"/") {
					verified(w, r)
					return
				}
			}
			next(w, r)
		}
	})
	registerQuota(server, svcCtx)
	registerReports(server, svcCtx)
	registerCharts(server, svcCtx)
	registerReportPrices(server, svcCtx)
	registerExperiences(server, svcCtx)
	registerProviderSettings(server, svcCtx)
	registerAgentOperations(server, svcCtx)
	registerReferences(server, svcCtx)
	registerWeKnora(server, svcCtx)
	registerFloorPlan(server, svcCtx)
	registerCatalogTranslation(server, svcCtx)

	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/ai/capabilities", Handler: capabilitiesHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/ai/platform-capabilities", Handler: platformCapabilitiesHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/ai/garden/reply", Handler: gardenReplyHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/ai/models", Handler: modelListHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/ai/skills", Handler: skillListHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/ai/sessions", Handler: sessionCreateHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/ai/sessions", Handler: sessionListHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/ai/sessions/:id", Handler: sessionDetailHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/ai/sessions/:id/messages", Handler: messageListHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/ai/sessions/:id/messages", Handler: messageSendHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/ai/sessions/:id/messages/:messageId/retry", Handler: messageRetryHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/ai/sessions/:id/messages/:messageId/cancel", Handler: messageCancelHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/ai/sessions/:id/messages/:messageId/stream", Handler: messageStreamHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/ai/sessions/:id/messages/:messageId/trace", Handler: messageTraceHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/ai/usage", Handler: usageSummaryHandler(svcCtx)},
		{Method: http.MethodDelete, Path: "/api/v1/ai/sessions/:id", Handler: sessionDeleteHandler(svcCtx)},
	})
}

func modelListHandler(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := resolveUserID(r, ""); err != nil {
			common.JsonError(w, err)
			return
		}
		runtime := s.Runtime()
		var models provider.ModelList
		var err error
		if r.Header.Get("X-User-Type") == "user" {
			models, err = runtime.Models.CustomerList(r.Context(), runtime.CustomerModelIDs)
		} else {
			models, err = runtime.Models.List(r.Context())
		}
		if err != nil {
			common.JsonError(w, common.NewBizError(50301, "模型列表暂未加载，请稍后重试"))
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		respond(w, models, nil)
	}
}

func skillListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SkillListReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		runtime := *svcCtx
		runtime.AgentSubject = r.Header.Get("X-User-Id")
		resp, err := logic.NewSkillListLogic(r.Context(), &runtime).SkillList(&req)
		respond(w, resp, err)
	}
}

func sessionCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SessionCreateReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		if userId, err := resolveUserID(r, req.UserId); err != nil {
			common.JsonError(w, err)
			return
		} else {
			req.UserId = userId
		}
		resp, err := logic.NewSessionCreateLogic(r.Context(), svcCtx).Create(&req)
		respond(w, resp, err)
	}
}

func sessionListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SessionListReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		if userId, err := resolveUserID(r, req.UserId); err != nil {
			common.JsonError(w, err)
			return
		} else {
			req.UserId = userId
		}
		resp, err := logic.NewSessionListLogic(r.Context(), svcCtx).List(&req)
		respond(w, resp, err)
	}
}

func sessionDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SessionDetailReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		if userId, err := resolveUserID(r, req.UserId); err != nil {
			common.JsonError(w, err)
			return
		} else {
			req.UserId = userId
		}
		resp, err := logic.NewSessionDetailLogic(r.Context(), svcCtx).Detail(&req)
		respond(w, resp, err)
	}
}

func messageListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MessageListReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		if userId, err := resolveUserID(r, req.UserId); err != nil {
			common.JsonError(w, err)
			return
		} else {
			req.UserId = userId
		}
		resp, err := logic.NewMessageListLogic(r.Context(), svcCtx).List(&req)
		respond(w, resp, err)
	}
}

func messageSendHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MessageSendReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		if userId, err := resolveUserID(r, req.UserId); err != nil {
			common.JsonError(w, err)
			return
		} else {
			req.UserId = userId
		}
		resp, err := logic.NewMessageSendLogic(r.Context(), svcCtx).Send(&req)
		respond(w, resp, err)
	}
}

func sessionDeleteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SessionDeleteReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		if userId, err := resolveUserID(r, req.UserId); err != nil {
			common.JsonError(w, err)
			return
		} else {
			req.UserId = userId
		}
		resp, err := logic.NewSessionDeleteLogic(r.Context(), svcCtx).Delete(&req)
		respond(w, resp, err)
	}
}

func messageRetryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MessageRetryReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		if userId, err := resolveUserID(r, req.UserId); err != nil {
			common.JsonError(w, err)
			return
		} else {
			req.UserId = userId
		}
		resp, err := logic.NewMessageRetryLogic(r.Context(), svcCtx).Retry(&req)
		respond(w, resp, err)
	}
}

func usageSummaryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var req types.UsageSummaryReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		userID, err := resolveUserID(r, req.UserId)
		if err != nil {
			common.JsonError(w, err)
			return
		}
		req.UserId = userID
		resp, err := logic.NewUsageSummaryLogic(r.Context(), svcCtx).Summary(&req)
		respond(w, resp, err)
	}
}

func messageTraceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MessageTraceReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		userID, err := resolveUserID(r, req.UserId)
		if err != nil {
			common.JsonError(w, err)
			return
		}
		req.UserId = userID
		resp, err := logic.NewMessageTraceLogic(r.Context(), svcCtx).Trace(&req)
		respond(w, resp, err)
	}
}

func messageStreamHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MessageStreamReq
		if err := httpx.Parse(r, &req); err != nil || req.Id == 0 || req.MessageId == 0 {
			common.JsonError(w, common.ErrParam)
			return
		}
		userID, err := resolveUserID(r, req.UserId)
		if err != nil {
			common.JsonError(w, err)
			return
		}
		flusher, ok := w.(http.Flusher)
		if !ok {
			common.JsonError(w, common.ErrSystem)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		lastContent, lastStage := "", ""
		ticker := time.NewTicker(180 * time.Millisecond)
		defer ticker.Stop()
		timeout := time.NewTimer(70 * time.Second)
		defer timeout.Stop()
		for {
			message, err := svcCtx.ConversationModel.FindMessageForUser(r.Context(), req.Id, req.MessageId, userID)
			if err != nil {
				writeSSE(w, flusher, "error", map[string]interface{}{"message": "消息不存在或无权访问"})
				return
			}
			if message.Content != lastContent {
				delta := message.Content
				if len(message.Content) >= len(lastContent) && message.Content[:len(lastContent)] == lastContent {
					delta = message.Content[len(lastContent):]
				}
				writeSSE(w, flusher, "delta", map[string]interface{}{"messageId": message.Id, "content": delta, "snapshot": message.Content})
				lastContent = message.Content
			}
			if message.Stage != "" && message.Stage != lastStage {
				writeSSE(w, flusher, "stage", map[string]interface{}{"messageId": message.Id, "runId": message.RunId, "stage": message.Stage})
				lastStage = message.Stage
			}
			switch message.Status {
			case "completed":
				payload := map[string]interface{}{
					"messageId": message.Id, "content": message.Content, "status": message.Status,
					"promptTokens": message.PromptTokens, "completionTokens": message.CompletionTokens,
					"provider": message.Provider, "model": message.Model, "costMicros": message.CostMicros, "runId": message.RunId, "stage": message.Stage,
				}
				if message.Role == model.RoleAssistant {
					if agent := types.AssistantAgentState(message.InputJSON); agent != nil {
						payload["agent"] = agent
					}
				}
				writeSSE(w, flusher, "done", payload)
				return
			case "failed":
				writeSSE(w, flusher, "error", map[string]interface{}{"messageId": message.Id, "message": message.ErrorMessage, "retryable": true})
				return
			}
			select {
			case <-r.Context().Done():
				return
			case <-timeout.C:
				writeSSE(w, flusher, "timeout", map[string]interface{}{"messageId": message.Id, "status": message.Status})
				return
			case <-ticker.C:
			}
		}
	}
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, event string, payload interface{}) {
	data, _ := json.Marshal(payload)
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
	flusher.Flush()
}

func resolveUserID(r *http.Request, requested string) (string, error) {
	// Customer-owned AI data must not collide with administrator/master numeric IDs.
	for _, base := range []string{"/api/v1/ai/garden", "/api/v1/ai/usage", "/api/v1/ai/sessions", "/api/v1/ai/reports", "/api/v1/ai/memory", "/api/v1/ai/platform-capabilities"} {
		if (r.URL.Path == base || strings.HasPrefix(r.URL.Path, base+"/")) && r.Header.Get("X-User-Type") != "user" {
			return "", common.ErrRoleForbidden
		}
	}
	trusted := r.Header.Get("X-User-Id")
	if trusted == "" {
		return "", common.ErrForbidden
	}
	if requested != "" && requested != trusted {
		return "", common.ErrForbidden
	}
	return trusted, nil
}

func respond(w http.ResponseWriter, resp interface{}, err error) {
	if err != nil {
		common.JsonError(w, err)
	} else {
		common.Ok(w, resp)
	}
}

func messageCancelHandler(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MessageRetryReq
		if err := httpx.Parse(r, &req); err != nil {
			common.JsonError(w, common.ErrParam)
			return
		}
		user, err := resolveUserID(r, req.UserId)
		if err != nil {
			common.JsonError(w, err)
			return
		}
		msg, err := s.ConversationModel.FindMessageForUser(r.Context(), req.Id, req.MessageId, user)
		if err != nil {
			common.JsonError(w, common.ErrSessionNotFound)
			return
		}
		if msg.Role != "assistant" {
			common.JsonError(w, common.ErrParam)
			return
		}
		stopped := logic.CancelMessage(req.MessageId)
		respond(w, map[string]any{"accepted": stopped}, nil)
	}
}

func capabilitiesHandler(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		user, e := resolveUserID(r, "")
		if e != nil {
			common.JsonError(w, e)
			return
		}
		runtime, e := s.Runtime().AskRuntimeFor(r.Context(), user)
		if e != nil {
			common.JsonError(w, common.NewBizError(50301, "智能体配置暂不可用"))
			return
		}
		available := runtime.AIConfig.HarnessEnabled && runtime.WebSearchEnabled && runtime.AIConfig.WebSearch.Ready()
		respond(w, map[string]any{"webSearchAvailable": available}, nil)
	}
}

func platformCapabilitiesHandler(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		user, err := resolveUserID(r, "")
		if err != nil {
			common.JsonError(w, err)
			return
		}
		runtime, err := s.Runtime().AskRuntimeFor(r.Context(), user)
		if err != nil {
			common.JsonError(w, common.NewBizError(50301, "智能体配置暂不可用"))
			return
		}
		list := []platformcatalog.Capability{}
		if runtime.AIConfig.HarnessEnabled && runtime.PlatformCatalog != nil {
			list = platformcatalog.EnabledCapabilities(runtime.PublishedAgent.PlatformPolicy())
		}
		respond(w, types.AIPlatformCapabilitiesResp{Version: runtime.AgentVersion, List: list}, nil)
	}
}
