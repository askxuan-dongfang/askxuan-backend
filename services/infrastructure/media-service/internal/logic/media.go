package logic

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"github.com/askxuan/common/medialink"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/askxuan/common"
	"github.com/askxuan/media-service/internal/model"
	"github.com/askxuan/media-service/internal/svc"
	"github.com/askxuan/media-service/internal/types"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func accountForKey(key string) string {
	if strings.HasPrefix(strings.TrimPrefix(key, "incoming/"), "shared/") {
		return "admin"
	}
	return "user"
}

func uploadLimit(kind string) int64 {
	switch kind {
	case "image":
		return 8 << 20
	case "audio", "video":
		return 32 << 20
	}
	return 0
}

func supportedMedia(kind, mime string) bool {
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return kind == "image"
	case "video/mp4", "video/webm", "video/quicktime":
		return kind == "video"
	case "audio/mpeg", "audio/wave", "audio/ogg", "audio/mp4":
		return kind == "audio"
	}
	return false
}

func CreateUploadCredential(ctx context.Context, s *svc.ServiceContext, req *types.UploadCredentialReq, kind string) (*types.UploadCredentialResp, error) {
	if req.UserId == "" || req.FileName == "" || !supportedMedia(req.MediaType, req.ContentType) || req.FileSize <= 0 || req.FileSize > uploadLimit(req.MediaType) {
		return nil, common.ErrParam
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, common.ErrSystem
	}
	prefix := "private/"
	if kind == "admin" {
		prefix = "shared/"
	}
	key := "incoming/" + prefix + hex.EncodeToString(nonce[:])
	media, err := s.MediaModel.Insert(ctx, &model.Media{OwnerId: req.UserId, MediaType: req.MediaType, ContentType: req.ContentType, FileName: req.FileName, ObjectName: key, Provider: s.MediaProvider.Name(), FileSize: req.FileSize})
	if err != nil {
		return nil, common.ErrSystem
	}
	link := medialink.URL(medialink.Key(s.Config.Auth.AccessSecret, "PUT"), "PUT", media.Id, kind, media.OwnerId, time.Now())
	return &types.UploadCredentialResp{MediaId: media.Id, UploadUrl: link, ObjectName: key, UploadHeaders: map[string]string{"Content-Type": req.ContentType}, ExpiresIn: int64(medialink.Lifetime.Seconds())}, nil
}

func present(s *svc.ServiceContext, m *model.Media) *types.Media {
	v := toMedia(m)
	if m.Status == "ready" && accountForKey(m.ObjectName) == "user" {
		v.PlaybackUrl = medialink.URL(medialink.Key(s.Config.Auth.AccessSecret, "GET"), "GET", m.Id, "user", m.OwnerId, time.Now())
		v.CoverUrl = ""
	}
	return &v
}

// Release the partial GET before sealing and removing the staging object.
// Otherwise MinIO can wait for this reader until the request deadline.
func inspectUpload(obj io.ReadCloser, size int64, mediaType, contentType string) error {
	var header [512]byte
	defer obj.Close()
	n, err := io.ReadFull(obj, header[:])
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return common.ErrParam
	}
	content := http.DetectContentType(header[:n])
	// ISO base media containers share a signature. Use the registered major brand.
	if n >= 12 && string(header[4:8]) == "ftyp" {
		switch string(header[8:12]) {
		case "M4A ", "M4B ":
			content = "audio/mp4"
		case "qt  ":
			content = "video/quicktime"
		}
	}
	if content != contentType || !supportedMedia(mediaType, content) {
		return common.ErrParam
	}
	if mediaType == "image" {
		cfg, _, e := image.DecodeConfig(io.MultiReader(bytes.NewReader(header[:n]), io.LimitReader(obj, size-int64(n))))
		if e != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width) > 40_000_000/int64(cfg.Height) {
			return common.ErrParam
		}
	}
	return nil
}

func CompleteUpload(ctx context.Context, s *svc.ServiceContext, req *types.UploadCompleteReq, kind string) (*types.Media, error) {
	m, err := s.MediaModel.FindOne(ctx, req.Id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if m.OwnerId != req.UserId || accountForKey(m.ObjectName) != kind {
		return nil, common.ErrForbidden
	}
	if m.Status == "ready" {
		if req.CoverMediaId > 0 && req.CoverMediaId != m.CoverMediaId {
			return nil, common.ErrStatusInvalid
		}
		return present(s, m), nil
	}
	info, err := s.MediaProvider.Stat(ctx, m.ObjectName)
	if err != nil {
		return nil, common.NewBizError(40920, "上传对象尚未完成")
	}
	if info.Size <= 0 || info.Size != m.FileSize || info.Size > uploadLimit(m.MediaType) || info.ETag == "" || info.ContentType != m.ContentType {
		return nil, common.ErrParam
	}
	obj, err := s.MediaProvider.Open(ctx, m.ObjectName, info.ETag)
	if err != nil {
		return nil, common.ErrSystem
	}
	if err := inspectUpload(obj, info.Size, m.MediaType, m.ContentType); err != nil {
		return nil, err
	}
	coverURL := ""
	if req.CoverMediaId > 0 {
		cover, e := s.MediaModel.FindOne(ctx, req.CoverMediaId)
		if e != nil || kind != "admin" || accountForKey(cover.ObjectName) != kind || cover.OwnerId != m.OwnerId || cover.MediaType != "image" || cover.Status != "ready" {
			return nil, common.NewBizError(40921, "视频封面不可用")
		}
		coverURL = cover.PlaybackUrl
	}
	prefix := "private/"
	if kind == "admin" {
		prefix = "shared/"
	}
	// The conditional copy seals the version whose bytes were inspected. A still-valid PUT can only change staging.
	final := prefix + strconv.FormatInt(m.Id, 10) + "/" + info.ETag
	if err = s.MediaProvider.Copy(ctx, m.ObjectName, final, info.ETag); err != nil {
		return nil, common.ErrStatusInvalid
	}
	playback := ""
	if kind == "admin" {
		playback = medialink.SharedURL(s.Config.Auth.AccessSecret, m.Id, final)
	}
	updated, err := s.MediaModel.Complete(ctx, m.Id, req.UserId, final, playback, coverURL, req.CoverMediaId, info.Size, m.ContentType)
	if errors.Is(err, sqlx.ErrNotFound) {
		updated, err = s.MediaModel.FindOne(ctx, m.Id)
		if err == nil && updated.Status != "ready" {
			return nil, common.ErrStatusInvalid
		}
	}
	if err != nil {
		return nil, mapNotFound(err)
	}
	if strings.HasPrefix(m.ObjectName, "incoming/") {
		_ = s.MediaProvider.Remove(ctx, m.ObjectName)
	}
	return present(s, updated), nil
}

func canReadMedia(m *model.Media, requester, kind string) bool {
	return requester != "" && ((kind == accountForKey(m.ObjectName) && requester == m.OwnerId) || (strings.HasPrefix(m.ObjectName, "shared/") && m.Status == "ready" && m.AuditStatus == "approved"))
}
func GetMedia(ctx context.Context, s *svc.ServiceContext, id int64, requester, kind string) (*types.Media, error) {
	m, err := s.MediaModel.FindOne(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if !canReadMedia(m, requester, kind) {
		return nil, common.ErrForbidden
	}
	return present(s, m), nil
}

func TranscodeCallback(ctx context.Context, svcCtx *svc.ServiceContext, req *types.MediaCallbackReq) (*types.EmptyResp, error) {
	if req.MediaId <= 0 || !validTranscodeStatus(req.Status) {
		return nil, common.ErrParam
	}
	media, err := svcCtx.MediaModel.FindOne(ctx, req.MediaId)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if !strings.HasPrefix(media.ObjectName, "shared/") {
		return nil, common.ErrForbidden
	}
	applyTranscodeCallback(media, req)
	if err := svcCtx.MediaModel.UpdateTranscode(ctx, media); err != nil {
		return nil, common.ErrSystem
	}
	return &types.EmptyResp{Success: true}, nil
}

func applyTranscodeCallback(media *model.Media, req *types.MediaCallbackReq) {
	if req.ProviderTaskId != "" {
		media.ProviderTaskId = req.ProviderTaskId
	}
	media.Status = req.Status
	if req.PlaybackUrl != "" {
		media.PlaybackUrl = req.PlaybackUrl
	}
	if req.CoverUrl != "" {
		media.CoverUrl = req.CoverUrl
	}
	if req.Duration > 0 {
		media.Duration = req.Duration
	}
	media.ErrorMessage = req.ErrorMessage
}

func AuditCallback(ctx context.Context, svcCtx *svc.ServiceContext, req *types.AuditCallbackReq) (*types.EmptyResp, error) {
	if req.MediaId <= 0 || (req.AuditStatus != "approved" && req.AuditStatus != "rejected") {
		return nil, common.ErrParam
	}
	if err := svcCtx.MediaModel.UpdateAudit(ctx, req.MediaId, req.AuditStatus, req.Reason); err != nil {
		return nil, common.ErrSystem
	}
	return &types.EmptyResp{Success: true}, nil
}

func validTranscodeStatus(value string) bool {
	return value == "processing" || value == "ready" || value == "failed"
}

func mapNotFound(err error) error {
	if err == sqlx.ErrNotFound {
		return common.NewBizError(40420, "媒体不存在")
	}
	return common.ErrSystem
}

func toMedia(value *model.Media) types.Media {
	return types.Media{
		Id: value.Id, MediaNo: value.MediaNo, OwnerId: value.OwnerId, MediaType: value.MediaType,
		ContentType: value.ContentType, FileName: value.FileName, ObjectName: value.ObjectName,
		Provider: value.Provider, ProviderTaskId: value.ProviderTaskId, Status: value.Status,
		AuditStatus: value.AuditStatus, PlaybackUrl: value.PlaybackUrl, CoverUrl: value.CoverUrl,
		CoverMediaId: value.CoverMediaId, Duration: value.Duration, FileSize: value.FileSize,
		ErrorMessage: value.ErrorMessage, CreateTime: value.CreateTime, UpdateTime: value.UpdateTime,
	}
}
