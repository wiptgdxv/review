package service

import (
	"context"
	"fmt"
	pb "review-service/api/review/v1"
	"review-service/internal/biz"
	"review-service/internal/data/model"
)

type ReviewService struct {
	pb.UnimplementedReviewServer

	uc *biz.ReviewUsecase
}

func NewReviewService(uc *biz.ReviewUsecase) *ReviewService {
	return &ReviewService{uc: uc}
}

func (s *ReviewService) CreateReview(ctx context.Context, req *pb.CreateReviewRequest) (*pb.CreateReviewReply, error) {
	fmt.Printf("[service] CreateReview, req:%#v\n", req)
	var Anonymous int32 = 0
	if req.Anonymous {
		Anonymous = 1
	}
	//调用biz层
	review, err := s.uc.CreateReview(ctx, &model.ReviewInfo{
		UserID:       req.UserID,
		OrderID:      req.OrderID,
		Score:        req.Score,
		ServiceScore: req.ServiceScore,
		ExpressScore: req.ExpressScore,
		Content:      req.Content,
		PicInfo:      req.PicInfo,
		VideoInfo:    req.VideoInfo,
		Anonymous:    Anonymous,
		Status:       0,
	})
	if err != nil {
		return nil,err
	}
	//返回结构
	return &pb.CreateReviewReply{ReviewID: review.ReviewID}, nil
}
// GetReview C端获取评价
func (s *ReviewService) GetReview(ctx context.Context, req *pb.GetReviewRequest) (*pb.GetReviewReply, error) {
	reviewinfo, err := s.uc.GetReview(ctx, req.ReviewID)
	if err != nil {
		return nil, err
	}
	pbReviewInfo := &pb.ReviewInfo{
		ReviewID:     reviewinfo.ReviewID,
		UserID:       reviewinfo.UserID,
		OrderID:      reviewinfo.OrderID,
		Score:        reviewinfo.Score,
		ServiceScore: reviewinfo.ServiceScore,
		ExpressScore: reviewinfo.ExpressScore,
		Content:      reviewinfo.Content,
		PicInfo:      reviewinfo.PicInfo,
		VideoInfo:    reviewinfo.VideoInfo,
		Status:       reviewinfo.Status,
	}
	return &pb.GetReviewReply{Data: pbReviewInfo}, nil
}
// AuditReview O端审核评价
func(s *ReviewService) AuditReview(ctx context.Context, req *pb.AuditReviewRequest) (*pb.AuditReviewReply, error) {
	err := s.uc.AuditReview(ctx, &model.ReviewInfo{
		ReviewID:  req.ReviewID,
		Status:    req.Status,
		OpReason:  req.OpReason,
		OpRemarks: req.GetOpRemarks(),
		OpUser:    req.OpUser,
	})
	if err != nil {
		return nil, err
	}
	return &pb.AuditReviewReply{
		ReviewID: req.ReviewID,
		Status:   req.Status,
	}, nil
}
// ReviewReply B端评论回复
func(s *ReviewService)ReplyReview(ctx context.Context, req *pb.ReplyReviewRequest) (*pb.ReplyReviewReply, error) {
	fmt.Printf("[service] ReplyReview, req:%#v\n", req)
	reply, err := s.uc.CreateReply(ctx, &model.ReviewReplyInfo{
		ReviewID: req.ReviewID,
		StoreID: req.StoreID,
		Content:  req.Content,
		PicInfo:  req.PicInfo,
		VideoInfo: req.VideoInfo,
	})
	if err != nil {
		return nil, err
	}
	return &pb.ReplyReviewReply{ReplyID: reply.ReplyID}, nil
}
//AppealReview B端申诉评价
func(s *ReviewService) AppealReview(ctx context.Context, req *pb.AppealReviewRequest) (*pb.AppealReviewReply, error) {
	appeal, err := s.uc.AppealReview(ctx, &model.ReviewAppealInfo{
		ReviewID: req.ReviewID,
		StoreID: req.StoreID,
		Reason: req.Reason,
		Content: req.Content,
		PicInfo: req.PicInfo,
		VideoInfo: req.VideoInfo,
	})
	if err != nil {
		return nil, err
	}
	return &pb.AppealReviewReply{AppealID: appeal.AppealID}, nil
}
//AuditAppeal O端审核申诉
func(s *ReviewService) AuditAppeal(ctx context.Context, req *pb.AuditAppealRequest) (*pb.AuditAppealReply, error) {
	err := s.uc.AuditAppeal(ctx, &model.ReviewAppealInfo{
		AppealID:  req.GetAppealID(),
		ReviewID:  req.GetReviewID(),
		Status:    req.GetStatus(),
		OpRemarks: req.GetOpRemarks(),
		OpUser:    req.GetOpUser(),
	})
	if err != nil {
		return nil, err
	}
	return &pb.AuditAppealReply{}, nil
}	
//根据商家ID 获得评论列表
func(s *ReviewService) ListReviewsByStoreID(ctx context.Context, req *pb.ListReviewsByStoreIDRequest) (*pb.ListReviewsByStoreIDReply, error) {
	reviews, err := s.uc.ListReviewByStoreID(ctx, req.GetStoreID(),int(req.GetPage()),int(req.GetPageSize()))
	if err != nil {
		return nil, err
	}

	list := make([]*pb.ReviewInfo, 0, len(reviews))
	for _, review := range reviews {
		list = append(list, &pb.ReviewInfo{
			ReviewID:     review.ReviewID,
			UserID:       review.UserID,
			OrderID:      review.OrderID,
			Score:        review.Score,
			ServiceScore: review.ServiceScore,
			ExpressScore: review.ExpressScore,
			Content:      review.Content,
			PicInfo:      review.PicInfo,
			VideoInfo:    review.VideoInfo,
			Status:       review.Status,
		})
	}
	return &pb.ListReviewsByStoreIDReply{List: list}, nil
}	
func (s *ReviewService) ListReviewByUserID(ctx context.Context, req *pb.ListReviewByUserIDRequest) (*pb.ListReviewByUserIDReply, error) {
	
	res,  err:= s.uc.ListReviewByUserID(ctx, req.UserID, int(req.Page), int(req.Size))
	if err != nil {
		return nil, err
	}
	list:=make([]*pb.ReviewInfo, 0, len(res))
	for _, review := range res {
		list = append(list, &pb.ReviewInfo{
			ReviewID:     review.ReviewID,
			UserID:       review.UserID,
			OrderID:      review.OrderID,
			Score:        review.Score,
			ServiceScore: review.ServiceScore,
			ExpressScore: review.ExpressScore,
			Content:      review.Content,
			PicInfo:      review.PicInfo,
			VideoInfo:    review.VideoInfo,
			Status:       review.Status,
		})
	}
	return &pb.ListReviewByUserIDReply{List: list}, nil
}