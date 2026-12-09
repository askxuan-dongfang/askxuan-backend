// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package messageadminannouncement

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/askxuan/common"
	"github.com/askxuan/message-service/internal/model"
	"github.com/askxuan/message-service/internal/svc"
	"github.com/askxuan/message-service/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type AdminAnnouncementCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminAnnouncementCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminAnnouncementCreateLogic {
	return &AdminAnnouncementCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminAnnouncementCreateLogic) AdminAnnouncementCreate(req *types.AnnouncementCreateReq) (resp *types.IdResp, err error) {
	title, content := strings.TrimSpace(req.Title), strings.TrimSpace(req.Content)
	if title == "" || content == "" || utf8.RuneCountInString(title) > 128 || len(content) > 65535 {
		return nil, common.ErrParamInvalid
	}
	switch req.TargetAudience {
	case "all", "customer", "master", "temple_admin":
	default:
		return nil, common.ErrParamInvalid
	}
	var id int64
	err = l.svcCtx.DB.TransactCtx(l.ctx, func(ctx context.Context, tx sqlx.Session) error {
		var err error
		id, err = model.NewAnnouncementModel(sqlx.NewSqlConnFromSession(tx)).Insert(ctx, &model.SystemAnnouncement{
			Title: title, Content: content, Type: req.Type, TargetAudience: req.TargetAudience, Status: model.AnnouncementStatusPublished,
		})
		if err != nil {
			return err
		}
		return l.svcCtx.WebPush.QueueAnnouncement(ctx, tx, id)
	})
	if err != nil {
		l.Errorf("创建公告失败: %v", err)
		return nil, common.ErrSystem
	}

	return &types.IdResp{Id: id}, nil
}
