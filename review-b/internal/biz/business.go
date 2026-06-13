package biz

import (
	"context"
	v1 "review-b/api/review/v1"

	"github.com/go-kratos/kratos/v2/log"
)

type ReplyParam struct{
	ReviewID  int64
	StoreID   int64
	Content   string
	PicInfo   string
	VideoInfo string
}
type AppealParam struct{
	ReviewID  int64
	StoreID   int64
	Reason    string
	Content   string
	PicInfo   string
	VideoInfo string
}
// BusinessRepo is a Business repo.
type BusinessRepo interface {
	Reply(context.Context, *ReplyParam) (int64,error)
	AppealReview(context.Context, *AppealParam)(*v1.AppealReviewReply, error)
}

// BusinessUsecase is a Business usecase.
type BusinessUsecase struct {
	repo BusinessRepo
	log  *log.Helper
}

// NewBusinessUsecase new a Business usecase.
func NewBusinessUsecase(repo BusinessRepo,logger log.Logger) *BusinessUsecase {
	return &BusinessUsecase{
		repo: repo,
		log: log.NewHelper(logger),
	}

}
//创建回复
func (u *BusinessUsecase) CreateReply(ctx context.Context, param *ReplyParam) (int64, error) {
	u.log.WithContext(ctx).Infof("[biz]CreateReply param: %v", param)
	return u.repo.Reply(ctx, param)
}
//申诉评论
func (u *BusinessUsecase) AppealReview(ctx context.Context, param *AppealParam)( int64,error) {
	u.log.WithContext(ctx).Infof("[biz]AppealReview param: %v", param)
	appealreview, err := u.repo.AppealReview(ctx, param)
	if err!=nil {
		return 0,err
	}
	return appealreview.AppealID,nil
}
