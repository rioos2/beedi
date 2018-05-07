/* Copyright (c) 2018 Rio Advancement Inc */

// +build !nocpu

package nodemetrics

import (
	"fmt"
	"github.com/golang/glog"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/procfs"
	"sort"
	"strconv"
	"time"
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
			prometheus.BuildFQName(namespace, "", procInfoSubsystem+"_cpu"),
			"Currently availabe process stats",
			[]string{"pid", "command", "status", "rss", "virtual_size", "start_time"}, nil,
		),
		mem: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, "", procInfoSubsystem+"_mem"),
			"Currently availabe process stats",
			[]string{"pid", "command", "status", "rss", "virtual_size", "start_time"}, nil,
		),
	}, nil
}

type CpuSorter []procfs.ProcStat

func (p CpuSorter) Len() int           { return len(p) }
func (p CpuSorter) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p CpuSorter) Less(i, j int) bool { return p[i].CPUTime() > p[j].CPUTime() }

type MemSorter []procfs.ProcStat

func (p MemSorter) Len() int           { return len(p) }
func (p MemSorter) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p MemSorter) Less(i, j int) bool { return p[i].ResidentMemory() > p[j].ResidentMemory() }

// Update calls (*procinfoCollector).getStatInfo to get the platform specific
// memory metrics.
func (c *procinfoCollector) Update(ch chan<- prometheus.Metric) error {
	procInfos, err := c.getProcs()
	if err != nil {
		return fmt.Errorf("couldn't get meminfo: %s", err)
	}
	stat, err := procfs.NewStat()
	if err != nil {
		return fmt.Errorf("couldn't get cpu stat: %s", err)
	}
	tcpu := stat.CPUTotal
	totcpu := tcpu.User + tcpu.Nice + tcpu.System + tcpu.Idle + tcpu.Iowait + tcpu.IRQ + tcpu.SoftIRQ + tcpu.Steal + tcpu.Guest + tcpu.GuestNice
	freeCPU := float64((float64(tcpu.Idle+tcpu.Iowait) / totcpu) * 100)
	cpuCount := float64(len(stat.CPU))
	totcpu = totcpu / cpuCount
	memInfo, err := new(meminfoCollector).getMemInfo()
	if err != nil {
		return fmt.Errorf("couldn't get meminfo: %s", err)
	}
	totalMem := memInfo["MemTotal"]
	freeMem := float64((float64(memInfo["MemFree"]+memInfo["Cached"]) / totalMem) * 100)

	var cpuProcs, memProcs []procfs.ProcStat
	cpuProcs, memProcs = procInfos, procInfos
	sort.Sort(CpuSorter(cpuProcs))
	sort.Sort(MemSorter(memProcs))
	var otherCPUPer, otherMemPer float64
	var otherMemRss, otherCpuRss, otherMemVS, otherCpuVS int
	// bytefmt.BinarySINumber(unit64(cpuProcs[i].RSS), bytefmt.MiB)
	for i := range procInfos {
		if i < defaultProcessCount {
			cpuPercent := float64((float64(cpuProcs[i].CPUTime()) / totcpu) * 100)
			ch <- prometheus.MustNewConstMetric(c.cpu, prometheus.CounterValue, cpuPercent,
				strconv.Itoa(cpuProcs[i].PID), cpuProcs[i].Comm, cpuProcs[i].State, strconv.Itoa(cpuProcs[i].RSS), strconv.Itoa(cpuProcs[i].VSize), time.Duration(time.Second*time.Duration(cpuProcs[i].Starttime)).String())
			memPercent := float64((float64(memProcs[i].ResidentMemory()) / totalMem) * 100)
			ch <- prometheus.MustNewConstMetric(c.mem, prometheus.CounterValue, memPercent,
				strconv.Itoa(memProcs[i].PID), memProcs[i].Comm, memProcs[i].State, strconv.Itoa(memProcs[i].RSS), strconv.Itoa(memProcs[i].VSize), time.Duration(time.Second*time.Duration(memProcs[i].Starttime)).String())
		} else {
			otherCPUPer += float64((float64(cpuProcs[i].CPUTime()) / totcpu) * 100)
			otherMemPer += float64((float64(memProcs[i].ResidentMemory()) / totalMem) * 100)
			otherMemRss += memProcs[i].RSS
			otherMemVS += memProcs[i].VSize

			otherCpuRss += cpuProcs[i].RSS
			otherCpuVS += cpuProcs[i].VSize
		}
	}

	ch <- prometheus.MustNewConstMetric(c.cpu, prometheus.CounterValue, otherCPUPer,
		"otherPID", "others", "S", strconv.Itoa(otherCpuRss), strconv.Itoa(otherCpuVS), "0s")

	ch <- prometheus.MustNewConstMetric(c.mem, prometheus.CounterValue, otherMemPer,
		"otherPID", "others", "S", strconv.Itoa(otherMemRss), strconv.Itoa(otherMemVS), "0s")

	ch <- prometheus.MustNewConstMetric(c.mem, prometheus.CounterValue, freeMem,
		"noPID", "free", "Idle", "0 GiB", "0 GiB", "0s")
	ch <- prometheus.MustNewConstMetric(c.cpu, prometheus.CounterValue, freeCPU,
		"noPID", "free", "Idle", "0 GiB", "0 GiB", "0s")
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
