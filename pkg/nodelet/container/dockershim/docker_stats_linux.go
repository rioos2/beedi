/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package dockershim

import (
	// "time"

	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
)

// ContainerStats returns stats for a container stats request based on container id.
func (ds *dockerService) ContainerStats(containerID string) (*runtimeapi.ContainerStatsResponse, error) {
	// containerStats, err := ds.getContainerStats(containerID)
	// if err != nil {
	// 	return nil, err
	// }
	// return containerStats, nil
	return nil, nil
}

// ListContainerStats returns stats for a list container stats request based on a filter.
func (ds *dockerService) ListContainerStats(req *runtimeapi.ListContainerStatsRequest) (*runtimeapi.ListContainerStatsResponse, error) {
	// 	if req.Filter == nil {
	// 		req.Filter = &runtimeapi.ContainerFilter{}
	// 	}
	//
	// 	// if containerStatsFilter != nil {
	// 	// 	req.Filter.Id = containerStatsFilter.Id
	// 	// 	req.Filter.PodSandboxId = containerStatsFilter.PodSandboxId
	// 	// 	req.Filter.LabelSelector = containerStatsFilter.LabelSelector
	// 	// }
	//
	// 	list, err := ds.ListContainers(req)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	//
	// 	var stats []*runtimeapi.ContainerStats
	// 	for _, cont := range list.Containers {
	// 		containerStats, err := ds.getContainerStats(cont.Id)
	// 		if err != nil {
	// 			return nil, err
	// 		}
	//
	// 		stats = append(stats, containerStats.Stats)
	// 	}
	// result := &runtimeapi.ListContainerStatsResponse{
	//   Stats: stats,
	// }
	return nil, nil
}

func (ds *dockerService) getContainerStats(containerID string) (*runtimeapi.ContainerStatsResponse, error) {
	// statsJSON, err := ds.client.GetContainerStats(containerID)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// // containerJSON, err := ds.client.InspectContainerWithSize(containerID)
	// // if err != nil {
	// // 	return nil, err
	// // }
	//
	// status, err := ds.ContainerStatus(containerID)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// dockerStats := statsJSON.Stats
	// timestamp := time.Now().UnixNano()
	// containerStats := &runtimeapi.ContainerStats{
	// 	Attributes: &runtimeapi.ContainerAttributes{
	// 		Id:          containerID,
	// 		Metadata:    status.Metadata,
	// 		Labels:      status.Labels,
	// 		Annotations: status.Annotations,
	// 	},
	// 	Cpu: &runtimeapi.CpuUsage{
	// 		Timestamp: timestamp,
	// 		// have to multiply cpu usage by 100 since docker stats units is in 100's of nano seconds for Windows
	// 		// see https://github.com/moby/moby/blob/v1.13.1/api/types/stats.go#L22
	// 		UsageCoreNanoSeconds: &runtimeapi.UInt64Value{Value: dockerStats.CPUStats.CPUUsage.TotalUsage * 100},
	// 	},
	// 	Memory: &runtimeapi.MemoryUsage{
	// 		Timestamp:       timestamp,
	// 		WorkingSetBytes: &runtimeapi.UInt64Value{Value: dockerStats.MemoryStats.PrivateWorkingSet},
	// 	},
	// 	WritableLayer: &runtimeapi.FilesystemUsage{
	// 		Timestamp: timestamp,
	// 		// UsedBytes: &runtimeapi.UInt64Value{Value: uint64(*containerJSON.SizeRw)},
	// 	},
	// }
	// response := &runtimeapi.ContainerStatsResponse{
	// 	Stats: containerStats,
	// }
	return nil, nil
}
