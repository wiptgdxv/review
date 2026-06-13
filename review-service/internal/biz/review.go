package biz

import (
	"context"
	"strings"

	"time"

	v1 "review-service/api/review/v1"
	"review-service/internal/data/model"
	"review-service/pkg/snowflake"

	"github.com/go-kratos/kratos/v2/log"
)

// ReviewRepo is a Review repo.
type ReviewRepo interface {
	SaveReview(context.Context, *model.ReviewInfo) (*model.ReviewInfo, error)
	GetReviewByOrderID(context.Context, int64) ([]*model.ReviewInfo, error)
	GetReview(context.Context, int64) (*model.ReviewInfo, error)
	SaveReply(context.Context, *model.ReviewReplyInfo) (*model.ReviewReplyInfo, error)
	GetReviewReply(context.Context, int64) (*model.ReviewReplyInfo, error)
	AuditReview(context.Context, *model.ReviewInfo) error
	AppealReview(context.Context, *model.ReviewAppealInfo) (*model.ReviewAppealInfo, error)
	AuditAppeal(context.Context, *model.ReviewAppealInfo) error
	ListReviewByStoreID( ctx context.Context,userID int64,offset, limit int) ([]*MyReviewInfo, error)
	ListReviewByUserID( ctx context.Context,userID int64,offset, limit int) ([]*MyReviewInfo, error)

}

// ReviewUsecase is a Review usecase.
type ReviewUsecase struct {
	repo ReviewRepo
	log  *log.Helper
}

// NewReviewUsecase new a Review usecase.
func NewReviewUsecase(repo ReviewRepo, logger log.Logger) *ReviewUsecase {
	return &ReviewUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// CreateReview creates a Review, and returns the new Review.
func (uc *ReviewUsecase) CreateReview(ctx context.Context, r *model.ReviewInfo) (*model.ReviewInfo, error) {
	uc.log.WithContext(ctx).Debugf("[biz] CreateReview: req:%#v", r)
	//1.数据校验
	//1.1参数基础校验 
	//1.2参数业务校验
	reviews, err := uc.repo.GetReviewByOrderID(ctx, r.OrderID)
	if err != nil {
		return nil, v1.ErrorDbFailed("查询数据库失败")
	}
	if len(reviews) > 0 {
		return nil, v1.ErrorOrderReviewed("订单:%d已评价", r.OrderID)
	}

	//2.生成review ID  雪花算法
	r.ReviewID = snowflake.GenID()
	//3.查看订单和商品的快照信息

	//4.数据入库
	return uc.repo.SaveReview(ctx, r)
}
func (uc *ReviewUsecase) GetReview(ctx context.Context, reviewID int64) (*model.ReviewInfo, error) {
	uc.log.WithContext(ctx).Debugf("[biz] GetReview: reviewID:%d", reviewID)
	return uc.repo.GetReview(ctx, reviewID)
}
//创建评价回复
func(uc *ReviewUsecase) CreateReply(ctx context.Context, r *model.ReviewReplyInfo) (*model.ReviewReplyInfo, error) {
	uc.log.WithContext(ctx).Debugf("[biz] CreateReply: req:%#v", r)
		//生成Reply ID 雪花算法
	r.ReplyID = snowflake.GenID()
	return uc.repo.SaveReply(ctx, r) 
}
func (uc *ReviewUsecase) AuditReview(ctx context.Context, reply *model.ReviewInfo) error {
	uc.log.WithContext(ctx).Debugf("[biz] AuditReview: reply:%#v", reply)
	return uc.repo.AuditReview(ctx, reply)
}
//申诉评价
func (uc *ReviewUsecase) AppealReview(ctx context.Context, appeal *model.ReviewAppealInfo) (*model.ReviewAppealInfo, error) {
	uc.log.WithContext(ctx).Debugf("[biz] AppealReview: appeal:%#v", appeal)
	return uc.repo.AppealReview(ctx, appeal)
}
func (uc *ReviewUsecase) AuditAppeal(ctx context.Context, appeal *model.ReviewAppealInfo) error {
	uc.log.WithContext(ctx).Debugf("[biz] AuditAppeal: appeal:%#v", appeal)
	return uc.repo.AuditAppeal(ctx, appeal)
}
// ListReviewByStoreID C端 依商家ID获取评价列表
func (uc *ReviewUsecase) ListReviewByStoreID(ctx context.Context, storeID int64, page,size int) ([]*MyReviewInfo, error) {
	//参数校验
	page = max(page, 1)
	if size <= 0 || size >= 50 {
		size = 10
	}

	offset := (page - 1) * size
	limit := size
	return uc.repo.ListReviewByStoreID(ctx, storeID, offset, limit)
}
// ListReviewByUserID C端 依用户ID获取评价列表
func (uc *ReviewUsecase) ListReviewByUserID(ctx context.Context, userID int64, page,size int) ([]*MyReviewInfo, error) {
	//参数校验
	page = max(page, 1)
	if size <= 0 || size >= 50 {
		size = 10
	}

	offset := (page - 1) * size
	limit := size
	return uc.repo.ListReviewByUserID(ctx, userID, offset, limit)
}
type MyReviewInfo struct{
	*model.ReviewInfo
	CreateAt MyTime `json:"create_at"`
	UpdatedAt MyTime `json:"update_at"`
	ID           int64      `json:"id,string"`      
	Version      int32      `json:"version,string"`                              // 乐观锁标记
	ReviewID     int64      `json:"review_id,string"`       
	Score        int32      `json:"score,string"`                                     // 评分
	ServiceScore int32      `json:"service_score,string"`                 // 商家服务评分
	ExpressScore int32      `json:"express_score,string"`                   // 物流评分
	HasMedia     int32      `json:"has_media,string"`                        // 是否有图或视频
	OrderID      int64      `json:"order_id,string"`                             // 订单id
	SkuID        int64      `json:"sku_id,string"`                               // sku id
	SpuID        int64      `json:"spu_id,string"`                               // spu id
	StoreID      int64      `json:"store_id,string"`                             // 店铺id
	UserID       int64      `json:"user_id,string"`                               // ⽤户id
	Anonymous    int32      `json:"anonymous,string"`   
	Status         int32  `json:"status,string"`
	IsDefault      int32  `json:"is_default,string"`           // 是否默认评价
	HasReply       int32  `json:"has_reply,string"`      // 是否有商家回复:0⽆;1有
}
type MyTime time.Time
func (t *MyTime) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	tmp,err  := time.Parse(time.DateTime, s)
	if err != nil {
		return err
	}
	*t=MyTime(tmp)
	return nil
}