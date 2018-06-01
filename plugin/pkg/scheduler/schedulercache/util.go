// Copyright (c) 2018 Rio Advancement Inc.

package schedulercache

import "gitlab.com/rioos/beedi/pkg/apis/core/v1"

// CreateNodeNameToInfoMap obtains a list of assemblys and pivots that list into a map where the keys are node names
// and the values are the aggregated information for that node.
func CreateNodeNameToInfoMap(assemblys []*v1.Assembly, nodes []*v1.Node) map[string]*NodeInfo {
	nodeNameToInfo := make(map[string]*NodeInfo)
	for _, assembly := range assemblys {
		nodeName := assembly.GetNodeID()
		if _, ok := nodeNameToInfo[nodeName]; !ok {
			nodeNameToInfo[nodeName] = NewNodeInfo()
		}
		nodeNameToInfo[nodeName].addAssembly(assembly)
	}
	for _, node := range nodes {
		if _, ok := nodeNameToInfo[node.Name]; !ok {
			nodeNameToInfo[node.Name] = NewNodeInfo()
		}
		nodeNameToInfo[node.Name].SetNode(node)
	}
	return nodeNameToInfo
}
