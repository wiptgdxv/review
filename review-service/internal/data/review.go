package data

import (
	"context"
	"errors"
	"review-service/internal/biz"
	"review-service/internal/data/model"
	"review-service/internal/data/query"
	"review-service/pkg/snowflake"
	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
	"encoding/json"
	"gorm.io/gorm/clause"
)

type reviewRepo struct {
	data *Data
	log  *log.Helper
}

// NewReviewRepo .
func NewReviewRepo(data *Data, logger log.Logger) biz.ReviewRepo {
	return &reviewRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

// SaveReview 保存评论
func (r *reviewRepo) SaveReview(ctx context.Context, g *model.ReviewInfo) (*model.ReviewInfo, error) {
	err := r.data.query.ReviewInfo.WithContext(ctx).Create(g)
	if err != nil {
		return nil, err
	}
	return g, nil
}

// GetReviewByOrderID 根据订单ID获取评论列表
func (r *reviewRepo) GetReviewByOrderID(ctx context.Context, orderID int64) ([]*model.ReviewInfo, error) {
	return r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.OrderID.Eq(orderID)).
		Find()
}

// GetReview 获取评论
func (r *reviewRepo) GetReview(ctx context.Context, reviewID int64) (*model.ReviewInfo, error) {
	return r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.ReviewID.Eq(reviewID)).
		First()
}

// SaveReply 保存评论回复
func (r *reviewRepo) SaveReply(ctx context.Context, g *model.ReviewReplyInfo) (*model.ReviewReplyInfo, error) {
	//参数校验
	reviewInfo, err := r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.ReviewID.Eq(g.ReviewID)).
		First()
	if err != nil {
		return nil, err
	}
	if reviewInfo.HasReply == 1 {
		return nil, errors.New("该评论已回复")
	}
	//水平越权校验
	if reviewInfo.StoreID != g.StoreID {
		return nil, errors.New("无权回复非本店评论")
	}
	//更新数据（事务）
	err = r.data.query.Transaction(func(tx *query.Query) error {
		//1.保存回复信息
		err := tx.ReviewReplyInfo.WithContext(ctx).Save(g)
		if err != nil {
			r.log.WithContext(ctx).Errorf("SaveReply create reply fail,err%v", err)
			return err
		}
		//2.更新评论的回复状态
		_, err = tx.ReviewInfo.WithContext(ctx).
			Where(tx.ReviewInfo.ReviewID.Eq(g.ReviewID)).
			Update(tx.ReviewInfo.HasReply, 1)
		if err != nil {
			r.log.WithContext(ctx).Errorf("SaveReply update review fail,err%v", err)
			return err
		}
		return nil
	})
	//返回
	return g, err
}

// GetReviewReply 获取评论回复
func (r *reviewRepo) GetReviewReply(ctx context.Context, reviewID int64) (*model.ReviewReplyInfo, error) {
	return r.data.query.ReviewReplyInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewReplyInfo.ReviewID.Eq(reviewID)).
		First()
}

// AuditReview 审核评论
func (r *reviewRepo) AuditReview(ctx context.Context, reviewInfo *model.ReviewInfo) error {
	_, err := r.data.query.ReviewInfo.
		WithContext(ctx).
		Where(r.data.query.ReviewInfo.ReviewID.Eq(reviewInfo.ReviewID)).
		Updates(
			&model.ReviewInfo{
				Status:    reviewInfo.Status,
				OpUser:    reviewInfo.OpUser,
				OpRemarks: reviewInfo.OpRemarks,
				OpReason:  reviewInfo.OpReason,
			},
		)
	return err
}

// AppealReview 申诉评论
func (r *reviewRepo) AppealReview(ctx context.Context, reviewAppealInfo *model.ReviewAppealInfo) (*model.ReviewAppealInfo, error) {
	ret, err := r.data.query.ReviewAppealInfo.
		WithContext(ctx).
		Where(
			query.ReviewAppealInfo.ReviewID.Eq(reviewAppealInfo.ReviewID),
			query.ReviewAppealInfo.StoreID.Eq(reviewAppealInfo.StoreID),
		).First()
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil && ret.Status > 10 {
		return nil, errors.New("该评论已有申诉记录，不能重复申诉")
	}
	appeal := &model.ReviewAppealInfo{
		ReviewID:  reviewAppealInfo.ReviewID,
		StoreID:   reviewAppealInfo.StoreID,
		Status:    10,
		Reason:    reviewAppealInfo.Reason,
		Content:   reviewAppealInfo.Content,
		PicInfo:   reviewAppealInfo.PicInfo,
		VideoInfo: reviewAppealInfo.VideoInfo,
	}
	//如果有申诉记录但是并没被处理，更新申诉记录
	if ret != nil {
		appeal.AppealID = ret.AppealID
	} else {
		//如果没有申诉记录，生成新的申诉记录
		appeal.AppealID = snowflake.GenID()
	}
	err = r.data.query.ReviewAppealInfo.
		WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "review_id"}, //申诉记录的评论ID
			},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"status":     appeal.Status,
				"content":    appeal.Content,
				"reason":     appeal.Reason,
				"pic_info":   appeal.PicInfo,
				"video_info": appeal.VideoInfo,
			}),
		}).Create(appeal)
	return appeal, err
}

// AuditAppeal 申诉评价审核  审核通过会隐藏这个评论
func (r *reviewRepo) AuditAppeal(ctx context.Context, reviewAppealInfo *model.ReviewAppealInfo) error {
	err := r.data.query.Transaction(func(tx *query.Query) error {
		if _, err := tx.ReviewAppealInfo.
			WithContext(ctx).
			Where(tx.ReviewAppealInfo.ReviewID.Eq(reviewAppealInfo.ReviewID)).
			Updates(map[string]interface{}{
				"status":  reviewAppealInfo.Status,
				"op_user": reviewAppealInfo.OpUser,
				"reason":  reviewAppealInfo.Reason,
			}); err != nil {
			return err
		}
		if reviewAppealInfo.Status == 20 {
			if _, err := tx.ReviewInfo.WithContext(ctx).
				Where(tx.ReviewInfo.ReviewID.Eq(reviewAppealInfo.ReviewID)).
				Update(tx.ReviewInfo.Status, 40); err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

// ListReviewByUserID 根据用户ID获取评论列表
func (r *reviewRepo) ListReviewByUserID(ctx context.Context, userID int64, offset, limit int) ([]*biz.MyReviewInfo, error) {
	es_res, err := r.data.es.
		Search().
		Index(r.data.es.index).
		From(offset).
		Size(limit).
		Query(&types.Query{
			Bool: &types.BoolQuery{
				Filter: []types.Query{
					{
						Term: map[string]types.TermQuery{
							"user_id": {Value: userID},
						},
					},
					{
						Term: map[string]types.TermQuery{
							"doc_type.keyword": {Value: "review_info"},
						},
					},
				},
				MustNot: []types.Query{
					{
						Term: map[string]types.TermQuery{
							"status": {Value: 40},
						},
					},
				},
			},
		}).Do(ctx)
	if err != nil {
		r.log.WithContext(ctx).Errorf("ListReviewByUserID es search fail,err%v", err)
		return nil, err
	}
	list := make([]*biz.MyReviewInfo, 0, es_res.Hits.Total.Value)
	for _, hit := range es_res.Hits.Hits {
		var review biz.MyReviewInfo
		if err := json.Unmarshal(hit.Source_, &review); err != nil {
			r.log.WithContext(ctx).Errorf("ListReviewByUserID es search unmarshal fail,err%v", err)
			continue
		}
		list = append(list, &review)
	}
	return list, nil
}
func (r *reviewRepo) ListReviewByStoreID(ctx context.Context, storeID int64, offset, limit int) ([]*biz.MyReviewInfo, error) {
	es_res,err:= r.data.es.
	Search().
	Index(r.data.es.index).
	From(offset).
	Size(limit).
	Query(&types.Query{
		Bool: &types.BoolQuery{
		    Filter : []types.Query{
				{ 
		        Term: map[string]types.TermQuery{
		            "store_id":{Value:storeID},
		            },
		        },
				{                                              // ← 加这一段
                Term: map[string]types.TermQuery{
                    "doc_type.keyword": {Value: "review_info"},
                    },
                },	
			 },
		    },
		}).Do(ctx)
		if err != nil {
			r.log.WithContext(ctx).Errorf("ListReviewByStoreID es search fail,err%v", err)
			return nil, err
		}
		list:= make([]*biz.MyReviewInfo,0,es_res.Hits.Total.Value)
		for _, hit :=range es_res.Hits.Hits {
				var review biz.MyReviewInfo
				err := json.Unmarshal(hit.Source_, &review)
				if err != nil {
					r.log.WithContext(ctx).Errorf("ListReviewByStoreID es search unmarshal fail,err%v", err)
				}
				list = append(list, &review)
		}
		return list,nil
}
