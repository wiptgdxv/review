package biz

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"

)

type  AuditReviewParam struct{
	ReviewID int64
	Status   int  
	OpRemarks *string
	OpUser    string
	OpReason  string
}
type AuditAppealParam struct{
	AppealID int64 
	ReviewID int64 
	Status   int  
	OpRemarks *string
	OpUser    string
	OpReason  string
}
// GreeterRepo is a Greater repo.
type OperationRepo interface {
	 AuditReview(ctx context.Context, param *AuditReviewParam) error
	 AuditAppeal(ctx context.Context, param *AuditAppealParam) error
}

// GreeterUsecase is a Greeter usecase.
type OperationUsecase struct {
	repo OperationRepo
	log *log.Helper
}

// NewGreeterUsecase new a Greeter usecase.
func NewOperationUsecase(repo OperationRepo, logger log.Logger) *OperationUsecase {
	return &OperationUsecase{
		repo: repo, 
		log: log.NewHelper(logger),
	}
}
func (u *OperationUsecase) AuditReview(ctx context.Context, param *AuditReviewParam) error {
	return u.repo.AuditReview(ctx, param)
}
func (u *OperationUsecase) AuditAppeal(ctx context.Context, param *AuditAppealParam) error {
	return u.repo.AuditAppeal(ctx, param)
}
