/* Copyright (c) 2018 Rio Advancement Inc. */

package providers

import (
	"errors"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/rioos"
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
	NewFrontend(*rioos.Resource) (Frontend, error)
	GetFrontend(string) (Frontend, error)
	UpsertFrontend(Frontend) error
	DeleteFrontend(Frontend) error
	NewBackend(*rioos.Resource) (Backend, error)
	GetBackend(string) (Backend, error)
	UpsertBackend(Backend) error
	DeleteBackend(Backend) error
	NewServers(*rioos.Resource) ([]Server, error)
	GetServers(string) ([]Server, error)
	UpsertServer(Backend, Server) error
	DeleteServer(Backend, Server) error
	NewMiddlewares(*rioos.Resource) ([]Middleware, error)

	Kind() string
	Status() error
}

type LoadbalancerObject interface {
	GetID() string
}

type Frontend interface {
	LoadbalancerObject
	AddMiddleware(mid Middleware)
	// GetRoute() string
}
type Backend interface {
	LoadbalancerObject
	AddServer(srv Server)
	// GetServers() []Server
}

type Server interface {
	LoadbalancerObject
}

type Middleware interface {
	LoadbalancerObject
}

type ServerMap map[string]Server
