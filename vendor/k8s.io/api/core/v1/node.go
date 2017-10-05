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
