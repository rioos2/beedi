/* Copyright (c) 2017 RioCorp Inc. */

package v1

import (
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

func (n *Node) HostName() string {
  for _, addr := range n.Status.Addresses {
    if addr.Type == NodeHostName {
      return addr.Address
    }
  }
  return ""
}


func (node *Node) SetBridges(brs []Bridge) {
  for _, br := range brs {
    node.removeOldBride(br.BridgeName)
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
   if n.BridgeName != brname {
     copyBr = append(copyBr, n)
   }
  }
  node.Status.NodeInfo.Bridges = copyBr
}


func (node *Node) RemoveOldCondition(oldCond NodeConditionType) {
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
