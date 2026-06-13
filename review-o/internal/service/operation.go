package service

import (
	"context"

	pb "review-o/api/operation/v1"
	"review-o/internal/biz"
)

type OperationService struct {
	pb.UnimplementedOperationServer
	uc *biz.OperationUsecase
}

func NewOperationService(uc *biz.OperationUsecase) *OperationService {
	return &OperationService{uc: uc}
}
// AuditReview 审核评论
func (s *OperationService) AuditReview(ctx context.Context, req *pb.AuditReviewRequest) (*pb.AuditReviewReply, error) {
	err := s.uc.AuditReview(ctx, &biz.AuditReviewParam{
		ReviewID: req.GetReviewID(),
		Status:   int(req.GetStatus()),
		OpRemarks: req.OpRemarks,
		OpUser:    req.GetOpUser(),
		OpReason:  req.GetOpReason(),
	})
	if err != nil {
		return nil, err
	}
    return &pb.AuditReviewReply{}, nil
}
// AuditAppeal 审核申诉
func (s *OperationService) AuditAppeal(ctx context.Context, req *pb.AuditAppealRequest) (*pb.AuditAppealReply, error) {
	err := s.uc.AuditAppeal(ctx,&biz.AuditAppealParam{
		AppealID: req.GetAppealID(),
		ReviewID: req.GetReviewID(),
		Status: int(req.GetStatus()),
		OpRemarks: req.OpRemarks,
		OpUser:    req.GetOpUser(),
		OpReason:  req.GetOpReason(),
	})
	if err != nil {
		return nil, err
	}
    return &pb.AuditAppealReply{}, nil
}
