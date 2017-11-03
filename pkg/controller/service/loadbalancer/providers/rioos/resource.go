package rioos

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
)

// URL is an Unmarshallable url type
type URL url.URL

var Keyspace string

const (
	Add    = "ADD"
	Update = "UPDATE"
	Delete = "DELETE"

	ServiceKind   = "service"
	ServicesKind  = "services"
	IngressKind   = "ingress"
	IngressesKind = "ingresses"
	EndpointsKind = "endpoints"

	HostPart   = "host"
	PathPart   = "path"
	PrefixPart = "prefix"
	MethodPart = "method"
	HeaderPart = "header"

	HostKey    = "host"
	PathKey    = "path"
	PrefixKey  = "prefix"
	MethodsKey = "methods"
	HeadersKey = "headers"

	HTTP  = "http"
	HTTPS = "https"
	TCP   = "tcp"
)

// NewResource returns a Resource pointer given an id, annotations and an annotations namespace which
// should be ServicePort.Name
func NewResource(id, namespace string, anno annotations) *Resource {
	var (
		an annotations = make(map[string]string)
	)

	for key, value := range anno {
		if strings.HasPrefix(key, Keyspace) {
			bits := strings.SplitN(path.Base(key), ".", 2)
			if len(bits) == 2 && namespace == "" && bits[0] != "middleware" {
				continue
			}
			switch len(bits) {
			case 2:
				if bits[0] == namespace {
					an[bits[1]] = value
				} else if bits[0] == "middleware" {
					an[strings.Join(bits, ".")] = value
				}
			case 1:
				if _, ok := an[bits[0]]; !ok {
					an[bits[0]] = value
				}
			}
		}
	}

	websocket := false
	if val, ok := an["websocket"]; ok {
		if b, er := strconv.ParseBool(val); er == nil {
			websocket = b
		}
	}

	return &Resource{
		id:          id,
		Route:       NewRoute(id, an),
		annotations: an,
		servers:     make([]*Server, 0, 1),
		websocket:   websocket,
	}
}

// NewRoute returns a pointer to a Route given a set of annotations. The annotations are
// assumed to already be processed such that the keys no longer have the Keyspace prefix
// (e.g. romulus/) and the namespace (e.g. ServicePort.Name).
func NewRoute(id string, anno annotations) *Route {
	var (
		rt = &Route{parts: make([]*routePart, 0, 1)}
	)

	for key, val := range anno {
		switch key {
		case HeadersKey:
			vals := strings.Fields(strings.Replace(val, ";", "", -1))
			for _, v := range vals {
				bits := strings.SplitN(v, "=", 2)
				if len(bits) < 2 {
					continue
				}
				if er := rt.AddHeader(bits[0], bits[1]); er != nil {
					glog.Warningf("[%v] Failed to add header(%q) matcher: %v", id, bits[0], er)
				}
			}
		case MethodsKey:
			vals := strings.Fields(strings.Replace(val, ";", "", -1))
			for _, v := range vals {
				if er := rt.AddMethod(strings.ToUpper(v)); er != nil {
					glog.Warningf("[%v] Failed to add method matcher: %v", id, er)
				}
			}
		case HostKey:
			if er := rt.AddHost(val); er != nil {
				glog.Warningf("[%v] Failed to add host matcher: %v", id, er)
			}
		case PathKey:
			if er := rt.AddPath(val); er != nil {
				glog.Warningf("[%v] Failed to add patch matcher: %v", id, er)
			}
		case PrefixKey:
			if er := rt.AddPrefix(val); er != nil {
				glog.Warningf("[%v] Failed to app prefix matcher: %v", id, er)
			}
		}
	}

	return rt
}

func NewRioRoute(ip string) *Route {
	var (
		rt = &Route{parts: make([]*routePart, 0, 1)}
	)
	rt.AddHost(ip)
	return rt
}

func NewRioResource(ip string) *Resource {
 rt := NewRioRoute(ip)
	return &Resource{
		 id: 		string(uuid.NewUUID()),
			Route: rt,
		}
}

func NewRioResourceWithServers(ip string, serverlist ServerList) *Resource {
 rt := NewRioRoute(ip)
	return &Resource{
		 id: 		string(uuid.NewUUID()),
			Route: rt,
			servers: serverlist,
		}
}

func NewRioServer(scheme string, ip string, port int) *Server {
	return &Server{
		id: string(uuid.NewUUID()),
		scheme: scheme,
		ip: ip,
		port: port,
		websocket: false,
		}
}

/*func resourcesFromService(store *Cache, client SuperClient, svc *api.Service) ResourceList {
	var (
		list ResourceList = make([]*Resource, 0, 1)
		s    Service      = Service(*svc)

		namespace = svc.GetNamespace()
		name      = svc.GetName()
	)

	glog.Fatalf("Generate Resources from %v", s)
	en, er := store.GetEndpoints(client, namespace, name)
	if er != nil {
		glog.Warningf("No Endpoints for %v", s)
	}

	for _, port := range svc.Spec.Ports {
		id := GenResourceID(namespace, name, intstrFromPort(port.Name, port.Port))
		r := NewResource(id, port.Name, svc.ObjectMeta.Annotations)
		if in, er := store.GetIngress(client, namespace, name); er == nil {
			routePartsFromIngress(r.Route, in, svc.GetName(), port)
		}
		AddServers(r, svc, en, port)

		list = append(list, r)
	}

	return list
}

func resourcesFromEndpoints(store *Cache, client SuperClient, en *api.Endpoints) ResourceList {
	var (
		list ResourceList = make([]*Resource, 0, 1)
		e    Endpoints    = Endpoints(*en)

		namespace = en.GetNamespace()
		name      = en.GetName()
	)

	glog.Fatalf("Generate Resources from %v", e)
	svc, er := store.GetService(client, namespace, name)
	if er != nil {
		glog.Errorf("Unable to find Service for %v", e)
		return list
	}

	for _, port := range svc.Spec.Ports {
		id := GenResourceID(namespace, name, intstrFromPort(port.Name, port.Port))
		r := NewResource(id, port.Name, svc.ObjectMeta.Annotations)
		if in, er := store.GetIngress(client, namespace, name); er == nil {
			routePartsFromIngress(r.Route, in, svc.GetName(), port)
		}
		AddServers(r, svc, en, port)

		list = append(list, r)
	}

	return list
}

func AddServers(rsc *Resource, svc *api.Service, en *api.Endpoints, port api.ServicePort) {
	if en != nil {
		addServersFromEndpoints(rsc, en, port)
	}
	if rsc.NoServers() {
		glog.Warningf("[%v] No servers added from Endpoints, falling back to Service", rsc.id)
		addServersFromService(rsc, svc, port)
	}
}

func addServersFromService(r *Resource, svc *api.Service, p api.ServicePort) {
	var (
		namespace = svc.GetNamespace()
		name      = svc.GetName()
		ips       = make([]string, 0, 1)
		s         = Service(*svc)
		valid     = regexp.MustCompile(`(?:wss?|https?)`)
	)

	glog.Fatalf("[%v] Adding Servers from %v", r.id, s)
	if HasServiceIP(svc) {
		ips = append(ips, svc.Spec.ClusterIP)
	} else if len(svc.Spec.ExternalIPs) > 0 {
		ips = svc.Spec.ExternalIPs
	}

	for _, ip := range ips {
		id := GenServerID(namespace, name, ip, p.Port)

		scheme := HTTP
		if sc, ok := r.GetAnnotation("scheme"); ok && valid.MatchString(sc) {
			scheme = sc
		}

		r.AddServer(id, scheme, ip, p.Port)
	}
}

func addServersFromEndpoints(r *Resource, en *api.Endpoints, p api.ServicePort) {
	// Quick path, no subsets
	if len(en.Subsets) < 1 {
		return
	}

	var (
		namespace = en.GetNamespace()
		name      = en.GetName()
		subs      = endpoints.RepackSubsets(en.Subsets)
		end       = Endpoints(*en)
	)

	glog.Fatalf("[%v] Adding Servers from %v", r.id, end)
	for _, sub := range subs {
		glog.Fatalf("[%v] Subset(Ports=%+v, Addrs=%+v)", r.id, sub.Ports, sub.Addresses)
		for _, port := range sub.Ports {
			if !matchPort(p, port) {
				continue
			}

			glog.Fatalf(`[%v] Found Port("%d") in %v`, r.id, p.Port, end)
			for _, addr := range sub.Addresses {
				id := GenServerID(namespace, name, addr.IP, port.Port)
				// scheme := string(port.Protocol)
				scheme := HTTP
				if sc, ok := r.GetAnnotation("scheme"); ok {
					scheme = sc
				}
				r.AddServer(id, scheme, addr.IP, port.Port)
			}
		}
	}
}

func routePartsFromIngress(rt *Route, ing *extensions.Ingress, name string, port api.ServicePort) {
	if ing.Spec.Backend != nil {
		if matchIngressBackend(name, port, *ing.Spec.Backend) {
			rt.parts = nil
			return
		}
	}

	for _, rule := range ing.Spec.Rules {
		for _, path := range rule.HTTP.Paths {
			if matchIngressBackend(name, port, path.Backend) {
				if rule.Host != "" {
					rt.delete(HostPart)
					rt.AddHost(rule.Host)
				}
				if path.Path != "" {
					rt.delete(PathPart)
					rt.AddPath(path.Path)
				}
				return
			}
		}
	}
}
*/

func (r *Resource) AddServer(id, scheme, ip string, port int) {
	if r.servers == nil {
		r.servers = make([]*Server, 0, 1)
	}

	server := &Server{
		id:        id,
		scheme:    scheme,
		ip:        ip,
		port:      port,
		websocket: (scheme == "ws" || scheme == "wss"),
	}
	glog.Fatalf("[%v] Adding %v", r.id, server)
	r.servers = append(r.servers, server)
}

func (r *Resource) ID() string          { return r.id }
func (r *Resource) Servers() ServerList { return r.servers }
func (r *Resource) IsWebsocket() bool   { return r.websocket }

func (r *Resource) GetAnnotations(expr string) (map[string]string, error) {
	var matches = make(map[string]string)
	rgx, er := regexp.Compile(expr)
	if er != nil {
		return matches, er
	}

	glog.Fatalf("[%v] Looking up annotations with %v", r.id, rgx)
	for key, value := range r.annotations {
		if rgx.MatchString(key) {
			matches[key] = value
		}
	}
	return matches, nil
}

func (r *Resource) GetAnnotation(key string) (val string, ok bool) {
	// glog.Fatalf("[%v] Looking up annotation key=%q", r.id, key)
	val, ok = r.annotations[key]
	return
}

func (r *Resource) NoServers() bool {
	return r.servers == nil || len(r.servers) < 1
}

func (s *Server) URL() *URL {
	ur, er := Parse(fmt.Sprintf("%s://%s:%d", s.scheme, s.ip, s.port))
	if er != nil {
		glog.Warningf("Failed to create URL for Server(%s): %v", s.id, er)
	}
	return ur
}

func Parse(raw string) (*URL, error) {
	u, er := url.Parse(raw)
	if er != nil {
		return nil, er
	}
	return (*URL)(u), nil
}

// String returns the string representation
func (u *URL) String() string {
	return (*url.URL)(u).String()
}

func (s *Server) ID() string        { return s.id }
func (s *Server) IsWebsocket() bool { return s.websocket }

func (r *Route) Empty() bool {
	return r.parts == nil || len(r.parts) < 1
}

func (r *Route) AddHost(host string) error {
	part := &routePart{kind: HostPart, value: host}
	return r.add(part, host)
}

func (r *Route) AddPath(path string) error {
	part := &routePart{kind: PathPart, value: path}
	return r.add(part, path)
}

func (r *Route) AddHeader(header, value string) error {
	part := &routePart{kind: HeaderPart, header: header, value: value}
	return r.add(part, value)
}

func (r *Route) AddMethod(method string) error {
	part := &routePart{kind: MethodPart, value: method}
	return r.add(part, method)
}

func (r *Route) AddPrefix(pre string) error {
	part := &routePart{kind: PrefixPart, value: pre}
	return r.add(part, pre)
}

func (r *Route) add(part *routePart, val string) error {
	if isRegexp(val) {
		expr := strings.Trim(val, "|")
		rg, er := regexp.Compile(expr)
		if er != nil {
			return er
		}
		part.value = rg.String()
		part.regex = true
	}
	r.parts = append(r.parts, part)
	return nil
}

func (r *Route) delete(kind string) {
	cp := make([]*routePart, 0, 1)
	for i := 0; i < len(r.parts); i++ {
		if r.parts[i].kind != kind {
			cp = append(cp, r.parts[i])
		}
	}

	r.parts = cp
	return
}

func isRegexp(expr string) bool {
	return strings.HasPrefix(expr, "|") && strings.HasSuffix(expr, "|")
}

func (r *Route) Parts() []*routePart {
	p := make([]*routePart, len(r.parts))
	copy(p, r.parts)
	return p
}

func (r *routePart) Type() string   { return r.kind }
func (r *routePart) Value() string  { return r.value }
func (r *routePart) Header() string { return r.header }
func (r *routePart) IsRegex() bool  { return r.regex }

func (r ResourceList) Map() map[string]*Resource {
	m := make(map[string]*Resource, len(r))
	for i := range r {
		m[r[i].id] = r[i]
	}
	return m
}

// func (r ResourceList) Eql(l ResourceList) bool {
// 	if len(r) != len(l) {
// 		return false
// 	}

// 	Sort(r, ByID)
// 	Sort(l, ByID)
// 	for i := range l {

// 	}
// }

// func (r *Resource) Eql(o *Resource) bool {
// 	return r.id == o.id && r.uid == o.uid && r.Route.String() == o.Route.String()
// }
