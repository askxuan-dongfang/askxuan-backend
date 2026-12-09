// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package messageadminannouncement

import (
	"context"

	"github.com/askxuan/common"
	"github.com/askxuan/message-service/internal/model"
	"github.com/askxuan/message-service/internal/svc"
	"github.com/askxuan/message-service/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type AdminAnnouncementStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminAnnouncementStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminAnnouncementStatusLogic {
	return &AdminAnnouncementStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminAnnouncementStatusLogic) AdminAnnouncementStatus(req *types.AnnouncementStatusReq) (resp *types.IdResp, err error) {
	if req.Id <= 0 || (req.Status != model.AnnouncementStatusPublished && req.Status != "offline") {
		return nil, common.ErrParamInvalid
	}
	err = l.svcCtx.DB.TransactCtx(l.ctx, func(ctx context.Context, tx sqlx.Session) error {
		changed, err := model.NewAnnouncementModel(sqlx.NewSqlConnFromSession(tx)).UpdateStatus(ctx, req.Id, req.Status)
		if err != nil || !changed || req.Status != model.AnnouncementStatusPublished {
			return err
		}
		return l.svcCtx.WebPush.QueueAnnouncement(ctx, tx, req.Id)
	})
	if err != nil {
		l.Errorf("更新公告状态失败: %v", err)
		return nil, common.ErrSystem
	}

	return &types.IdResp{Id: req.Id}, nil
}
