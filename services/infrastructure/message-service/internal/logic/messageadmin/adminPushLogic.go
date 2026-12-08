// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package messageadmin

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/askxuan/common"
	"github.com/askxuan/message-service/internal/model"
	"github.com/askxuan/message-service/internal/svc"
	"github.com/askxuan/message-service/internal/types"
	"github.com/askxuan/message-service/internal/webnotify"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type AdminPushLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminPushLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminPushLogic {
	return &AdminPushLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminPushLogic) AdminPush(req *types.PushReq) (resp *types.PushResp, err error) {
	if req.PushType == "in_app" {
		title, content := strings.TrimSpace(req.Title), strings.TrimSpace(req.Content)
		if !webnotify.ValidRecipient(req.UserId) || title == "" || content == "" || utf8.RuneCountInString(title) > 128 || utf8.RuneCountInString(content) > 512 {
			return nil, common.ErrParamInvalid
		}
		var id int64
		err := l.svcCtx.DB.TransactCtx(l.ctx, func(ctx context.Context, tx sqlx.Session) error {
			if err := l.svcCtx.InsertMessage(ctx, tx, &model.Message{UserId: req.UserId, Title: title, Content: content, BizType: "system"}); err != nil {
				return err
			}
			var err error
			id, err = model.NewPushLogModel(sqlx.NewSqlConnFromSession(tx)).Insert(ctx, &model.PushLog{
				UserId: req.UserId, PushType: req.PushType, Title: title, Content: content, BizType: "system", Status: "success",
			})
			return err
		})
		if err != nil {
			l.Errorf("保存站内通知失败: %v", err)
			return nil, common.ErrSystem
		}
		return &types.PushResp{PushLogId: id, Status: "success"}, nil
	}

	id, err := l.svcCtx.PushLogModel.Insert(l.ctx, &model.PushLog{
		UserId:   req.UserId,
		PushType: req.PushType,
		Title:    req.Title,
		Content:  req.Content,
		Status:   "pending",
		BizType:  req.BizType,
		BizId:    req.BizId,
	})
	if err != nil {
		l.Errorf("创建推送日志失败: %v", err)
		return nil, common.ErrSystem
	}

	return &types.PushResp{PushLogId: id, Status: "success"}, nil
}
