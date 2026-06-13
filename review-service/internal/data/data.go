package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"review-service/internal/biz"
	"review-service/internal/conf"
	"review-service/internal/data/query"
	"strconv"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
	"github.com/glebarez/sqlite"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewReviewRepo, NewDB,NewEsClient,NewRedisClient)

// Data .
type Data struct {
	// TODO wrapped database client
	query *query.Query
	log *log.Helper
	es *EsClient 
	redis  *redis.Client
}
type EsClient  struct{
	*elasticsearch.TypedClient
	index string
}
func NewEsClient(cfes *conf.Elasticsearch) (*EsClient, error) {
	elasticSearchClient, err := elasticsearch.NewTypedClient(elasticsearch.Config{
		Addresses: cfes.Addresses,
	})
	return &EsClient{
		TypedClient: elasticSearchClient, 
		index: cfes.Index,
		},err
}
// NewData .
func NewData(db *gorm.DB,logger log.Logger,es *EsClient, redis *redis.Client) (*Data, func(), error) {
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
	}
	//为生成的代码指定默认的数据库连接，生成的代码会使用这个默认的数据库连接进行操作
	query.SetDefault(db)
	return &Data{
		query: query.Q ,
		log: log.NewHelper(logger),
		es : es,
		redis : redis,
		}, cleanup, nil
}
func NewDB(c *conf.Data)(*gorm.DB, error) {
		// TODO need to setup the db
		switch strings.ToLower(c.Database.Driver) {
		case "mysql":
			return gorm.Open(mysql.Open(c.Database.Source), &gorm.Config{})
		case "sqlite":
			return gorm.Open(sqlite.Open(c.Database.Source), &gorm.Config{})
		default:
			return nil,errors.New("GEN 所需的数据库配置出现错误")
		}
}
func NewRedisClient(c *conf.Data) (*redis.Client, error) {
	return redis.NewClient(&redis.Options{
		Addr:     c.Redis.Addr,
	    WriteTimeout: c.Redis.WriteTimeout.AsDuration(),
	    ReadTimeout:  c.Redis.ReadTimeout.AsDuration(),
	}), nil
}
var g singleflight.Group
func (r *reviewRepo)getData21(ctx context.Context,storeID int64,offset,limit int)([]*biz.MyReviewInfo,error) {
    //查缓存
	//没有缓存查ES
	//通过singleflight,防止缓存击穿
	key:=fmt.Sprintf("%s:%d:%d:%d",r.data.es.index,storeID,offset,limit)
	data,err:=r.getDataBySingleFlight(ctx,key)
	if err != nil {
		return nil,err
	}	
	hm:=new(types.HitsMetadata)
	if err:=json.Unmarshal(data,hm);err != nil {
		r.log.Errorf( "getData21 unmarshal fail,err:%v",err)
		return nil,err
	}
	list := make([]*biz.MyReviewInfo, 0, hm.Total.Value)
	for _, hit := range hm.Hits {
		var review biz.MyReviewInfo
		if err := json.Unmarshal(hit.Source_, &review); err != nil {
			r.log.WithContext(ctx).Errorf("ListReviewByUserID es search unmarshal fail,err%v", err)
			continue
		}
		list = append(list, &review)
	}
	return list, nil
}
func(r *reviewRepo)getDataBySingleFlight(ctx context.Context, key string)([]byte,error){
    v,err,shared:=g.Do(key, func() (interface{}, error) {
       data,err:= r.getDataFromCache(ctx,key)
	   r.log.Debugf("getDataBySingleFlight key:%v\n",key)
       if err == nil {
           return data,nil
       }
	   if errors.Is(err,redis.Nil) {
		   data,err = r.getDataFromEs(ctx,key)
		   if err == nil {
			   r.setDataToCache(ctx,key,data)
			   return data,nil
		   }
	   }
	   return nil,err
    })
	r.log.Debugf("singleflight reet: v:%v err:%v shared:%v\n",v,err,shared)
	if err!= nil {
		return nil,err
	}
	return v.([]byte),nil
}
func (r *reviewRepo)getDataFromCache(ctx context.Context,key string)([]byte,error) {
	r.log.Debugf("getDataFromCache key:%v\n",key)
  return  r.data.redis.Get(ctx,key).Bytes()
}
func(r *reviewRepo)setDataToCache(ctx context.Context,key string,value []byte)error {
	return r.data.redis.Set(ctx,key,value,time.Second*10).Err()
}
func(r *reviewRepo)getDataFromEs(ctx context.Context,key string)([]byte,error) {
	values:=strings.Split(key,":")
	if len(values) <4 {
		return nil,errors.New("key格式错误")
	}
	index,storeID,offsetStr,limitStr:=values[0],values[1],values[2],values[3]
	offset,err:=strconv.Atoi(offsetStr)
	if err != nil {
		return nil,err
	}
	limit,err:=strconv.Atoi(limitStr)
	if err != nil {
		return nil,err
	}
  resp,err:= r.data.es.Search().
  Index(index).
  From(offset).
  Size(limit).
  Query(&types.Query{
	Bool :&types.BoolQuery{
		Filter : []types.Query{
			{
				Term: map[string]types.TermQuery{
					"storee_id":{Value: storeID},
				},
			},
		},
	},
  }).Do(ctx)
  if err != nil {
		return nil,err
  }
  return json.Marshal(resp.Hits)
}