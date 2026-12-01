package logic

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"github.com/askxuan/common"
	"github.com/askxuan/diy-service/internal/model"
	"github.com/askxuan/diy-service/internal/svc"
	"github.com/askxuan/diy-service/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// DiyOrderCreateLogic 创建DIY订单
type DiyOrderCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

type DiyOrderAvailabilityLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDiyOrderAvailabilityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DiyOrderAvailabilityLogic {
	return &DiyOrderAvailabilityLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DiyOrderAvailabilityLogic) Check(req *types.DiyOrderAvailabilityReq) (*types.DiyOrderAvailabilityResp, error) {
	items := req.Items
	if len(items) == 0 {
		if req.DesignId <= 0 {
			return nil, common.ErrParam
		}
		design, err := l.svcCtx.DiyDesignModel.FindOne(l.ctx, req.DesignId)
		if err != nil {
			if errors.Is(err, sqlx.ErrNotFound) {
				return nil, ErrDesignNotFound
			}
			return nil, common.ErrSystem
		}
		if design.UserId != studioUser(l.ctx) {
			published, _, e := model.PublishedDesign(l.ctx, l.svcCtx.DB, design)
			if e != nil {
				return nil, ErrDesignNotFound
			}
			design = published
		}
		items, err = parseDesignOrderItems(design.DesignData)
		if err != nil || len(items) == 0 {
			return nil, common.ErrParam
		}
	}
	inputs := toPricedInputs(items)
	key, err := json.Marshal(inputs)
	if err != nil {
		return nil, common.ErrParam
	}
	availability, err := l.svcCtx.PriceReads.Do(l.ctx, string(key), func(ctx context.Context) (*model.PricedOrderAvailability, error) {
		return model.CheckPricedOrderItems(ctx, l.svcCtx.DB, inputs)
	})
	if err != nil {
		return nil, mapPricingError(err)
	}
	resp := &types.DiyOrderAvailabilityResp{
		Orderable: availability.Orderable, MaterialFee: availability.MaterialFee,
		OriginalMaterialFee: availability.OriginalMaterialFee, PriceChanged: availability.PriceChanged,
		Issues: make([]types.DiyOrderAvailabilityIssue, 0, len(availability.Issues)),
	}
	for _, issue := range availability.Issues {
		resp.Issues = append(resp.Issues, types.DiyOrderAvailabilityIssue{
			MaterialId: issue.MaterialId, MaterialName: issue.MaterialName, Spec: issue.Spec,
			Quantity: issue.Quantity, Reason: issue.Reason, Message: availabilityIssueMessage(issue),
		})
	}
	return resp, nil
}

func NewDiyOrderCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DiyOrderCreateLogic {
	return &DiyOrderCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DiyOrderCreateLogic) Create(req *types.DiyOrderCreateReq) (*types.DiyOrderCreateResp, error) {
	if len(req.Items) == 0 {
		return nil, common.ErrParam
	}
	return checkout(l.ctx, l.svcCtx, req, "custom")
}

// DiyDesignOrderCreateLogic 从设计广场作品直接创建DIY订单
type DiyDesignOrderCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDiyDesignOrderCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DiyDesignOrderCreateLogic {
	return &DiyDesignOrderCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DiyDesignOrderCreateLogic) Create(req *types.DiyDesignOrderCreateReq) (*types.DiyOrderCreateResp, error) {
	return checkout(l.ctx, l.svcCtx, &types.DiyOrderCreateReq{RequestId: req.RequestId, UserId: req.UserId, DesignId: req.Id, AddressId: req.AddressId, BlessServiceCode: req.BlessServiceCode, ExpectedBlessFee: req.ExpectedBlessFee}, "design_square")
}

var checkoutRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{8,80}$`)

func checkout(ctx context.Context, s *svc.ServiceContext, req *types.DiyOrderCreateReq, source string) (result *types.DiyOrderCreateResp, err error) {
	if req.UserId == "" || req.DesignId <= 0 || req.AddressId <= 0 || (req.RequestId != "" && !checkoutRequestID.MatchString(req.RequestId)) {
		return nil, common.ErrParam
	}
	err = s.DB.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		if req.RequestId != "" {
			payload, e := json.Marshal(req)
			if e != nil {
				return common.ErrParam
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(append([]byte(source), payload...)))
			// The request lock survives across application instances and rolls back with the stock.
			if _, e = tx.ExecCtx(ctx, `INSERT INTO diy_checkout_request(user_id,request_id,request_hash) VALUES(?,?,?) ON DUPLICATE KEY UPDATE request_id=request_id`, req.UserId, req.RequestId, digest); e != nil {
				return e
			}
			var saved struct {
				Hash     string `db:"request_hash"`
				Response string `db:"response"`
			}
			if e = tx.QueryRowCtx(ctx, &saved, `SELECT request_hash,COALESCE(response,'') response FROM diy_checkout_request WHERE user_id=? AND request_id=? FOR UPDATE`, req.UserId, req.RequestId); e != nil {
				return e
			}
			if saved.Hash != digest {
				return common.NewBizError(40919, "该下单请求已用于其他结算内容")
			}
			if saved.Response != "" {
				return json.Unmarshal([]byte(saved.Response), &result)
			}
		}
		db := sqlx.NewSqlConnFromSession(tx)
		design, e := model.NewDiyDesignModel(db).FindOne(ctx, req.DesignId)
		if errors.Is(e, sqlx.ErrNotFound) {
			return ErrDesignNotFound
		}
		if e != nil {
			return e
		}
		items := req.Items
		if source == "design_square" {
			design, _, e = model.PublishedDesign(ctx, db, design)
			if e != nil {
				return model.ErrPublicationUnavailable
			}
			items, e = parseDesignOrderItems(design.DesignData)
			if e != nil || len(items) == 0 {
				return common.ErrParam
			}
		} else if design.UserId != req.UserId {
			return common.ErrForbidden
		}
		order, e := model.CreatePricedOrderInSession(ctx, tx, s.DiyOrderModel, s.DiyOrderItemModel, model.PricedOrderInput{UserId: req.UserId, Design: design, Items: toPricedInputs(items), BlessServiceCode: req.BlessServiceCode, ExpectedBlessFee: req.ExpectedBlessFee, AddressId: req.AddressId, Source: source})
		if e != nil {
			return mapPricingError(e)
		}
		result = toOrderCreateResp(order)
		if req.RequestId != "" {
			response, e := json.Marshal(result)
			if e != nil {
				return e
			}
			_, e = tx.ExecCtx(ctx, `UPDATE diy_checkout_request SET response=? WHERE user_id=? AND request_id=?`, string(response), req.UserId, req.RequestId)
			return e
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func toPricedInputs(items []types.DiyOrderItem) []model.PricedOrderItemInput {
	result := make([]model.PricedOrderItemInput, 0, len(items))
	for _, item := range items {
		result = append(result, model.PricedOrderItemInput{
			MaterialId: item.MaterialId, Spec: item.Spec, Quantity: item.Quantity,
			Subtype: item.Subtype, SnapshotUnitPrice: item.UnitPrice,
		})
	}
	return result
}

func mapPricingError(err error) error {
	var biz *common.BizError
	if errors.As(err, &biz) {
		return biz
	}
	switch {
	case errors.Is(err, model.ErrOrderMaterialUnavailable):
		var unavailable *model.OrderMaterialUnavailableError
		if errors.As(err, &unavailable) && unavailable.MaterialName != "" {
			return common.NewBizError(40907, fmt.Sprintf("材料「%s」已下架或规格 %s 不可用，请重新选择", unavailable.MaterialName, unavailable.Spec))
		}
		return common.NewBizError(40907, "材料已下架或规格不可用，请重新选择")
	case errors.Is(err, model.ErrOrderStockInsufficient):
		return common.ErrStockInsufficient
	case errors.Is(err, model.ErrOrderBlessingUnavailable):
		return common.NewBizError(40908, "开光服务已不可用，请重新选择")
	case errors.Is(err, model.ErrConsecrationPriceChanged):
		return common.NewBizError(40909, "开光服务价格已调整，请重新选择后确认")
	case errors.Is(err, model.ErrOrderPricingInvalid):
		return common.ErrParamInvalid
	default:
		return common.ErrSystem
	}
}

func availabilityIssueMessage(issue model.PricedOrderAvailabilityIssue) string {
	switch issue.Reason {
	case "stock_insufficient":
		return fmt.Sprintf("%s %s 库存不足", issue.MaterialName, issue.Spec)
	case "spec_unavailable":
		return fmt.Sprintf("%s 的 %s 规格已不可用", issue.MaterialName, issue.Spec)
	case "off_shelf":
		return fmt.Sprintf("%s 已下架", issue.MaterialName)
	default:
		return fmt.Sprintf("%s 已不可用", issue.MaterialName)
	}
}

func toOrderCreateResp(result *model.PricedOrderResult) *types.DiyOrderCreateResp {
	order := result.Order
	items := make([]types.DiyOrderItem, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, types.DiyOrderItem{
			Id: item.Id, OrderId: item.OrderId, MaterialId: item.MaterialId, SkuId: item.SkuId,
			MaterialName: item.MaterialName, Spec: item.Spec, UnitPrice: item.UnitPrice,
			Quantity: item.Quantity, Subtype: item.Subtype,
		})
	}
	return &types.DiyOrderCreateResp{
		Id: order.Id, OrderNo: order.OrderNo, UserId: order.UserId, DesignId: order.DesignId,
		MaterialFee: order.MaterialFee, BlessFee: order.BlessFee, TotalFee: order.TotalFee,
		Status: order.Status, PaymentStatus: order.PaymentStatus, AddressId: order.AddressId, Items: items, Source: order.Source,
		CreatorId: order.CreatorId, CreatorShareRate: order.CreatorShareRate,
		OriginalMaterialFee: order.OriginalMaterialFee, PriceChanged: order.PriceChanged == 1,
		DesignSnapshot: order.DesignSnapshot, PricingSnapshot: order.PricingSnapshot, CreateTime: order.CreateTime,
	}
}

func parseDesignOrderItems(raw string) ([]types.DiyOrderItem, error) {
	if raw == "" {
		return nil, common.ErrParam
	}
	var direct []types.DiyOrderItem
	if err := json.Unmarshal([]byte(raw), &direct); err == nil && len(direct) > 0 {
		return direct, nil
	}

	var wrapped struct {
		Items     []types.DiyOrderItem `json:"items"`
		Materials []types.DiyOrderItem `json:"materials"`
	}
	if err := json.Unmarshal([]byte(raw), &wrapped); err != nil {
		return nil, err
	}
	if len(wrapped.Items) > 0 {
		return wrapped.Items, nil
	}
	return wrapped.Materials, nil
}

// DiyOrderListLogic 我的DIY订单列表
type DiyOrderListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDiyOrderListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DiyOrderListLogic {
	return &DiyOrderListLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DiyOrderListLogic) List(req *types.DiyOrderListReq) (*types.DiyOrderListResp, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 20
	}
	list, total, err := l.svcCtx.DiyOrderModel.FindListByUser(l.ctx, req.UserId, req.Status, req.Page, req.Size)
	if err != nil {
		l.Errorf("查询DIY订单列表失败: %v", err)
		return nil, common.ErrSystem
	}
	resp := &types.DiyOrderListResp{Total: total, Page: req.Page, Size: req.Size}
	for _, o := range list {
		storedItems, err := l.svcCtx.DiyOrderItemModel.ListByOrderId(l.ctx, o.Id)
		if err != nil {
			return nil, common.ErrSystem
		}
		items := make([]types.DiyOrderItem, 0, len(storedItems))
		for _, it := range storedItems {
			items = append(items, toTypesDiyOrderItem(it))
		}
		var task model.BlessingTask
		if storedTask, taskErr := l.svcCtx.BlessingTaskModel.FindByDiyOrderNo(l.ctx, o.OrderNo); taskErr == nil {
			task = *storedTask
		} else if !errors.Is(taskErr, sqlx.ErrNotFound) {
			return nil, common.ErrSystem
		}
		item := toTypesDiyOrder(o, items, task)
		if row := model.ReadOrderLogistics(l.ctx, l.svcCtx.DB, o.Id); row != nil {
			item.Logistics = &types.OrderLogistics{ExpressCompany: row.ExpressCompany, TrackingNo: row.TrackingNo, ShipTime: row.ShipTime}
		}
		resp.List = append(resp.List, item)
	}
	return resp, nil
}

// DiyOrderDetailLogic DIY订单详情
type DiyOrderDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDiyOrderDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DiyOrderDetailLogic {
	return &DiyOrderDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DiyOrderDetailLogic) Detail(req *types.DiyOrderDetailReq) (*types.DiyOrder, error) {
	o, err := l.svcCtx.DiyOrderModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == sqlx.ErrNotFound {
			return nil, common.ErrDiyOrderNotFound
		}
		l.Errorf("查询DIY订单详情失败: %v", err)
		return nil, common.ErrSystem
	}
	if o.UserId != studioUser(l.ctx) {
		return nil, common.ErrDiyOrderNotFound
	}
	return toTypesDiyOrderDetail(l.ctx, l.svcCtx, o), nil
}
