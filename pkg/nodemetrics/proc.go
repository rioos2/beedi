/* Copyright (c) 2018 Rio Advancement Inc */

// +build !nocpu

package nodemetrics

import (
	"fmt"
	"github.com/golang/glog"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/procfs"
	"sort"
)

// import (
// 	// "github.com/prometheus/common/log"
// )

const (
	procInfoSubsystem   = "process"
	defaultProcessCount = 20
)

type procinfoCollector struct {
	cpu *prometheus.Desc
	mem *prometheus.Desc
}

func init() {
	registerCollector("procfs", defaultEnabled, NewProcinfoCollector)
}

// NewProcinfoCollector returns a new Collector exposing currently availabe process stats.
func NewProcinfoCollector() (Collector, error) {
	return &procinfoCollector{
		cpu: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "cpu", procInfoSubsystem),
			"Currently availabe process stats",
			[]string{"cpu", "command", "user", "start_time", "mem", "rss", "virtual_size", "status", "running_time"}, nil,
		),
		mem: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "mem", procInfoSubsystem),
			"Currently availabe process stats",
			[]string{"cpu", "command", "user", "start_time", "mem", "rss", "virtual_size", "status", "running_time"}, nil,
		),
	}, nil
}

// Update calls (*procinfoCollector).getStatInfo to get the platform specific
// memory metrics.
func (c *procinfoCollector) Update(ch chan<- prometheus.Metric) error {
	procInfos, err := c.getProcs()
	if err != nil {
		return fmt.Errorf("couldn't get meminfo: %s", err)
	}
	var cpuProcs, memProcs []procfs.ProcStat
	cpuProcs, memProcs = procInfos, procInfos
	sort.Sort(procfs.CpuSorter(cpuProcs))
	sort.Sort(procfs.MemSorter(memProcs))

	for i := range procInfos {
		if i <= defaultProcessCount {
			// ch <- prometheus.MustNewConstMetric(c.cpu, prometheus.CounterValue, float64(cpuProcs[i].PID),
			//   cpuProcs[i].CPUTime(), cpuProcs[i].ResidentMemory(), cpuProcs[i].Comm, cpuProcs[i].State, cpuProcs[i].RSS,  cpuProcs[i].VirtualMemory(), cpuProcs[i].Starttime, "", ""  )
			// ch <- prometheus.MustNewConstMetric(c.mem, prometheus.CounterValue, float64(memProcs[i].PID),
			//   memProcs[i].CPUTime(), memProcs[i].ResidentMemory(), memProcs[i].Comm, memProcs[i].State, memProcs[i].RSS, memProcs[i].VirtualMemory(), memProcs[i].Starttime,"", ""  )
		} else {
			break
		}
	}
	return nil

}

func (c *procinfoCollector) getProcs() ([]procfs.ProcStat, error) {
	var aprocs []procfs.ProcStat
	procs, err := procfs.AllProcs()
	if err != nil {
		glog.Warningf("All proc get error: %v", err)
		return aprocs, err
	}

	for _, proc := range procs {
		p, err := proc.NewStat()
		if err != nil {
			glog.Warningf(" proc get error: %v", err)
			continue
		}
		aprocs = append(aprocs, p)
	}
	return aprocs, nil
}
