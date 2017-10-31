package providers

import (
	"errors"
	)

var (
	ErrUnexpectedFrontendType = errors.New("Frontend is of unexpected type")
	ErrUnexpectedBackendType  = errors.New("Backend is of unexpected type")
)

const (
	PassHostHeaderKey      = "pass_host_header"
	TrustForwardHeadersKey = "trust_forward_headers"
	FailoverExpressionKey  = "failover_expression"
	MaxReqSizeKey          = "max_req_size"
	MaxRespSizeKey         = "max_resp_size"
	WebsocketKey           = "websocket"

	FrontendSettingsKey = "frontend_settings"
	BackendSettingsKey  = "backend_settings"

	DefaultPassHostHeader      = true
	DefaultTrustForwardHeaders = true
	DefaultWebsocket           = false
)

type LoadBalancer interface {
	NewFrontend(*Resource) (Frontend, error)
	GetFrontend(string) (Frontend, error)
	UpsertFrontend(Frontend) error
	DeleteFrontend(Frontend) error
	NewBackend(*Resource) (Backend, error)
	GetBackend(string) (Backend, error)
	UpsertBackend(Backend) error
	DeleteBackend(Backend) error
	NewServers(*Resource) ([]EndpointServer, error)
	GetServers(string) ([]EndpointServer, error)
	UpsertServer(Backend, EndpointServer) error
	DeleteServer(Backend, EndpointServer) error
	NewMiddlewares(*Resource) ([]Middleware, error)

	Kind() string
	Status() error
}

type LoadbalancerObject interface {
	GetID() string
}

type Frontend interface {
	LoadbalancerObject
	AddMiddleware(mid Middleware)
	GetRoute() string
}
type Backend interface {
	LoadbalancerObject
	AddServer(srv EndpointServer)
	GetServers() []EndpointServer
}

type Server interface {
	LoadbalancerObject
}
type Middleware interface {
	LoadbalancerObject
}

type ServerMap map[string]EndpointServer
