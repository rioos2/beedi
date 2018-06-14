// Copyright 2016 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package rioos

import (
	"fmt"

	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	"github.com/prometheus/common/model"
	"gitlab.com/rioos/beedi/prometheus/discovery/targetgroup"
	"gitlab.com/rioos/beedi/prometheus/util/strutil"
	"golang.org/x/net/context"
	"net"
	"reflect"
	"strconv"
	"strings"
	"time"
	//	"rioos/client-go/pkg/api"
	apiv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
)

// Assembly discovers new assembly targets.
type Assembly struct {
	informer   cache.SharedInformer
	store      cache.Store
	logger     log.Logger
	metricPort string
}

// NewAssembly creates a new assembly discovery.
func NewAssembly(l log.Logger, assemblys cache.SharedInformer, metricPort string) *Assembly {
	if l == nil {
		l = log.NewNopLogger()
	}
	return &Assembly{
		informer:   assemblys,
		store:      assemblys.GetStore(),
		logger:     l,
		metricPort: metricPort,
	}
}

// Run implements the TargetProvider interface.
func (p *Assembly) Run(ctx context.Context, ch chan<- []*targetgroup.Group) {
	level.Info(debug).Log("rioos", "assembly watcher starting....")
	level.Debug(p.logger).Log("msg", "initial assembly discovery service", "name", "assembly")
	// Send full initial set of assembly targets.
	var initial []*targetgroup.Group
	for _, o := range p.store.List() {
		as := o.(*apiv1.Assembly)
		if !as.IsMachine(as.Metadata[apiv1.RioOSPlanName]) {
			level.Info(debug).Log("rioos", "Skip other than machines assemblys")
			continue
		}
		tg := p.buildAssembly(as)
		initial = append(initial, tg)

		level.Debug(p.logger).Log("msg", "initial assembly", "tg", fmt.Sprintf("%#v", tg))
	}
	select {
	case <-ctx.Done():
		return
	case ch <- initial:
	}

	// Send target groups for assembly updates.
	send := func(tg *targetgroup.Group) {
		level.Debug(p.logger).Log("msg", "assembly update", "tg", fmt.Sprintf("%#v", tg))
		select {
		case <-ctx.Done():
		case ch <- []*targetgroup.Group{tg}:
		}
	}
	p.informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: func(o interface{}) {
			eventCount.WithLabelValues("assembly", "add").Inc()
			assembly, err := convertToAssembly(o)
			if err != nil {
				level.Error(p.logger).Log("msg", "converting to Assembly object failed", "err", err)
				return
			}
			level.Info(debug).Log("rioos", "Proceed only on machines")
			if assembly.IsMachine(assembly.Metadata[apiv1.RioOSPlanName]) {
				send(p.buildAssembly(assembly))
			}
		},
		DeleteFunc: func(o interface{}) {
			eventCount.WithLabelValues("assembly", "delete").Inc()

			assembly, err := convertToAssembly(o)
			if err != nil {
				level.Error(p.logger).Log("msg", "converting to Assembly object failed", "err", err)
				return
			}
			send(&targetgroup.Group{Source: assemblySource(assembly)})
		},
		UpdateFunc: func(_, o interface{}) {
			eventCount.WithLabelValues("assembly", "update").Inc()

			assembly, err := convertToAssembly(o)
			if err != nil {
				level.Error(p.logger).Log("msg", "converting to Assembly object failed", "err", err)
				return
			}
			send(p.buildAssembly(assembly))
		},
	})

	// Block until the target provider is explicitly canceled.
	<-ctx.Done()
}

func convertToAssembly(o interface{}) (*apiv1.Assembly, error) {
	assembly, ok := o.(*apiv1.Assembly)
	if ok {
		return assembly, nil
	}

	deletedState, ok := o.(cache.DeletedFinalStateUnknown)
	if !ok {
		return nil, fmt.Errorf("Received unexpected object: %v", o)
	}
	assembly, ok = deletedState.Obj.(*apiv1.Assembly)
	if !ok {
		return nil, fmt.Errorf("DeletedFinalStateUnknown contained non-Assembly object: %v", deletedState.Obj)
	}
	return assembly, nil
}

const (
	assemblyIdLabel                    = metaLabelPrefix + "assembly_id"
	assemblyGroupLabel                 = metaLabelPrefix + "group"
	assemblyOsNameLabel                = metaLabelPrefix + "os_name"
	assemblyFactoryIdLabel             = metaLabelPrefix + "assemblyfactory_id"
	assemblyIPLabel                    = metaLabelPrefix + "assembly_ip"
	assemblyContainerNameLabel         = metaLabelPrefix + "assembly_container_name"
	assemblyContainerPortNameLabel     = metaLabelPrefix + "assembly_container_port_name"
	assemblyContainerPortNumberLabel   = metaLabelPrefix + "assembly_container_port_number"
	assemblyContainerPortProtocolLabel = metaLabelPrefix + "assembly_container_port_protocol"
	assemblyReadyLabel                 = metaLabelPrefix + "assembly_ready"
	assemblyLabelPrefix                = metaLabelPrefix + "assembly_label_"
	assemblyAnnotationPrefix           = metaLabelPrefix + "assembly_annotation_"
	assemblyNodeNameLabel              = metaLabelPrefix + "assembly_node_name"
	assemblyHostIPLabel                = metaLabelPrefix + "assembly_host_ip"
)

func assemblyLabels(assembly *apiv1.Assembly, port string) model.LabelSet {
	//endpoints := apiv1.Endpoints{}
	//if(!IsEmpty(assembly.Spec.Endpoints)) {
	//	endpoints = assembly.Spec.Endpoints
	//}

	ls := model.LabelSet{
		assemblyIdLabel:        lv(assembly.Id),
		assemblyIPLabel:        lv(getAvailableIp(assembly.Spec.Endpoints, port)),
		assemblyFactoryIdLabel: lv(assembly.ParentId()),
		assemblyOsNameLabel:    lv(assembly.GetImageName(assembly.Metadata[apiv1.RioOSPlanName])),
		assemblyGroupLabel:     lv(assembly.ObjectMeta.Name),
		assemblyReadyLabel:     assemblyReady(assembly),
		//	assemblyHostIPLabel:    lv(assembly.Status.HostIP),
	}

	for k, v := range assembly.Labels {
		ln := strutil.SanitizeLabelName(assemblyLabelPrefix + k)
		ls[model.LabelName(ln)] = lv(v)
	}

	for k, v := range assembly.Annotations {
		ln := strutil.SanitizeLabelName(assemblyAnnotationPrefix + k)
		ls[model.LabelName(ln)] = lv(v)
	}

	return ls
}

func (p *Assembly) buildAssembly(assembly *apiv1.Assembly) *targetgroup.Group {

	tg := &targetgroup.Group{
		Source: assemblySource(assembly),
	}
	tg.Labels = assemblyLabels(assembly, p.metricPort)
	tg.Labels[namespaceLabel] = lv(assembly.ObjectMeta.Namespace)

	//endpoints := apiv1.Endpoints{}
	//if(!IsEmpty(assembly.Spec.Endpoints)) {
	//	endpoints = assembly.Spec.Endpoints
	//}

	addr := getAvailableIp(assembly.Spec.Endpoints, p.metricPort)
	port, _ := strconv.ParseInt(p.metricPort, 10, 64)
	addr = net.JoinHostPort(addr, strconv.FormatInt(int64(port), 10))

	//addr = net.JoinHostPort(addr, strconv.FormatInt(int64(assembly.Port), 10))

	t := model.LabelSet{
		model.AddressLabel: lv(addr),
	}
	tg.Targets = append(tg.Targets, t)

	return tg
}

func assemblySource(assembly *apiv1.Assembly) string {
	return "assembly/" + assembly.ObjectMeta.Namespace + "/" + assembly.Name
}

func parserGroupName(name string) string {
	return strings.Split(name, "_")[2]
}

func assemblyReady(assembly *apiv1.Assembly) model.LabelValue {
	for _, cond := range assembly.Status.Conditions {
		if cond.ConditionType == apiv1.AssemblyReady {
			return lv(strings.ToLower(string(cond.Status)))
		}
	}
	return lv(strings.ToLower(string(apiv1.ConditionUnknown)))
}

func getAvailableIp(endpoints apiv1.Endpoints, port string) string {
	for k := range endpoints.Subsets.Addresses {
		if endpoints.Subsets.Addresses[k].IP != "" {
			//if isReachable(endpoints.Subsets.Addresses[k].IP, port) {
			return endpoints.Subsets.Addresses[k].IP
			//}
		}
	}
	return ""
}

func isReachable(hostname string, port string) bool {
	hostName := hostname
	portNum := port
	seconds := 5
	timeOut := time.Duration(seconds) * time.Second

	_, err := net.DialTimeout("tcp", hostName+":"+portNum, timeOut)

	if err != nil {
		return false
	}
	return true
}

func IsEmpty(endpoints apiv1.Endpoints) bool {
	return reflect.DeepEqual(endpoints, apiv1.Endpoints{})
}
