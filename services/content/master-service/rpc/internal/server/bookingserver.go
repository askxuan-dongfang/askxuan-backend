package server

import (
	"context"

	"github.com/askxuan/master-service/internal/model"
	"github.com/askxuan/master-service/internal/svc"
	"github.com/askxuan/master-service/rpc/master"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MasterBookingServer struct {
	master.UnimplementedMasterBookingServiceServer
	svcCtx *svc.ServiceContext
}

func NewMasterBookingServer(svcCtx *svc.ServiceContext) *MasterBookingServer {
	return &MasterBookingServer{svcCtx: svcCtx}
}
func (s *MasterBookingServer) GetBookingMaster(ctx context.Context, req *master.GetBookingMasterReq) (*master.BookingMaster, error) {
	m, err := s.svcCtx.MasterModel.FindBookingMaster(ctx, req.MasterCode, req.MasterId)
	if err != nil {
		if err == sqlx.ErrNotFound {
			return nil, status.Error(codes.NotFound, "master not found")
		}
		return nil, status.Error(codes.Unavailable, "master or temple status unavailable")
	}
	effectivePlatformStatus := m.PlatformStatus
	if !m.ParentAllowed || m.AuthStatus != model.MasterAuthStatusVerified {
		effectivePlatformStatus = model.MasterPlatformStatusBanned
	}
	return &master.BookingMaster{Id: m.Id, Code: m.Code, DharmaName: m.DharmaName,
		TempleCode: m.TempleCode, TempleName: m.TempleName, ShelfStatus: m.ShelfStatus,
		PlatformStatus: effectivePlatformStatus, ConsultEnabled: m.ConsultEnabled,
		ConsultFee: m.ConsultFee, ConsultValidHours: m.ConsultValidHours,
		ConsultResponseMinutes: m.ConsultResponseMinutes}, nil
}
