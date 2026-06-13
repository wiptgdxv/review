package data

import (
	"context"
	v1 "review-o/api/review/v1"
	"review-o/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type operationRepo struct {
	data *Data
	log  *log.Helper
}

// NewOperationRepo .
func NewOperationRepo(data *Data, logger log.Logger) biz.OperationRepo {
	return &operationRepo{
		data: data,
		log:  log.NewHelper(logger),
	} 
}
// AuditReview 审核评论
func (r *operationRepo) AuditReview(ctx context.Context, param *biz.AuditReviewParam) error {
	  _, err := r.data.grpc.AuditReview(ctx, &v1.AuditReviewRequest{
		ReviewID: param.ReviewID,
		Status:   int32(param.Status),
		OpRemarks: param.OpRemarks,
		OpUser:    param.OpUser,
		OpReason:  param.OpReason,
	})
		return err
}
// AuditAppeal 审核申诉
func (r *operationRepo) AuditAppeal(ctx context.Context, param *biz.AuditAppealParam) error {
	_,err:=r.data.grpc.AuditAppeal(ctx,&v1.AuditAppealRequest{
		ReviewID: param.ReviewID,
		AppealID: param.AppealID,
		Status:   int32(param.Status),
		OpRemarks: param.OpRemarks,
		OpUser:    param.OpUser,
	})
		return err
}