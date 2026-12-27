// Code scaffolded by goctl. Safe to edit.

package messagecustomer

import (
	"context"
	"strings"

	"github.com/askxuan/common"
	"github.com/askxuan/message-service/internal/middleware"
	"github.com/askxuan/message-service/internal/svc"
	"github.com/askxuan/message-service/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UnbindDeviceTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUnbindDeviceTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnbindDeviceTokenLogic {
	return &UnbindDeviceTokenLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UnbindDeviceTokenLogic) UnbindDeviceToken(req *types.DeviceTokenUnbindReq) (*types.DeviceTokenResp, error) {
	owner, err := middleware.NotificationOwner(l.ctx)
	if err != nil {
		return nil, err
	}
	token := strings.TrimSpace(req.DeviceToken)
	if token == "" {
		return nil, common.ErrParamMissing
	}
	affected, err := l.svcCtx.DeviceTokenModel.Deactivate(l.ctx, owner.Device, token)
	if err != nil {
		l.Error("解绑设备通知失败")
		return nil, common.ErrSystem
	}
	return &types.DeviceTokenResp{Id: affected, Status: "inactive"}, nil
}
