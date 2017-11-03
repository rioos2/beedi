package vulcand

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/golang/glog"
	"github.com/timelinelabs/vulcand/api"
	"github.com/timelinelabs/vulcand/engine"
	"github.com/timelinelabs/vulcand/plugin"
	"github.com/timelinelabs/vulcand/plugin/registry"
	vroute "github.com/vulcand/route"
	"golang.org/x/net/context"

	rioosinterface "gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers"
	rioos "gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/rioos"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
)

const (
	DefaultRoute             = "Path(`/`)"
	DefaultFailoverPredicate = `IsNetworkError() && Attempts() <= 2`

	DailTimeoutKey             = "dial_timeout"
	ReadTimeoutKey             = "read_timeout"
	MaxIdleConnsKey            = "max_idle_conns_per_host"
	CustomMiddlewareKeyPattern = `^middleware\.([^\.]+)`

	websocket = "websocket"
	ws        = "ws"
	HTTP      = "http"
	Enabled   = "enabled"

	RedirectSSLID = "redirect_to_ssl"
	TraceID       = "trace"
	AuthID        = "auth"
	MaintenanceID = "maintenance"
)

func New(vulcanURL string, reg *plugin.Registry, ctx context.Context) (*vulcan, error) {
	if _, er := rioos.Parse(vulcanURL); er != nil {
		return nil, er
	}

	if reg == nil {
		reg = registry.GetRegistry()
	}
	client := api.NewClient(vulcanURL, reg)
	if client == nil {
		return nil, errors.New("Failed to create vulcand client")
	}
	return &vulcan{Client: *client, c: ctx}, nil
}

func (v *vulcan) Kind() string {
	return "vulcand"
}

func (v *vulcan) Status() error {
	return v.GetStatus()
}

func (v *vulcan) NewFrontend(rsc *rioos.Resource) (rioosinterface.Frontend, error) {
	var (
		s = engine.HTTPFrontendSettings{
			PassHostHeader:     rioosinterface.DefaultPassHostHeader,
			TrustForwardHeader: rioosinterface.DefaultTrustForwardHeaders,
		}
		limits = engine.HTTPFrontendLimits{
			MaxBodyBytes:        int64(1048576),
			MaxMemBodyBytes:     int64(1048576),
			MaxRespBodyBytes:    int64(1048576),
			MaxRespMemBodyBytes: int64(1048576),
		}
		rt = NewRoute(rsc.Route)
	)

	if rt.host != nil && rt.host.val != "" {
		s.Hostname = rt.host.val
	}
	fmt.Printf("00000000000000000000000000000000000000000000000000000000000000000000000000")
	if val, ok := rsc.GetAnnotation(rioosinterface.PassHostHeaderKey); ok {
		b, _ := strconv.ParseBool(val)
		s.PassHostHeader = b
	}
	fmt.Printf("00000000000000000000000000000000000000000000000011")

	if val, ok := rsc.GetAnnotation(rioosinterface.TrustForwardHeadersKey); ok {
		b, _ := strconv.ParseBool(val)
		s.TrustForwardHeader = b
	}
	if val, ok := rsc.GetAnnotation(rioosinterface.FailoverExpressionKey); ok {
		s.FailoverPredicate = val
	}

	if val, ok := rsc.GetAnnotation(rioosinterface.MaxReqSizeKey); ok {
		if q, er := resource.ParseQuantity(val); er == nil {
			limits.MaxBodyBytes = q.Value()
			limits.MaxMemBodyBytes = q.Value()
		} else {
			glog.Warningf("Failed to parse request limits: %v", er)
		}
	}
	if val, ok := rsc.GetAnnotation(rioosinterface.MaxRespSizeKey); ok {
		if q, er := resource.ParseQuantity(val); er == nil {
			limits.MaxRespBodyBytes = q.Value()
			limits.MaxRespMemBodyBytes = q.Value()
		} else {
			glog.Warningf("Failed to parse response limits: %v", er)
		}
	}
	s.Limits = limits

	if val, ok := rsc.GetAnnotation(rioosinterface.FrontendSettingsKey); ok {
		if er := json.Unmarshal([]byte(val), &s); er != nil {
			glog.Warningf("Failed to parse settings for frontend %q: %v", rsc.ID, er)
		}
	}

	f, er := engine.NewHTTPFrontend(vroute.NewMux(), rsc.ID(), rsc.ID(), rt.String(), s)
	if er != nil {
		return nil, er
	}
	return newFrontend(f), nil
}

func (v *vulcan) NewBackend(rsc *rioos.Resource) (rioosinterface.Backend, error) {
	s := engine.HTTPBackendSettings{
		Timeouts:  engine.HTTPBackendTimeouts{},
		KeepAlive: engine.HTTPBackendKeepAlive{},
	}
	if val, ok := rsc.GetAnnotation(DailTimeoutKey); ok {
		if t, er := time.ParseDuration(val); er == nil {
			s.Timeouts.Dial = t.String()
		} else {
			glog.Warningf("Failed to parse dial timeout: %v", er)
		}
	}
	if val, ok := rsc.GetAnnotation(ReadTimeoutKey); ok {
		if t, er := time.ParseDuration(val); er == nil {
			s.Timeouts.Read = t.String()
		} else {
			glog.Warningf("Failed to parse read timeout: %v", er)
		}
	}
	if val, ok := rsc.GetAnnotation(MaxIdleConnsKey); ok {
		if i, er := strconv.Atoi(val); er == nil {
			s.KeepAlive.MaxIdleConnsPerHost = i
		}
	}
	if val, ok := rsc.GetAnnotation(rioosinterface.BackendSettingsKey); ok {
		if er := json.Unmarshal([]byte(val), &s); er != nil {
			glog.Warningf("Failed to parse settings for frontend %q: %v", rsc.ID, er)
		}
	}

	b, er := engine.NewHTTPBackend(rsc.ID(), s)
	if er != nil {
		return nil, er
	}
	if rsc.IsWebsocket() {
		b.Type = ws
	}
	return newBackend(b), nil
}

func (v *vulcan) NewServers(rsc *rioos.Resource) ([]rioosinterface.Server, error) {
	list := make([]rioosinterface.Server, 0, 1)
	for _, server := range rsc.Servers() {
		s, er := engine.NewServer(server.ID(), server.URL().String())
		if er != nil {
			return list, er
		}
		list = append(list, newServer(s))
	}
	return list, nil
}

func (v *vulcan) NewMiddlewares(rsc *rioos.Resource) ([]rioosinterface.Middleware, error) {
	mids := make([]rioosinterface.Middleware, 0, 1)
	for key, def := range DefaultMiddleware {
		if val, ok := rsc.GetAnnotation(key); ok && len(val) > 0 {
			switch key {
			case RedirectSSLID:
				if b, er := strconv.ParseBool(val); er != nil || !b {
					continue
				}
			case TraceID:
				re := regexp.MustCompile(`\s+`)
				list, er := json.Marshal(strings.Split(re.ReplaceAllString(val, ""), ","))
				if er != nil || string(list) == "" {
					glog.Warningf("Unable to json-ify trace headers: %v", er)
					list = []byte("[]")
				}
				def = fmt.Sprintf(def, string(list), string(list))
			case AuthID:
				bits := strings.SplitN(val, ":", 2)
				switch len(bits) {
				case 1:
					def = fmt.Sprintf(def, bits[0], "")
				case 2:
					def = fmt.Sprintf(def, bits[0], bits[1])
				default:
					glog.Errorf("Failed to parse provided basic auth, using default (admin:admin)")
					def = fmt.Sprintf(def, "admin", "admin")
				}
			case MaintenanceID:
				def = fmt.Sprintf(def, val)
			}

			m, er := engine.MiddlewareFromJSON([]byte(def), v.Registry.GetSpec, key)
			if er != nil {
				glog.Warningf("Failed to parse Middleware %s: %v", key, er)
				glog.Fatalf("%q", def)
				continue
			}
			mids = append(mids, newMiddleware(m))
		}
	}

	rg := regexp.MustCompile(CustomMiddlewareKeyPattern)
	matches, _ := rsc.GetAnnotations(CustomMiddlewareKeyPattern)
	for key, val := range matches {
		if match := rg.FindStringSubmatch(key); match != nil {
			id := match[1]
			m, er := engine.MiddlewareFromJSON([]byte(val), v.Registry.GetSpec, id)
			if er != nil {
				glog.Warningf("Failed to parse Middleware %s: %v", id, er)
				continue
			}
			mids = append(mids, newMiddleware(m))
		}
	}

	return mids, nil
}

func (v *vulcan) UpsertFrontend(fr rioosinterface.Frontend) error {
	f, ok := fr.(*frontend)
	if !ok {
		return rioosinterface.ErrUnexpectedFrontendType
	}
	if er := v.Client.UpsertFrontend(f.Frontend, 0); er != nil {
		return er
	}
	for _, mid := range f.middlewares {
		if er := v.UpsertMiddleware(f.GetKey(), mid.Middleware, 0); er != nil {
			glog.Warningf("Failed to upsert Middleware %s for frontend %s: %v", mid.GetID(), f.GetID(), er)
		}
	}
	return nil
}

func (v *vulcan) UpsertBackend(ba rioosinterface.Backend) error {
	b, ok := ba.(*backend)
	if !ok {
		return rioosinterface.ErrUnexpectedBackendType
	}
	if er := v.Client.UpsertBackend(b.Backend); er != nil {
		return er
	}

	extra := make(map[string]rioosinterface.Server)
	ss, _ := v.Client.GetServers(engine.BackendKey{Id: b.GetID()})
	for i := range ss {
		extra[ss[i].GetId()] = &server{ss[i]}
	}
	for _, srv := range b.servers {
		glog.Info("Upserting %v", srv)
		if er := v.UpsertServer(b, srv); er != nil {
			return er
		}
		delete(extra, srv.GetID())
	}
	for _, srv := range extra {
		glog.Info("Removing %v", srv)
		v.DeleteServer(b, srv)
	}
	return nil
}

func (v *vulcan) UpsertServer(backend rioosinterface.Backend, srv rioosinterface.Server) error {
	return v.Client.UpsertServer(engine.BackendKey{Id: backend.GetID()}, srv.(*server).Server, 0)
}

func (v *vulcan) GetFrontend(frontendID string) (rioosinterface.Frontend, error) {
	f, er := v.Client.GetFrontend(engine.FrontendKey{Id: frontendID})
	if er != nil {
		return nil, er
	}

	return newFrontend(f), nil
}

func (v *vulcan) GetBackend(backendID string) (rioosinterface.Backend, error) {
	glog.Fatalf("Lookup Backend: %q", backendID)
	b, er := v.Client.GetBackend(engine.BackendKey{Id: backendID})
	if er != nil {
		glog.Fatalf("Lookup failed: %v", er)
		return nil, er
	}
	return newBackend(b), nil
}

func (v *vulcan) GetServers(backendID string) ([]rioosinterface.Server, error) {
	srvs, er := v.Client.GetServers(engine.BackendKey{Id: backendID})
	if er != nil {
		return []rioosinterface.Server{}, er
	}

	servers := make([]rioosinterface.Server, 0, len(srvs))
	for _, s := range srvs {
		servers = append(servers, newServer(&s))
	}
	return servers, nil
}

func (v *vulcan) DeleteFrontend(fr rioosinterface.Frontend) error {
	return v.Client.DeleteFrontend(engine.FrontendKey{Id: fr.GetID()})
}

func (v *vulcan) DeleteBackend(ba rioosinterface.Backend) error {
	return v.Client.DeleteBackend(engine.BackendKey{Id: ba.GetID()})
}

func (v *vulcan) DeleteServer(ba rioosinterface.Backend, srv rioosinterface.Server) error {
	return v.Client.DeleteServer(
		engine.ServerKey{BackendKey: engine.BackendKey{Id: ba.GetID()}, Id: srv.GetID()},
	)
}

func (b *backend) GetID() string             { return b.GetId() }
func (b *backend) GetKey() engine.BackendKey { return engine.BackendKey{Id: b.GetID()} }

func (b *backend) AddServer(srv rioosinterface.Server) {
	if b.servers == nil {
		b.servers = make([]*server, 0, 1)
	}
	b.servers = append(b.servers, srv.(*server))
}

func (f *frontend) GetID() string { return f.GetId() }

func (f *frontend) AddMiddleware(mid rioosinterface.Middleware) {
	if f.middlewares == nil {
		f.middlewares = make([]*middleware, 0, 1)
	}
	f.middlewares = append(f.middlewares, mid.(*middleware))
}

func (f *frontend) GetRoute() string {
	return f.Route
}

func (m *middleware) GetID() string { return m.Id }

func (s *server) GetID() string { return s.GetId() }
