package rpcclient

import (
	"context"
	"strconv"

	"golang.org/x/sync/singleflight"
	"google.golang.org/protobuf/proto"
	"time"

	masterrpc "github.com/askxuan/booking-service/rpc/master"
	paymentrpc "github.com/askxuan/booking-service/rpc/payment"
	templerpc "github.com/askxuan/booking-service/rpc/temple"
	"github.com/zeromicro/go-zero/zrpc"
)

type TempleClient interface {
	GetBookingService(ctx context.Context, templeCode, serviceCode string) (*templerpc.BookingService, error)
}
type MasterClient interface {
	GetByCode(ctx context.Context, code string) (*masterrpc.BookingMaster, error)
	GetByID(ctx context.Context, id int64) (*masterrpc.BookingMaster, error)
}
type PaymentClient interface {
	AutoPayBooking(ctx context.Context, orderNo, userId string, amount float64) (*paymentrpc.BookingPayment, error)
	AutoPayConsultation(ctx context.Context, orderNo, userId string, amount float64) (*paymentrpc.BookingPayment, error)
	GetOrderPayment(ctx context.Context, orderNo string) (*paymentrpc.BookingPayment, error)
	GetConsultationPayment(ctx context.Context, orderNo string) (*paymentrpc.BookingPayment, error)
}

type templeClient struct {
	client templerpc.TempleBookingServiceClient
}

func NewTempleClient(c zrpc.Client) TempleClient {
	return &templeClient{client: templerpc.NewTempleBookingServiceClient(c.Conn())}
}
func (c *templeClient) GetBookingService(ctx context.Context, templeCode, serviceCode string) (*templerpc.BookingService, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return c.client.GetBookingService(ctx, &templerpc.GetBookingServiceReq{TempleCode: templeCode, ServiceCode: serviceCode})
}

type masterClient struct {
	inflight singleflight.Group
	client   masterrpc.MasterBookingServiceClient
}

func NewMasterClient(c zrpc.Client) MasterClient {
	return &masterClient{client: masterrpc.NewMasterBookingServiceClient(c.Conn())}
}
func (c *masterClient) GetByCode(ctx context.Context, code string) (*masterrpc.BookingMaster, error) {
	return c.lookup(ctx, "code:"+code, &masterrpc.GetBookingMasterReq{MasterCode: code})
}
func (c *masterClient) GetByID(ctx context.Context, id int64) (*masterrpc.BookingMaster, error) {
	return c.lookup(ctx, "id:"+strconv.FormatInt(id, 10), &masterrpc.GetBookingMasterReq{MasterId: id})
}

// Share only overlapping directory reads. Each new lookup still sees current eligibility.
func (c *masterClient) lookup(ctx context.Context, key string, req *masterrpc.GetBookingMasterReq) (*masterrpc.BookingMaster, error) {
	ch := c.inflight.DoChan(key, func() (any, error) {
		call, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		return c.client.GetBookingMaster(call, req)
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-ch:
		if result.Err != nil {
			return nil, result.Err
		}
		master := result.Val.(*masterrpc.BookingMaster)
		if result.Shared {
			return proto.Clone(master).(*masterrpc.BookingMaster), nil
		}
		return master, nil
	}
}

type paymentClient struct {
	client paymentrpc.PaymentBookingServiceClient
}

func NewPaymentClient(c zrpc.Client) PaymentClient {
	return &paymentClient{client: paymentrpc.NewPaymentBookingServiceClient(c.Conn())}
}
func (c *paymentClient) AutoPayBooking(ctx context.Context, orderNo, userId string, amount float64) (*paymentrpc.BookingPayment, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return c.client.AutoPayBooking(ctx, &paymentrpc.AutoPayBookingReq{OrderNo: orderNo, UserId: userId, Amount: amount, IdempotencyKey: "booking:" + orderNo})
}
func (c *paymentClient) AutoPayConsultation(ctx context.Context, orderNo, userId string, amount float64) (*paymentrpc.BookingPayment, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return c.client.AutoPayOrder(ctx, &paymentrpc.AutoPayOrderReq{OrderType: "consultation", OrderNo: orderNo, UserId: userId, Amount: amount, IdempotencyKey: "consultation:" + orderNo})
}
func (c *paymentClient) GetOrderPayment(ctx context.Context, orderNo string) (*paymentrpc.BookingPayment, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return c.client.GetOrderPayment(ctx, &paymentrpc.GetOrderPaymentReq{OrderType: "booking", OrderNo: orderNo})
}
func (c *paymentClient) GetConsultationPayment(ctx context.Context, orderNo string) (*paymentrpc.BookingPayment, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return c.client.GetOrderPayment(ctx, &paymentrpc.GetOrderPaymentReq{OrderType: "consultation", OrderNo: orderNo})
}
