package job

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"review-job/internal/conf"

	"github.com/go-kratos/kratos/v2/log"

	//kafka
	"github.com/segmentio/kafka-go"
	//elasticsearch
	"github.com/elastic/go-elasticsearch/v8"
)

//评价数据流处理
//1.从kafka中获取mysql中得的数据变更
//2将数据写入redis
type Jobworker struct {
  kafkaReader	*kafka.Reader
  esClient *EsClient
  log    *log.Helper
}
type EsClient  struct{
	*elasticsearch.TypedClient
	index string
}
type  Msg struct{
	Data [] map[string]any
	Type string `json:"type"`
	Database string `json:"database"`
	Table string `json:"table"`
	IsDdl bool `json:"isDdl"`
}
func NewEsClient(confes *conf.ElasticSearch) (*EsClient,error) {
    cfg:=elasticsearch.Config{
		Addresses: confes.Addresses,
    }
	client,err:= elasticsearch.NewTypedClient(cfg)
	if err != nil {
	    return nil,err
	}
	return&EsClient{
		TypedClient: client,
		index: confes.Index,
	},nil
}
func NewJobworker(kafkaReader *kafka.Reader,esClient *EsClient,logger log.Logger) *Jobworker {
	return &Jobworker{
		kafkaReader: kafkaReader,
		esClient: esClient,
		log: log.NewHelper(logger),
	}
}
func NewKafkaReader(conf *conf.Kafka) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:  conf.Brokers,
		Topic:    conf.Topic,
		GroupID:  conf.GroupId,
		MaxBytes: 10e6, // 10MB
	})
}
//程序启动时执行
func(jk *Jobworker)Start(context.Context) error{
	jk.log.Debug("Jobworker start...")
	for {
	m, err := jk.kafkaReader.ReadMessage(context.Background())
	if errors.Is(err,context.Canceled){
		return nil
	}
	if err != nil {
		jk.log.Errorf("Jobworker  Start failed%v",err)
		break
	}
	jk.log.Debugf("message at topic/partition/offset %v/%v/%v: %s = %s\n", m.Topic, m.Partition, m.Offset, string(m.Key), string(m.Value))
	msg:=new(Msg)
	if err = json.Unmarshal(m.Value, &msg); err != nil {
		jk.log.Errorf("Unmarshal msg from kafka failed, err:%v",err)
		continue
	}
	if msg.Type == "INSERT" {
		// 处理ES插入操作
		for data := range msg.Data {
			msg.Data[data]["doc_type"] = msg.Table 
			jk.indexDocument(msg.Data[data])
		}
	}else{
		// 处理ES更新操作
		for data := range msg.Data {
			msg.Data[data]["doc_type"] = msg.Table 
			jk.updateDocument(msg.Data[data])
		}
	}
  }
	return nil
}
//程序关闭时执行
func( jk *Jobworker)Stop(context.Context) error{
	jk.log.Debug("Jobworker Stop...")
	if err := jk.kafkaReader.Close(); err != nil {
	log.Fatal("failed to close reader:", err)
}
    return nil
}
// indexDocument 索引文档
func ( jk *Jobworker)indexDocument(data map[string]any) {
	// 添加文档
	reviewID:=data["review_id"].(string)
	resp, err := jk.esClient.Index(jk.esClient.index).
		Id(reviewID).
		Document(data).
		Do(context.Background())
	if err != nil {
	jk.log.Errorf("indexing document failed, err:%v\n", err)
		return
	}
	jk.log.Debugf("result:%#v\n", resp.Result)
}
// updateDocument 更新文档
func (jk *Jobworker)updateDocument(data map[string]any) {
	reviewID:=data["review_id"].(string)
	resp, err := jk.esClient.Update(jk.esClient.index,reviewID).
		Doc(data). // 使用结构体变量更新
		Do(context.Background())
	if err != nil {
		jk.log.Errorf("update document failed, err:%v\n", err)
		return
	}
	jk.log.Debugf("result:%v\n", resp.Result)
}

// deleteDocument 删除 document
func deleteDocument(client *elasticsearch.TypedClient) {
	resp, err := client.Delete("my-review-1", "1").
		Do(context.Background())
	if err != nil {
		fmt.Printf("delete document failed, err:%v\n", err)
		return
	}
	fmt.Printf("result:%v\n", resp.Result)
}