/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package node

/*
import (
	"fmt"
	"sync"

	"github.com/golang/glog"

	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"

	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	// "gitlab.com/rioos/beedi/pkg/cloudprovider/providers/gce"
	nodeutil "gitlab.com/rioos/beedi/pkg/util/node"
)

// cloudCIDRAllocator allocates node CIDRs according to IP address aliases
// assigned by the cloud provider. In this case, the allocation and
// deallocation is delegated to the external provider, and the controller
// merely takes the assignment and updates the node spec.
type cloudCIDRAllocator struct {
	lock sync.Mutex

	client clientset.Interface
	// cloud  *gce.GCECloud

	recorder record.EventRecorder
}

var _ CIDRAllocator = (*cloudCIDRAllocator)(nil)

func NewCloudCIDRAllocator(
	client clientset.Interface,
	cloud cloudprovider.Interface) (ca CIDRAllocator, err error) {

	// gceCloud, ok := cloud.(*gce.GCECloud)
	// if !ok {
	// 	err = fmt.Errorf("cloudCIDRAllocator does not support %v provider", cloud.ProviderName())
	// 	return
	// }

	ca = &cloudCIDRAllocator{
		client: client,
		// cloud:  gceCloud,
		recorder: record.NewBroadcaster().NewRecorder(
			api.Scheme,
			clientv1.EventSource{Component: "cidrAllocator"}),
	}

	glog.V(0).Infof("Using cloud CIDR allocator (provider: %v)", cloud.ProviderName())

	return
}

func (ca *cloudCIDRAllocator) AllocateOrOccupyCIDR(node *v1.Node) error {
	glog.V(2).Infof("Updating AssemblyCIDR for node %v", node.Name)

	cidrs, err := ca.cloud.AliasRanges(types.NodeName(node.Name))

	if err != nil {
		recordNodeStatusChange(ca.recorder, node, "CIDRNotAvailable")
		return fmt.Errorf("failed to allocate cidr: %v", err)
	}

	if len(cidrs) == 0 {
		recordNodeStatusChange(ca.recorder, node, "CIDRNotAvailable")
		glog.V(2).Infof("Node %v has no CIDRs", node.Name)
		return fmt.Errorf("failed to allocate cidr (none exist)")
	}

	node, err = ca.client.Core().Nodes().Get(node.Name, metav1.GetOptions{})
	if err != nil {
		glog.Errorf("Could not get Node object from Kubernetes: %v", err)
		return err
	}

	assemblyCIDR := cidrs[0]

	if node.Spec.AssemblyCIDR != "" {
		if node.Spec.AssemblyCIDR == assemblyCIDR {
			glog.V(3).Infof("Node %v has AssemblyCIDR %v", node.Name, assemblyCIDR)
			return nil
		}
		glog.Errorf("AssemblyCIDR cannot be reassigned, node %v spec has %v, but cloud provider has assigned %v",
			node.Name, node.Spec.AssemblyCIDR, assemblyCIDR)
		// We fall through and set the CIDR despite this error. This
		// implements the same logic as implemented in the
		// rangeAllocator.
		//
		// See https://github.com/kubernetes/kubernetes/pull/42147#discussion_r103357248
	}

	node.Spec.AssemblyCIDR = cidrs[0]
	if _, err := ca.client.Core().Nodes().Update(node); err == nil {
		glog.V(2).Infof("Node %v AssemblyCIDR set to %v", node.Name, assemblyCIDR)
	} else {
		glog.Errorf("Could not update node %v AssemblyCIDR to %v: %v",
			node.Name, assemblyCIDR, err)
		return err
	}

	err = nodeutil.SetNodeCondition(ca.client, types.NodeName(node.Name), v1.NodeCondition{
		Type:               v1.NodeNetworkUnavailable,
		Status:             v1.ConditionFalse,
		Reason:             "RouteCreated",
		Message:            "NodeController create implicit route",
		LastTransitionTime: metav1.Now(),
	})
	if err != nil {
		glog.Errorf("Error setting route status for node %v: %v",
			node.Name, err)
	}

	return err
}

func (ca *cloudCIDRAllocator) ReleaseCIDR(node *v1.Node) error {
	glog.V(2).Infof("Node %v AssemblyCIDR (%v) will be released by external cloud provider (not managed by controller)",
		node.Name, node.Spec.AssemblyCIDR)
	return nil
}
*/
