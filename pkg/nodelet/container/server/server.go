/* Copyright (c) 2018 Rio Advancement Inc. */

package server

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/pprof"
	"net/url"
	"reflect"
	goruntime "runtime"
	"strconv"
	"strings"
	"time"

	restful "github.com/emicklei/go-restful"
	"github.com/golang/glog"
	cadvisorapi "github.com/google/cadvisor/info/v1"
	cadvisorapiv2 "github.com/google/cadvisor/info/v2"
	"github.com/prometheus/client_golang/prometheus"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/api/v1/validation"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/cm"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server/portforward"
	remotecommandserver "gitlab.com/rioos/beedi/pkg/nodelet/container/server/remotecommand"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server/stats"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server/streaming"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/util/configz"
	"gitlab.com/rioos/beedi/pkg/util/limitwriter"
	"gitlab.com/rioos/beedi/pkg/volume"
	apierrs "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	remotecommandconsts "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/remotecommand"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authentication/authenticator"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authorization/authorizer"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/healthz"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/httplog"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/flushwriter"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/remotecommand"
)

const (
	metricsPath = "/metrics"
	specPath    = "/spec/"
	statsPath   = "/stats/"
	logsPath    = "/logs/"
)

// Server is a http.Handler which exposes nodelet functionality over HTTP.
type Server struct {
	auth             AuthInterface
	host             HostInterface
	restfulCont      containerInterface
	resourceAnalyzer stats.ResourceAnalyzer
	runtime          riocontainer.Containers
}

type TLSOptions struct {
	Config   *tls.Config
	CertFile string
	KeyFile  string
}

// containerInterface defines the restful.Container functions used on the root container
type containerInterface interface {
	Add(service *restful.WebService) *restful.Container
	Handle(path string, handler http.Handler)
	Filter(filter restful.FilterFunction)
	ServeHTTP(w http.ResponseWriter, r *http.Request)
	RegisteredWebServices() []*restful.WebService

	// RegisteredHandlePaths returns the paths of handlers registered directly with the container (non-web-services)
	// Used to test filters are being applied on non-web-service handlers
	RegisteredHandlePaths() []string
}

// filteringContainer delegates all Handle(...) calls to Container.HandleWithFilter(...),
// so we can ensure restful.FilterFunctions are used for all handlers
type filteringContainer struct {
	*restful.Container
	registeredHandlePaths []string
}

func (a *filteringContainer) Handle(path string, handler http.Handler) {
	a.HandleWithFilter(path, handler)
	a.registeredHandlePaths = append(a.registeredHandlePaths, path)
}
func (a *filteringContainer) RegisteredHandlePaths() []string {
	return a.registeredHandlePaths
}

// ListenAndServeNodeletServer initializes a server to respond to HTTP network requests on the Nodelet.
func ListenAndServeNodeletServer(
	host HostInterface,
	resourceAnalyzer stats.ResourceAnalyzer,
	address net.IP,
	port uint,
	tlsOptions *TLSOptions,
	auth AuthInterface,
	enableDebuggingHandlers,
	enableContentionProfiling bool,
	runtime riocontainer.Containers,
	criHandler http.Handler) {
	glog.Infof("Starting to listen on %s:%d", address, port)
	handler := NewServer(host, resourceAnalyzer, auth, enableDebuggingHandlers, enableContentionProfiling, runtime, criHandler)
	s := &http.Server{
		Addr:           net.JoinHostPort(address.String(), strconv.FormatUint(uint64(port), 10)),
		Handler:        &handler,
		MaxHeaderBytes: 1 << 20,
	}

	// TODO: RioOS TLS config open with right security
	// TODO: MVIJ Open secrure after upgrate prometheus
	tlsOptions = nil
	if tlsOptions != nil {
		s.TLSConfig = tlsOptions.Config
		glog.V(4).Infof("Listen server (https://%s) TLS certFile (%s) ", s.Addr, tlsOptions.CertFile)
		glog.V(4).Infof("Listen server (https://%s) TLS key file (%s) ", s.Addr, tlsOptions.KeyFile)
		// Passing empty strings as the cert and key files means no
		// cert/keys are specified and GetCertificate in the TLSConfig
		// should be called instead.
		glog.Fatal(s.ListenAndServeTLS(tlsOptions.CertFile, tlsOptions.KeyFile))
	} else {
		glog.Fatal(s.ListenAndServe())
	}
}

// AuthInterface contains all methods required by the auth filters
type AuthInterface interface {
	authenticator.Request
	authorizer.RequestAttributesGetter
	authorizer.Authorizer
}

// HostInterface contains all the nodelet methods required by the server.
// For testability.
type HostInterface interface {
	GetContainerInfo(assemblyFullName string, uid string, containerName string, req *cadvisorapi.ContainerInfoRequest) (*cadvisorapi.ContainerInfo, error)
	GetContainerInfoV2(name string, options cadvisorapiv2.RequestOptions) (map[string]cadvisorapiv2.ContainerInfo, error)
	GetRawContainerInfo(containerName string, req *cadvisorapi.ContainerInfoRequest, subcontainers bool) (map[string]*cadvisorapi.ContainerInfo, error)
	GetCachedMachineInfo() (*cadvisorapi.MachineInfo, error)
	GetAssemblys() []*v1.Assembly
	GetRunningAssemblys() ([]*v1.Assembly, error)
	GetAssemblyByName(account, assemblyName string) (*v1.Assembly, bool)
	GetAssemblyByUID(uid string) (*v1.Assembly, bool)
	RunInContainer(name string, uid string, container string, cmd []string) ([]byte, error)
	ExecInContainer(name string, uid string, container string, cmd []string, in io.Reader, out, err io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize, timeout time.Duration) error
	AttachContainer(name string, uid string, container string, in io.Reader, out, err io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize) error
	GetNodeletContainerLogs(assemblyFullName, containerName string, logOptions *v1.AssemblyLogOptions, stdout, stderr io.Writer) error
	ServeLogs(w http.ResponseWriter, req *http.Request)
	PortForward(name string, uid string, port int32, stream io.ReadWriteCloser) error
	StreamingConnectionIdleTimeout() time.Duration
	ResyncInterval() time.Duration
	GetHostname() string
	GetNode() (*v1.Node, error)
	GetNodeConfig() cm.NodeConfig
	LatestLoopEntryTime() time.Time
	ImagesFsInfo() (cadvisorapiv2.FsInfo, error)
	RootFsInfo() (cadvisorapiv2.FsInfo, error)
	ListVolumesForAssembly(assemblyUID string) (map[string]volume.Volume, bool)
	GetExec(assemblyFullName string, assemblyUID string, containerName string, cmd []string, streamOpts remotecommandserver.Options) (*url.URL, error)
	GetAttach(assemblyFullName string, assemblyUID string, containerName string, streamOpts remotecommandserver.Options) (*url.URL, error)
	GetPortForward(assemblyName, accountID string, assemblyUID string, portForwardOpts portforward.V4Options) (*url.URL, error)
}

// NewServer initializes and configures a nodelet.Server object to handle HTTP requests.
func NewServer(
	host HostInterface,
	resourceAnalyzer stats.ResourceAnalyzer,
	auth AuthInterface,
	enableDebuggingHandlers,
	enableContentionProfiling bool,
	runtime riocontainer.Containers,
	criHandler http.Handler) Server {
	server := Server{
		host:             host,
		resourceAnalyzer: resourceAnalyzer,
		auth:             auth,
		restfulCont:      &filteringContainer{Container: restful.NewContainer()},
		runtime:          runtime,
	}
	if auth != nil {
		server.InstallAuthFilter()
	}
	server.InstallDefaultHandlers()
	if enableDebuggingHandlers {
		server.InstallDebuggingHandlers(criHandler)
		if enableContentionProfiling {
			goruntime.SetBlockProfileRate(1)
		}
	}
	return server
}

// InstallAuthFilter installs authentication filters with the restful Container.
func (s *Server) InstallAuthFilter() {
	s.restfulCont.Filter(func(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
		// Authenticate
		u, ok, err := s.auth.AuthenticateRequest(req.Request)
		if err != nil {
			glog.Errorf("Unable to authenticate the request due to an error: %v", err)
			resp.WriteErrorString(http.StatusUnauthorized, "Unauthorized")
			return
		}
		if !ok {
			resp.WriteErrorString(http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Get authorization attributes
		attrs := s.auth.GetRequestAttributes(u, req.Request)

		// Authorize
		authorized, _, err := s.auth.Authorize(attrs)
		if err != nil {
			msg := fmt.Sprintf("Authorization error (user=%s, verb=%s, resource=%s, subresource=%s)", u.GetName(), attrs.GetVerb(), attrs.GetResource(), attrs.GetSubresource())
			glog.Errorf(msg, err)
			resp.WriteErrorString(http.StatusInternalServerError, msg)
			return
		}
		if !authorized {
			msg := fmt.Sprintf("Forbidden (user=%s, verb=%s, resource=%s, subresource=%s)", u.GetName(), attrs.GetVerb(), attrs.GetResource(), attrs.GetSubresource())
			glog.V(2).Info(msg)
			resp.WriteErrorString(http.StatusForbidden, msg)
			return
		}

		// Continue
		chain.ProcessFilter(req, resp)
	})
}

// InstallDefaultHandlers registers the default set of supported HTTP request
// patterns with the restful Container.
func (s *Server) InstallDefaultHandlers() {
	healthz.InstallHandler(s.restfulCont,
		healthz.PingHealthz,
		healthz.NamedCheck("syncloop", s.syncLoopHealthCheck),
	)
	ws := new(restful.WebService)
	ws.
		Path("/assemblys").
		Produces(restful.MIME_JSON)
	ws.Route(ws.GET("").
		To(s.getAssemblys).
		Operation("getAssemblys"))
	s.restfulCont.Add(ws)

	s.restfulCont.Add(stats.CreateHandlers(statsPath, s.host, s.resourceAnalyzer))
	s.restfulCont.Handle(metricsPath, prometheus.Handler())

	ws = new(restful.WebService)
	ws.
		Path(specPath).
		Produces(restful.MIME_JSON)
	ws.Route(ws.GET("").
		To(s.getSpec).
		Operation("getSpec").
		Writes(cadvisorapi.MachineInfo{}))
	s.restfulCont.Add(ws)
}

const pprofBasePath = "/debug/pprof/"

// InstallDebuggingHandlers registers the HTTP request patterns that serve logs or run commands/containers
func (s *Server) InstallDebuggingHandlers(criHandler http.Handler) {
	glog.Infof("Adding debug handlers to nodelet server.")

	ws := new(restful.WebService)
	ws.
		Path("/run/assemblys")
	ws.Route(ws.POST("/{assemblyID}").
		To(s.getRun).
		Operation("getRun"))
	ws.Route(ws.POST("/{assemblyID}/{containerName}").
		To(s.getRun).
		Operation("getRun"))
	s.restfulCont.Add(ws)

	ws = new(restful.WebService)
	ws.
		Path("/exec/accounts").
		Produces(restful.MIME_JSON)
	ws.Route(ws.GET("/{accountID}/assemblys/{assemblyID}").
		To(s.getExec).
		Operation("getExec"))
	ws.Route(ws.POST("/{assemblyID}").
		To(s.getExec).
		Operation("getExec"))
	ws.Route(ws.GET("/{assemblyID}/{containerName}").
		To(s.getExec).
		Operation("getExec"))
	ws.Route(ws.POST("/{assemblyID}/{containerName}").
		To(s.getExec).
		Operation("getExec"))
	s.restfulCont.Add(ws)

	ws = new(restful.WebService)
	ws.
		Path("/attach")
	ws.Route(ws.GET("/{accountID}/{assemblyID}/{containerName}").
		To(s.getAttach).
		Operation("getAttach"))
	ws.Route(ws.POST("/{accountID}/{assemblyID}/{containerName}").
		To(s.getAttach).
		Operation("getAttach"))
	ws.Route(ws.GET("/{accountID}/{assemblyID}/{uid}/{containerName}").
		To(s.getAttach).
		Operation("getAttach"))
	ws.Route(ws.POST("/{accountID}/{assemblyID}/{uid}/{containerName}").
		To(s.getAttach).
		Operation("getAttach"))
	s.restfulCont.Add(ws)

	ws = new(restful.WebService)
	ws.
		Path("/portForward")
	ws.Route(ws.GET("/{accountID}/{assemblyID}").
		To(s.getPortForward).
		Operation("getPortForward"))
	ws.Route(ws.POST("/{accountID}/{assemblyID}").
		To(s.getPortForward).
		Operation("getPortForward"))
	ws.Route(ws.GET("/{accountID}/{assemblyID}/{uid}").
		To(s.getPortForward).
		Operation("getPortForward"))
	ws.Route(ws.POST("/{accountID}/{assemblyID}/{uid}").
		To(s.getPortForward).
		Operation("getPortForward"))
	s.restfulCont.Add(ws)

	ws = new(restful.WebService)
	ws.
		Path(logsPath)
	ws.Route(ws.GET("").
		To(s.getLogs).
		Operation("getLogs"))
	ws.Route(ws.GET("/{logpath:*}").
		To(s.getLogs).
		Operation("getLogs").
		Param(ws.PathParameter("logpath", "path to the log").DataType("string")))
	s.restfulCont.Add(ws)

	ws = new(restful.WebService)
	ws.
		Path("/containerLogs")
	ws.Route(ws.GET("/{assemblyID}/{containerName}").
		To(s.getContainerLogs).
		Operation("getContainerLogs"))
	s.restfulCont.Add(ws)

	configz.InstallHandler(s.restfulCont)

	handlePprofEndpoint := func(req *restful.Request, resp *restful.Response) {
		name := strings.TrimPrefix(req.Request.URL.Path, pprofBasePath)
		switch name {
		case "profile":
			pprof.Profile(resp, req.Request)
		case "symbol":
			pprof.Symbol(resp, req.Request)
		case "cmdline":
			pprof.Cmdline(resp, req.Request)
		case "trace":
			pprof.Trace(resp, req.Request)
		default:
			pprof.Index(resp, req.Request)
		}
	}

	// Setup pprof handlers.
	ws = new(restful.WebService).Path(pprofBasePath)
	ws.Route(ws.GET("/{subpath:*}").To(func(req *restful.Request, resp *restful.Response) {
		handlePprofEndpoint(req, resp)
	})).Doc("pprof endpoint")
	s.restfulCont.Add(ws)

	// The /runningassemblys endpoint is used for testing only.
	ws = new(restful.WebService)
	ws.
		Path("/runningassemblys/").
		Produces(restful.MIME_JSON)
	ws.Route(ws.GET("").
		To(s.getRunningAssemblys).
		Operation("getRunningAssemblys"))
	s.restfulCont.Add(ws)

	if criHandler != nil {
		s.restfulCont.Handle("/cri/", criHandler)
	}
}

// Checks if nodelet's sync loop  that updates containers is working.
func (s *Server) syncLoopHealthCheck(req *http.Request) error {
	duration := s.host.ResyncInterval() * 2
	minDuration := time.Minute * 5
	if duration < minDuration {
		duration = minDuration
	}
	enterLoopTime := s.host.LatestLoopEntryTime()
	if !enterLoopTime.IsZero() && time.Now().After(enterLoopTime.Add(duration)) {
		return fmt.Errorf("sync Loop took longer than expected")
	}
	return nil
}

// getContainerLogs handles containerLogs request against the Nodelet
func (s *Server) getContainerLogs(request *restful.Request, response *restful.Response) {
	accountID := request.PathParameter("accountID")
	assemblyID := request.PathParameter("assemblyID")
	containerName := request.PathParameter("containerName")

	if len(assemblyID) == 0 {
		// TODO: Why return JSON when the rest return plaintext errors?
		// TODO: Why return plaintext errors?
		response.WriteError(http.StatusBadRequest, fmt.Errorf(`{"message": "Missing assemblyID."}`))
		return
	}
	if len(containerName) == 0 {
		// TODO: Why return JSON when the rest return plaintext errors?
		response.WriteError(http.StatusBadRequest, fmt.Errorf(`{"message": "Missing container name."}`))
		return
	}
	if len(accountID) == 0 {
		// TODO: Why return JSON when the rest return plaintext errors?
		response.WriteError(http.StatusBadRequest, fmt.Errorf(`{"message": "Missing accountID."}`))
		return
	}

	query := request.Request.URL.Query()
	// backwards compatibility for the "tail" query parameter
	if tail := request.QueryParameter("tail"); len(tail) > 0 {
		query["tailLines"] = []string{tail}
		// "all" is the same as omitting tail
		if tail == "all" {
			delete(query, "tailLines")
		}
	}
	// container logs on the nodelet are locked to the v1 API version of AssemblyLogOptions
	logOptions := &v1.AssemblyLogOptions{}
	if err := api.ParameterCodec.DecodeParameters(query, v1.SchemeGroupVersion, logOptions); err != nil {
		response.WriteError(http.StatusBadRequest, fmt.Errorf(`{"message": "Unable to decode query."}`))
		return
	}
	logOptions.TypeMeta = metav1.TypeMeta{}
	if errs := validation.ValidateAssemblyLogOptions(logOptions); len(errs) > 0 {
		response.WriteError(apierrs.StatusUnprocessableEntity, fmt.Errorf(`{"message": "Invalid request."}`))
		return
	}

	assembly, ok := s.host.GetAssemblyByUID(assemblyID)
	if !ok {
		response.WriteError(http.StatusNotFound, fmt.Errorf("assembly %q does not exist\n", assemblyID))
		return
	}
	// Check if containerName is valid.
	containerExists := false
	if containerName == assembly.Name {
		containerExists = true
	}

	if !containerExists {
		response.WriteError(http.StatusNotFound, fmt.Errorf("container %q not found in assembly %q\n", containerName, assemblyID))
		return
	}

	if _, ok := response.ResponseWriter.(http.Flusher); !ok {
		response.WriteError(http.StatusInternalServerError, fmt.Errorf("unable to convert %v into http.Flusher, cannot show logs\n", reflect.TypeOf(response)))
		return
	}
	fw := flushwriter.Wrap(response.ResponseWriter)
	// Byte limit logic is already implemented in rioruntime. However, we still need this for
	// old runtime integration.
	// TODO(random-liu): Remove this once we switch to CRI integration.
	if logOptions.LimitBytes != nil {
		fw = limitwriter.New(fw, *logOptions.LimitBytes)
	}
	response.Header().Set("Transfer-Encoding", "chunked")
	if err := s.host.GetNodeletContainerLogs(riocontainer.GetAssemblyFullName(assembly), containerName, logOptions, fw, fw); err != nil {
		if err != limitwriter.ErrMaximumWrite {
			response.WriteError(http.StatusBadRequest, err)
		}
		return
	}
}

// encodeAssemblys creates an v1.AssemblyList object from assemblys and returns the encoded
// AssemblyList.
func encodeAssemblys(assemblys []*v1.Assembly) (data []byte, err error) {
	assemblyList := new(v1.AssemblyList)
	for _, assembly := range assemblys {
		assemblyList.Items = append(assemblyList.Items, *assembly)
	}
	// TODO: this needs to be parameterized to the nodelet, not hardcoded. Depends on Nodelet
	//   as API server refactor.
	// TODO: Locked to v1, needs to be made generic
	codec := api.Codecs.LegacyCodec(schema.GroupVersion{Group: v1.GroupName, Version: "v1"})
	return runtime.Encode(codec, assemblyList)
}

// getAssemblys returns a list of assemblys bound to the Nodelet and their spec.
func (s *Server) getAssemblys(request *restful.Request, response *restful.Response) {
	assemblys := s.host.GetAssemblys()
	data, err := encodeAssemblys(assemblys)
	if err != nil {
		response.WriteError(http.StatusInternalServerError, err)
		return
	}
	writeJsonResponse(response, data)
}

// getRunningAssemblys returns a list of assemblys running on Nodelet. The list is
// provided by the container runtime, and is different from the list returned
// by getAssemblys, which is a set of desired assemblys to run.
func (s *Server) getRunningAssemblys(request *restful.Request, response *restful.Response) {
	assemblys, err := s.host.GetRunningAssemblys()
	if err != nil {
		response.WriteError(http.StatusInternalServerError, err)
		return
	}
	data, err := encodeAssemblys(assemblys)
	if err != nil {
		response.WriteError(http.StatusInternalServerError, err)
		return
	}
	writeJsonResponse(response, data)
}

// getLogs handles logs requests against the Nodelet.
func (s *Server) getLogs(request *restful.Request, response *restful.Response) {
	s.host.ServeLogs(response, request.Request)
}

// getSpec handles spec requests against the Nodelet.
func (s *Server) getSpec(request *restful.Request, response *restful.Response) {
	info, err := s.host.GetCachedMachineInfo()
	if err != nil {
		response.WriteError(http.StatusInternalServerError, err)
		return
	}
	response.WriteEntity(info)
}

type execRequestParams struct {
	accountID     string
	assemblyName  string
	assemblyUID   string
	containerName string
	cmd           []string
}

func getExecRequestParams(req *restful.Request) execRequestParams {
	return execRequestParams{
		accountID:     req.PathParameter("accountID"),
		assemblyName:  req.PathParameter("assemblyID"),
		assemblyUID:   string(req.PathParameter("assemblyID")),
		containerName: req.PathParameter("containerName"),
		cmd:           req.Request.URL.Query()[api.ExecCommandParamm],
	}
}

type portForwardRequestParams struct {
	accountID    string
	assemblyName string
	assemblyUID  string
}

func getPortForwardRequestParams(req *restful.Request) portForwardRequestParams {
	return portForwardRequestParams{
		accountID:    req.PathParameter("accountID"),
		assemblyName: req.PathParameter("assemblyID"),
		assemblyUID:  string(req.PathParameter("uid")),
	}
}

// getAttach handles requests to attach to a container.
func (s *Server) getAttach(request *restful.Request, response *restful.Response) {
	params := getExecRequestParams(request)
	streamOpts, err := remotecommandserver.NewOptions(request.Request)
	if err != nil {
		utilruntime.HandleError(err)
		response.WriteError(http.StatusBadRequest, err)
		return
	}
	assembly, ok := s.host.GetAssemblyByUID(params.assemblyUID)
	if !ok {
		response.WriteError(http.StatusNotFound, fmt.Errorf("assembly does not exist"))
		return
	}

	assemblyFullName := riocontainer.GetAssemblyFullName(assembly)
	redirect, err := s.host.GetAttach(assemblyFullName, params.assemblyUID, params.containerName, *streamOpts)
	if err != nil {
		streaming.WriteError(err, response.ResponseWriter)
		return
	}
	if redirect != nil {
		http.Redirect(response.ResponseWriter, request.Request, redirect.String(), http.StatusFound)
		return
	}

	remotecommandserver.ServeAttach(response.ResponseWriter,
		request.Request,
		s.host,
		assemblyFullName,
		params.assemblyUID,
		params.containerName,
		streamOpts,
		s.host.StreamingConnectionIdleTimeout(),
		remotecommandconsts.DefaultStreamCreationTimeout,
		remotecommandconsts.SupportedStreamingProtocols)
}

type ExecResponse struct {
	Redirect string `json:"url"`
}

// getExec handles requests to run a command inside a container.
func (s *Server) getExec(request *restful.Request, response *restful.Response) {
	params := getExecRequestParams(request)
	streamOpts, err := remotecommandserver.NewOptions(request.Request)
	if err != nil {
		utilruntime.HandleError(err)
		response.WriteError(http.StatusBadRequest, err)
		return
	}
	assembly, ok := s.host.GetAssemblyByUID(params.assemblyUID)
	if !ok {
		response.WriteError(http.StatusNotFound, fmt.Errorf("assembly does not exist"))
		return
	}
	assemblyFullName := riocontainer.GetAssemblyFullName(assembly)
	params.cmd = []string{"/bin/sh", "-c", `TERM=xterm-256color; export TERM; [ -x /bin/bash ] && ([ -x /usr/bin/script ] && /usr/bin/script -q -c "/bin/bash" /dev/null || exec /bin/bash) || exec /bin/sh`}
	redirect, err := s.host.GetExec(assemblyFullName, params.assemblyUID, params.containerName, params.cmd, *streamOpts)
	if err != nil {
		streaming.WriteError(err, response.ResponseWriter)
		return
	}

	testStruct := ExecResponse{Redirect: redirect.String()}
	reqBodyBytes := new(bytes.Buffer)
	json.NewEncoder(reqBodyBytes).Encode(testStruct)

	data := reqBodyBytes.Bytes()
	writeJsonResponse(response, data)
	/*if redirect != nil {
		http.Redirect(response.ResponseWriter, request.Request, redirect.String(), http.StatusFound)
		return
	}
	remotecommandserver.ServeExec(response.ResponseWriter,
		request.Request,
		s.host,
		assemblyFullName,
		params.assemblyUID,
		params.containerName,
		params.cmd,
		streamOpts,
		s.host.StreamingConnectionIdleTimeout(),
		remotecommandconsts.DefaultStreamCreationTimeout,
		remotecommandconsts.SupportedStreamingProtocols)*/
}

// getRun handles requests to run a command inside a container.
func (s *Server) getRun(request *restful.Request, response *restful.Response) {
	params := getExecRequestParams(request)
	assembly, ok := s.host.GetAssemblyByUID(params.assemblyUID)
	if !ok {
		response.WriteError(http.StatusNotFound, fmt.Errorf("assembly does not exist"))
		return
	}

	// For legacy reasons, run uses different query param than exec.
	params.cmd = strings.Split(request.QueryParameter("cmd"), " ")
	data, err := s.host.RunInContainer(riocontainer.GetAssemblyFullName(assembly), params.assemblyUID, params.containerName, params.cmd)
	if err != nil {
		response.WriteError(http.StatusInternalServerError, err)
		return
	}
	writeJsonResponse(response, data)
}

// Derived from go-restful writeJSON.
func writeJsonResponse(response *restful.Response, data []byte) {
	if data == nil {
		response.WriteHeader(http.StatusOK)
		// do not write a nil representation
		return
	}
	response.Header().Set(restful.HEADER_ContentType, restful.MIME_JSON)
	response.WriteHeader(http.StatusOK)
	if _, err := response.Write(data); err != nil {
		glog.Errorf("Error writing response: %v", err)
	}
}

// getPortForward handles a new restful port forward request. It determines the
// assembly name and uid and then calls ServePortForward.
func (s *Server) getPortForward(request *restful.Request, response *restful.Response) {
	params := getPortForwardRequestParams(request)

	portForwardOptions, err := portforward.NewV4Options(request.Request)
	if err != nil {
		utilruntime.HandleError(err)
		response.WriteError(http.StatusBadRequest, err)
		return
	}
	assembly, ok := s.host.GetAssemblyByUID(params.assemblyUID)
	if !ok {
		response.WriteError(http.StatusNotFound, fmt.Errorf("assembly does not exist"))
		return
	}
	if len(params.assemblyUID) > 0 && assembly.Id != params.assemblyUID {
		response.WriteError(http.StatusNotFound, fmt.Errorf("assembly not found"))
		return
	}

	redirect, err := s.host.GetPortForward(assembly.Name, assembly.Namespace, assembly.Id, *portForwardOptions)
	if err != nil {
		streaming.WriteError(err, response.ResponseWriter)
		return
	}
	if redirect != nil {
		http.Redirect(response.ResponseWriter, request.Request, redirect.String(), http.StatusFound)
		return
	}

	portforward.ServePortForward(response.ResponseWriter,
		request.Request,
		s.host,
		riocontainer.GetAssemblyFullName(assembly),
		params.assemblyUID,
		portForwardOptions,
		s.host.StreamingConnectionIdleTimeout(),
		remotecommandconsts.DefaultStreamCreationTimeout,
		portforward.SupportedProtocols)
}

// ServeHTTP responds to HTTP requests on the Nodelet.
func (s *Server) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	defer httplog.NewLogged(req, &w).StacktraceWhen(
		httplog.StatusIsNot(
			http.StatusOK,
			http.StatusFound,
			http.StatusMovedPermanently,
			http.StatusTemporaryRedirect,
			http.StatusBadRequest,
			http.StatusNotFound,
			http.StatusSwitchingProtocols,
		),
	).Log()
	s.restfulCont.ServeHTTP(w, req)
}
