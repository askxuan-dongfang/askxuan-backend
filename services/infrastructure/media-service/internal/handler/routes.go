package handler

import (
	"crypto/subtle"
	"github.com/askxuan/common/medialink"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"
	"github.com/askxuan/media-service/internal/logic"
	"github.com/askxuan/media-service/internal/svc"
	"github.com/askxuan/media-service/internal/types"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func RegisterHandlers(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.Use(middleware.CorsFunc)
	auth := &middleware.AuthConfig{Secret: svcCtx.Config.Auth.AccessSecret}
	server.AddRoutes(rest.WithMiddleware(auth.AuthFunc, []rest.Route{
		{Method: http.MethodPost, Path: "/api/v1/media/uploads/credentials", Handler: uploadCredentialHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/media/:id/complete", Handler: uploadCompleteHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/media/:id", Handler: mediaDetailHandler(svcCtx)},
	}...))
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/media/transfer/:id", Handler: transfer(svcCtx, false)},
		{Method: http.MethodPut, Path: "/api/v1/media/transfer/:id", Handler: transfer(svcCtx, false)},
		{Method: http.MethodGet, Path: "/api/v1/media/shared/:id/:proof", Handler: transfer(svcCtx, true)},
		{Method: http.MethodPost, Path: "/api/v1/media/callback/transcode", Handler: transcodeCallbackHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/media/callback/audit", Handler: auditCallbackHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/live/capabilities", Handler: liveCapabilitiesHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/live/rooms", Handler: liveRoomCreateHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/live/rooms", Handler: liveRoomListHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/api/v1/live/rooms/:id", Handler: liveRoomDetailHandler(svcCtx)},
		{Method: http.MethodPut, Path: "/api/v1/live/rooms/:id/openim", Handler: liveBindOpenIMHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/live/rooms/:id/start", Handler: liveStartHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/live/rooms/:id/close", Handler: liveCloseHandler(svcCtx)},
	})
}

func signedMediaOwner(r *http.Request, requested string) (string, string, error) {
	claims := middleware.AdminClaimsFromCtx(r.Context())
	if claims == nil || claims.UserId <= 0 || !(claims.UserType == "admin" || (claims.UserType == "user" && claims.HasRole("customer"))) {
		return "", "", common.ErrForbidden
	}
	id := strconv.FormatInt(claims.UserId, 10)
	if requested != "" && requested != id {
		return "", "", common.ErrForbidden
	}
	return id, claims.UserType, nil
}

func transferURL(r *http.Request, path string) string {
	if !strings.HasPrefix(path, "/api/v1/media/") {
		return path
	}
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme != "http" && scheme != "https" {
		scheme = "https"
		if r.TLS == nil && (strings.HasPrefix(r.Host, "localhost:") || strings.HasPrefix(r.Host, "127.0.0.1:")) {
			scheme = "http"
		}
	}
	return (&url.URL{Scheme: scheme, Host: r.Host}).String() + path
}

func transfer(s *svc.ServiceContext, shared bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		var req types.MediaDetailReq
		if httpx.ParsePath(r, &req) != nil || req.Id < 1 {
			http.NotFound(w, r)
			return
		}
		ctx := r.Context()
		m, err := s.MediaModel.FindOne(ctx, req.Id)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		kind := "user"
		if strings.HasPrefix(strings.TrimPrefix(m.ObjectName, "incoming/"), "shared/") {
			kind = "admin"
		}
		if shared {
			if !strings.HasPrefix(m.ObjectName, "shared/") || m.Status != "ready" || subtle.ConstantTimeCompare([]byte(r.URL.Path), []byte(medialink.SharedURL(s.Config.Auth.AccessSecret, m.Id, m.ObjectName))) != 1 {
				http.NotFound(w, r)
				return
			}
		} else if !medialink.Valid(medialink.Key(s.Config.Auth.AccessSecret, r.Method), r.Method, m.Id, kind, m.OwnerId, r.URL.Query(), time.Now()) {
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodPut {
			if m.Status != "uploading" || !strings.HasPrefix(m.ObjectName, "incoming/") || r.Header.Get("Content-Type") != m.ContentType || m.FileSize <= 0 || m.FileSize > 32<<20 || r.ContentLength != m.FileSize {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if err = s.MediaProvider.Put(ctx, m.ObjectName, http.MaxBytesReader(w, r.Body, m.FileSize), m.FileSize, m.ContentType); err != nil {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if m.Status != "ready" || strings.HasPrefix(m.ObjectName, "incoming/") {
			http.NotFound(w, r)
			return
		}
		obj, err := s.MediaProvider.Open(ctx, m.ObjectName, "")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer obj.Close()
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		w.Header().Set("Content-Type", m.ContentType)
		http.ServeContent(w, r, m.FileName, time.Time{}, obj)
	}
}
func uploadCredentialHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UploadCredentialReq
		if !parse(w, r, &req) {
			return
		}
		owner, kind, err := signedMediaOwner(r, req.UserId)
		if err != nil {
			common.JsonError(w, err)
			return
		}
		req.UserId = owner
		resp, err := logic.CreateUploadCredential(r.Context(), svcCtx, &req, kind)
		if err == nil {
			resp.UploadUrl = transferURL(r, resp.UploadUrl)
		}
		w.Header().Set("Cache-Control", "private, no-store")
		respond(w, resp, err)
	}
}

func uploadCompleteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UploadCompleteReq
		if !parse(w, r, &req) {
			return
		}
		owner, kind, err := signedMediaOwner(r, req.UserId)
		if err != nil {
			common.JsonError(w, err)
			return
		}
		req.UserId = owner
		resp, err := logic.CompleteUpload(r.Context(), svcCtx, &req, kind)
		if err == nil {
			resp.PlaybackUrl = transferURL(r, resp.PlaybackUrl)
		}
		w.Header().Set("Cache-Control", "private, no-store")
		respond(w, resp, err)
	}
}

func mediaDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MediaDetailReq
		if !parse(w, r, &req) {
			return
		}
		owner, kind, err := signedMediaOwner(r, "")
		if err != nil {
			respond(w, nil, err)
			return
		}
		resp, err := logic.GetMedia(r.Context(), svcCtx, req.Id, owner, kind)
		if err == nil {
			resp.PlaybackUrl = transferURL(r, resp.PlaybackUrl)
		}
		w.Header().Set("Cache-Control", "private, no-store")
		respond(w, resp, err)
	}
}

func transcodeCallbackHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !validCallbackToken(r, svcCtx.CallbackToken) {
			common.JsonError(w, common.ErrForbidden)
			return
		}
		var req types.MediaCallbackReq
		if !parse(w, r, &req) {
			return
		}
		resp, err := logic.TranscodeCallback(r.Context(), svcCtx, &req)
		respond(w, resp, err)
	}
}

func auditCallbackHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !validCallbackToken(r, svcCtx.CallbackToken) {
			common.JsonError(w, common.ErrForbidden)
			return
		}
		var req types.AuditCallbackReq
		if !parse(w, r, &req) {
			return
		}
		resp, err := logic.AuditCallback(r.Context(), svcCtx, &req)
		respond(w, resp, err)
	}
}

func liveCapabilitiesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { common.Ok(w, logic.LiveCapabilities(svcCtx)) }
}

func liveRoomCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LiveRoomCreateReq
		if !parse(w, r, &req) {
			return
		}
		owner, master, err := resolveMaster(r, req.OwnerId, req.MasterId)
		if err != nil {
			common.JsonError(w, err)
			return
		}
		req.OwnerId, req.MasterId = owner, master
		resp, err := logic.CreateLiveRoom(r.Context(), svcCtx, &req)
		respond(w, resp, err)
	}
}

func liveRoomListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LiveRoomListReq
		if !parse(w, r, &req) {
			return
		}
		resp, err := logic.ListLiveRooms(r.Context(), svcCtx, &req)
		respond(w, resp, err)
	}
}

func liveRoomDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LiveRoomDetailReq
		if !parse(w, r, &req) {
			return
		}
		resp, err := logic.GetLiveRoom(r.Context(), svcCtx, req.Id, r.Header.Get("X-User-Id"))
		respond(w, resp, err)
	}
}

func liveBindOpenIMHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LiveBindOpenIMReq
		if !parse(w, r, &req) {
			return
		}
		owner, err := resolveOwner(r, req.OwnerId)
		if err != nil {
			common.JsonError(w, err)
			return
		}
		req.OwnerId = owner
		resp, err := logic.BindLiveOpenIM(r.Context(), svcCtx, &req)
		respond(w, resp, err)
	}
}

func liveStartHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return liveActionHandler(svcCtx, true)
}
func liveCloseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return liveActionHandler(svcCtx, false)
}

func liveActionHandler(svcCtx *svc.ServiceContext, start bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LiveRoomActionReq
		if !parse(w, r, &req) {
			return
		}
		owner, err := resolveOwner(r, req.OwnerId)
		if err != nil {
			common.JsonError(w, err)
			return
		}
		req.OwnerId = owner
		if start {
			resp, err := logic.StartLiveRoom(r.Context(), svcCtx, &req)
			respond(w, resp, err)
			return
		}
		resp, err := logic.CloseLiveRoom(r.Context(), svcCtx, &req)
		respond(w, resp, err)
	}
}

func resolveOwner(r *http.Request, requested string) (string, error) {
	trusted := r.Header.Get("X-User-Id")
	if trusted != "" {
		if requested != "" && requested != trusted {
			return "", common.ErrForbidden
		}
		return trusted, nil
	}
	if requested == "" {
		return "", common.ErrForbidden
	}
	return requested, nil
}

func resolveMaster(r *http.Request, requestedOwner, requestedMaster string) (string, string, error) {
	owner, err := resolveOwner(r, requestedOwner)
	if err != nil {
		return "", "", err
	}
	trustedMaster := r.Header.Get("X-Master-Id")
	if r.Header.Get("X-User-Id") != "" {
		if trustedMaster == "" || (requestedMaster != "" && requestedMaster != trustedMaster) {
			return "", "", common.ErrRoleForbidden
		}
		return owner, trustedMaster, nil
	}
	if requestedMaster == "" {
		return "", "", common.ErrRoleForbidden
	}
	return owner, requestedMaster, nil
}

func validCallbackToken(r *http.Request, expected string) bool {
	actual := r.Header.Get("X-Media-Callback-Token")
	return len(expected) >= 32 && len(actual) == len(expected) && subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) == 1
}

func parse(w http.ResponseWriter, r *http.Request, req interface{}) bool {
	if err := httpx.Parse(r, req); err != nil {
		common.JsonError(w, common.ErrParam)
		return false
	}
	return true
}

func respond(w http.ResponseWriter, resp interface{}, err error) {
	if err != nil {
		common.JsonError(w, err)
		return
	}
	common.Ok(w, resp)
}
