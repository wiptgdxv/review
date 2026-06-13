package data

import (
	"context"

	v1 "review-b/api/review/v1"
	"review-b/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type businessRepo struct {
	data *Data
	log  *log.Helper
}

// NewBusinessRepo .
func NewBusinessRepo(data *Data, logger log.Logger) biz.BusinessRepo {
	return &businessRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}
// Reply .
func (r *businessRepo) Reply(ctx context.Context, param *biz.ReplyParam) (int64, error) {
	r.log.WithContext(ctx).Infof("[data]Reply param: %v", param)
	reply:=&v1.ReplyReviewRequest{
		ReviewID: param.ReviewID,
		StoreID: param.StoreID,
		Content: param.Content,
		PicInfo: param.PicInfo,
		VideoInfo: param.VideoInfo,
	}
	r.log.WithContext(ctx).Debugf("[data]Reply param: %v", reply)
   replyreview, err := r.data.grpc.ReplyReview(ctx, reply)
	if err!=nil {
		return 0, err
	}
	return replyreview.ReplyID, nil
}
// AppealReview 申诉评论
func (r *businessRepo) AppealReview(ctx context.Context, param *biz.AppealParam) (*v1.AppealReviewReply, error) {
	r.log.WithContext(ctx).Infof("[data]AppealReview param: %v", param)
	appeal:=&v1.AppealReviewRequest{
		ReviewID: param.ReviewID,
		StoreID: param.StoreID,
		Reason: param.Reason,
		Content: param.Content,
		PicInfo: param.PicInfo,
		VideoInfo: param.VideoInfo,
	}
	r.log.WithContext(ctx).Debugf("[data]AppealReview param: %v", appeal)
	appealreview, err := r.data.grpc.AppealReview(ctx, appeal)
	if err!=nil {
		return nil,err
	}
	return appealreview,nil
}	