/* Copyright (c) 2018 Rio Advancement Inc. */

package v1

import ()

const (
	RioOSDockerStoragePool = "rioos:docker:pool:id"
)

func (n *Node) InternalIP() string {
	for _, addr := range n.Status.Addresses {
		if addr.Type == NodeInternalIP {
			return addr.Address
		}
	}
	return ""
}

func (n *Node) ExternalIP() string {
	for _, addr := range n.Status.Addresses {
		if addr.Type == NodeExternalIP {
			return addr.Address
		}
	}
	return ""
}

func (n *Node) Addresses() []string {
	addrs := make([]string, 0)
	for _, addr := range n.Status.Addresses {
		if addr.Type == NodeInternalIP || addr.Type == NodeExternalIP {
			addrs = append(addrs, addr.Address)
		}
	}
	return addrs
}

func (n *Node) HostName() string {
	for _, addr := range n.Status.Addresses {
		if addr.Type == NodeHostName {
			return addr.Address
		}
	}
	return ""
}

func (node *Node) GetBrides() []Bridge {
	return node.Status.NodeInfo.Bridges
}

func (node *Node) MachineID() string {
	return node.Status.NodeInfo.MachineID
}

func (node *Node) SetBridges(brs []Bridge) {
	for _, br := range brs {
		node.removeOldBride(br.Name)
		if br.NetworkTypes == nil {
			br.NetworkTypes = make([]string, 0)
		}
		node.Status.NodeInfo.Bridges = append(node.Status.NodeInfo.Bridges, br)
	}
}

func (node *Node) removeOldBride(brname string) {
	copyBr := make([]Bridge, 0)
	nbrs := node.Status.NodeInfo.Bridges
	if nbrs == nil {
		node.Status.NodeInfo.Bridges = copyBr
		return
	}
	for _, n := range nbrs {
		if n.Name != brname {
			copyBr = append(copyBr, n)
		}
	}
	node.Status.NodeInfo.Bridges = copyBr
}

func (node *Node) RemoveCondition(oldCond NodeConditionType) {
	copyCond := make([]NodeCondition, 0)
	conds := node.Status.Conditions
	if conds == nil {
		node.Status.Conditions = copyCond
		return
	}
	for _, n := range conds {
		if n.Type != oldCond {
			copyCond = append(copyCond, n)
		}
	}
	node.Status.Conditions = copyCond
}

func (node *Node) IsConditionTrue(cond NodeConditionType) (result bool) {
	conds := node.Status.Conditions
	if conds == nil {
		node.Status.Conditions = make([]NodeCondition, 0)
		return
	}
	for _, n := range conds {
		if n.Type == cond {
			result = true
			return
		}
	}
	return
}

func (node *Node) DockerPool() string {
	return node.Labels[RioOSDockerStoragePool]
}
