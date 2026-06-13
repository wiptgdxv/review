package data

import (
	"context"
	v1 "review-o/api/review/v1"
	"review-o/internal/conf"

	 consul "github.com/go-kratos/kratos/contrib/registry/consul/v2"
    "github.com/go-kratos/kratos/v2/transport/grpc"
    "github.com/hashicorp/consul/api"
	"github.com/go-kratos/kratos/contrib/middleware/validate/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/google/wire"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewReviewServiceClient, NewDiscovery,NewOperationRepo)

// Data .
// Data .
type Data struct {
	// TODO wrapped grpc client
	grpc v1.ReviewClient
}

// NewData .
func NewData(c *conf.Data,grpc v1.ReviewClient) (*Data, func(), error) {
	cleanup := func() {
		log.Info("closing the data resources")
	}
	return &Data{
		grpc: grpc,
	}, cleanup, nil
}
func NewDiscovery(conf *conf.Registry) registry.Discovery{
	c:=api.DefaultConfig()
	c.Address = conf.Consul.Address
	c.Scheme = conf.Consul.Scheme
	client, err := api.NewClient(c)
   if err != nil {
    panic(err)
  }
 dis := consul.New(client) 
 return dis
}


func NewReviewServiceClient(d registry.Discovery,conf *conf.Registry) v1.ReviewClient{
	conn, err := grpc.DialInsecure(
        context.Background(),
		grpc.WithEndpoint(conf.Endpoints.ReviewService.Endpoint),
		grpc.WithDiscovery(d),
			grpc.WithMiddleware(
			recovery.Recovery(),
			validate.ProtoValidate(),
		),
    )
	if err != nil {
		panic("dial review service failed: " + err.Error())
	}
	return v1.NewReviewClient(conn)
}