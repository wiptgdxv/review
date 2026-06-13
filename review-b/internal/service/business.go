package service

import (
	"context"

	pb "review-b/api/business/v1"
	   "review-b/internal/biz"
)

type BusinessService struct {
	pb.UnimplementedBusinessServer

	uc *biz.BusinessUsecase

}

func NewBusinessService(uc *biz.BusinessUsecase) *BusinessService {
	return &BusinessService{
		uc: uc,
	}
}

func (s *BusinessService) ReplyReview(ctx context.Context, req *pb.ReplyReviewRequest) (*pb.ReplyReviewReply, error) {
	//商家回复创建
	replyID,er:=s.uc.CreateReply(ctx, &biz.ReplyParam{
		ReviewID: req.ReviewID,
		StoreID: req.StoreID,
		Content:  req.Content,
		PicInfo:  req.PicInfo,
		VideoInfo: req.VideoInfo,
	})
	if er!= nil{
		return nil, er
	}
    return &pb.ReplyReviewReply{ReplyID: replyID,}, nil
}
func (s *BusinessService) AppealReview(ctx context.Context, req *pb.AppealReviewRequest) (*pb.AppealReviewReply, error) {
	//商家审核创建
	appealID,err:=s.uc.AppealReview(ctx, &biz.AppealParam{
		ReviewID: req.ReviewID,
		StoreID: req.StoreID,
		Reason:  req.Reason,
		Content: req.Content,
		PicInfo: req.PicInfo,
		VideoInfo: req.VideoInfo,
	})
	if err!= nil{
		return nil, err
	}
    return &pb.AppealReviewReply{AppealID: appealID}, nil
}