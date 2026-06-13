package server

import (
	"github.com/google/wire"
	"review-service/internal/conf"
	"github.com/go-kratos/kratos/v2/registry"

	consul "github.com/go-kratos/kratos/contrib/registry/consul/v2"
    "github.com/hashicorp/consul/api"
)

// ProviderSet is server providers.
var ProviderSet = wire.NewSet(NewGRPCServer, NewHTTPServer,NewRegistrar)

func NewRegistrar(conf *conf.Registry) registry.Registrar {
	client, err := api.NewClient(&api.Config{
		Address: conf.Consul.Address,
		Scheme:  conf.Consul.Scheme,
	})
	if err != nil {
		panic(err)
	}
	// new reg with consul client
    reg := consul.New(client,consul.WithHealthCheck(true))
	return reg
}