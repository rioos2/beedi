/* Copyright (c) 2018 Rio Advancement Inc. */

package prober

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	events "gitlab.com/rioos/beedi/pkg/nodelet/events"
	"gitlab.com/rioos/beedi/pkg/nodelet/prober/results"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/probe"
	execprobe "gitlab.com/rioos/beedi/pkg/probe/exec"
	httprobe "gitlab.com/rioos/beedi/pkg/probe/http"
	tcprobe "gitlab.com/rioos/beedi/pkg/probe/tcp"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"

	"github.com/golang/glog"
)

const maxProbeRetries = 3

// Prober helps to check the liveness/readiness of a container.
type prober struct {
	exec   execprobe.ExecProber
	http   httprobe.HTTPProber
	tcp    tcprobe.TCPProber
	runner rioruntime.ContainerCommandRunner

	refManager *rioruntime.RefManager
	recorder   record.EventRecorder
}

// NewProber creates a Prober, it takes a command runner and
// several container info managers.
func newProber(
	runner rioruntime.ContainerCommandRunner,
	refManager *rioruntime.RefManager,
	recorder record.EventRecorder) *prober {

	return &prober{
		exec:       execprobe.New(),
		http:       httprobe.New(),
		tcp:        tcprobe.New(),
		runner:     runner,
		refManager: refManager,
		recorder:   recorder,
	}
}

func findAssemblyIPaddress(subsets v1.EndpointSubset) string {
	var assemblyIP string
	for _, endpoint := range subsets.Addresses {
		assemblyIP = endpoint.IP
	}
	glog.V(4).Info("---- address -----")
	glog.V(4).Info(assemblyIP)
	glog.V(4).Info("---- address -----")
	return assemblyIP
}

// probe probes the container.
func (pb *prober) probe(probeType probeType, assembly *v1.Assembly, status *v1.AssemblyStatus, instanceID rioruntime.InstanceID) (results.Result, error) {
	glog.V(4).Info("**** prober probe *****")
	plan := assembly.GetPlanFactory()
	var probeSpec *v1.Probe
	switch probeType {
	case readiness:
		probeSpec = plan.Lifecycle.ReadinessProbe
	default:
		return results.Failure, fmt.Errorf("Unknown probe type: %q", probeType)
	}

	ctrName := fmt.Sprintf("%s:%s", format.Assembly(assembly), assembly.Name)
	if probeSpec == nil {
		glog.Warningf("%s probe for %s is nil", probeType, ctrName)
		return results.Success, nil
	}

	glog.V(4).Info("---- prober value ----")
	glog.V(4).Info(instanceID)
	glog.V(4).Info(maxProbeRetries)
	glog.V(4).Info("---- prober value ----")
	glog.V(4).Info("**** calling prober runProbeWithRetries *****")
	result, output, err := pb.runProbeWithRetries(probeSpec, assembly, status, instanceID, maxProbeRetries)
	if err != nil || result != probe.Success {
		glog.V(4).Info("**** result error *****")
		// Probe failed in one way or another.
		ref, hasRef := pb.refManager.GetRef(instanceID)
		if !hasRef {
			glog.Warningf("No ref for assembly %q (%s)", instanceID.String(), ctrName)
		}
		if err != nil {
			glog.V(1).Infof("%s probe for %q errored: %v", probeType, ctrName, err)
			if hasRef {
				pb.recorder.Eventf(events.ToObjectReference(ref), v1.EventTypeWarning, events.ContainerUnhealthy, "%s probe errored: %v", probeType, err)
			}
		} else { // result != probe.Success
			glog.V(1).Infof("%s probe for %q failed (%v): %s", probeType, ctrName, result, output)
			if hasRef {
				pb.recorder.Eventf(events.ToObjectReference(ref), v1.EventTypeWarning, events.ContainerUnhealthy, "%s probe failed: %s", probeType, output)
			}
		}
		return results.Failure, err
	}
	glog.V(4).Info("**** result success *****")
	glog.V(3).Infof("%s probe for %q succeeded", probeType, ctrName)
	return results.Success, nil
}

// runProbeWithRetries tries to probe the container in a finite loop, it returns the last result
// if it never succeeds.
func (pb *prober) runProbeWithRetries(p *v1.Probe, assembly *v1.Assembly, status *v1.AssemblyStatus, instanceID rioruntime.InstanceID, retries int) (probe.Result, string, error) {
	glog.V(4).Info("**** prober runProbeWithRetries *****")
	var err error
	var result probe.Result
	var output string
	for i := 0; i < retries; i++ {
		glog.V(4).Info("**** calling prober runProbe *****")
		result, output, err = pb.runProbe(p, assembly, status, instanceID)
		if err == nil {
			return result, output, nil
		}
		glog.V(4).Info("-------------result-----------------------")
		glog.V(4).Info(result)
		glog.V(4).Info(output)
		glog.V(4).Info(err)
		glog.V(4).Info("-------------result-----------------------")
	}
	return result, output, err
}

// buildHeaderMap takes a list of HTTPHeader <name, value> string
// pairs and returns a populated string->[]string http.Header map.
func buildHeader(headerList map[string]string) http.Header {
	headers := make(http.Header)
	for name, value := range headerList {
		headers[name] = append(headers[name], value)
	}
	return headers
}

func (pb *prober) runProbe(p *v1.Probe, assembly *v1.Assembly, status *v1.AssemblyStatus, instanceID rioruntime.InstanceID) (probe.Result, string, error) {
	glog.V(4).Info("**** prober runProbe *****")
	timeout := time.Duration(TimeoutSeconds) * time.Second
	assemblyIP := findAssemblyIPaddress(assembly.Spec.Endpoints.Subsets)
	if len(p.Command) != 0 {
		glog.V(4).Infof("Exec-Probe Assembly: %v, Command: %v", assembly, p.Command)
		command := rioruntime.ExpandContainerCommandOnlyStatic(p.Command, p.Env)
		return pb.exec.Probe(pb.newExecInContainer(instanceID, command, timeout))
	}
	if p.HTTPGet != nil {
		glog.V(4).Info("**** prober runProbe HTTPGet *****")
		scheme := strings.ToLower(string(p.HTTPGet.Scheme))
		host := p.HTTPGet.Host
		if host == "" {
			host = assemblyIP
		}
		port := p.HTTPGet.Port
		path := p.HTTPGet.Path
		glog.V(4).Infof("HTTP-Probe Host: %v://%v, Port: %v, Path: %v", scheme, host, port, path)
		url := formatURL(scheme, host, port, path)
		glog.V(4).Info("**** prober runProbe url *****")
		glog.V(4).Info(url)
		glog.V(4).Info("**** prober runProbe url *****")
		headers := buildHeader(p.HTTPHeaders)
		glog.V(4).Infof("HTTP-Probe Headers: %v", headers)
		return pb.http.Probe(url, headers, timeout)
	}
	if p.TCPSocket != nil {
		port := p.TCPSocket.Port
		host := p.TCPSocket.Host
		if host == "" {
			host = assemblyIP
		}
		glog.V(4).Infof("TCP-Probe Host: %v, Port: %v, Timeout: %v", host, port, timeout)
		return pb.tcp.Probe(host, port, timeout)
	}
	glog.Warningf("Failed to find probe builder for assembly: %v", assembly)
	return probe.Unknown, "", fmt.Errorf("Missing probe handler for %s:%s", format.Assembly(assembly), assembly.Name)
}

// formatURL formats a URL from args.  For testability.
func formatURL(scheme string, host string, port string, path string) *url.URL {
	u, err := url.Parse(path)
	// Something is busted with the path, but it's too late to reject it. Pass it along as is.
	if err != nil {
		u = &url.URL{
			Path: path,
		}
	}
	u.Scheme = scheme
	u.Host = net.JoinHostPort(host, port)
	return u
}

type execInContainer struct {
	// run executes a command in a container. Combined stdout and stderr output is always returned. An
	// error is returned if one occurred.
	run func() ([]byte, error)
}

func (pb *prober) newExecInContainer(instanceID rioruntime.InstanceID, cmd []string, timeout time.Duration) exec.Cmd {
	return execInContainer{func() ([]byte, error) {
		return pb.runner.RunInContainer(instanceID, cmd, timeout)
	}}
}

func (eic execInContainer) Run() error {
	return fmt.Errorf("unimplemented")
}

func (eic execInContainer) CombinedOutput() ([]byte, error) {
	return eic.run()
}

func (eic execInContainer) Output() ([]byte, error) {
	return nil, fmt.Errorf("unimplemented")
}

func (eic execInContainer) SetDir(dir string) {
	//unimplemented
}

func (eic execInContainer) SetStdin(in io.Reader) {
	//unimplemented
}

func (eic execInContainer) SetStdout(out io.Writer) {
	//unimplemented
}

func (eic execInContainer) SetStderr(out io.Writer) {
	//unimplemented
}

func (eic execInContainer) Stop() {
	//unimplemented
}
