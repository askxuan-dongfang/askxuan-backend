package logic

import (
	"context"
	"github.com/askxuan/common"
	"github.com/askxuan/common/middleware"
	"github.com/askxuan/payment-service/internal/balance"
	"github.com/askxuan/payment-service/internal/cashier"
	"github.com/askxuan/payment-service/internal/svc"
	"github.com/askxuan/payment-service/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
)

type PaymentCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPaymentCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PaymentCreateLogic {
	return &PaymentCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// Create 创建支付单
func (l *PaymentCreateLogic) Create(req *types.PaymentCreateReq) (*types.PaymentCreateResp, error) {
	uid := middleware.UserIDFromCtx(l.ctx)
	if uid <= 0 {
		return nil, common.ErrUnauthorized
	}
	cents, err := balance.Cents(req.Amount)
	if err != nil {
		return nil, err
	}
	result, err := l.svcCtx.Cashier.Checkout(l.ctx, strconv.FormatInt(uid, 10), cashier.OrderRequest{
		OrderType: req.OrderType, OrderNo: req.OrderNo, ExpectedCents: cents, Channel: req.Channel,
	})
	if err != nil {
		return nil, err
	}
	return &types.PaymentCreateResp{Id: result.Id, PaymentNo: result.PaymentNo, PayUrl: result.PayURL, Status: result.Status}, nil
}
