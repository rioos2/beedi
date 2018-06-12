// +build linux

package builder

import (
	"fmt"
	"os"

	"github.com/opencontainers/runc/libcontainer/cgroups"
	s2iapi "gitlab.com/rioos/beedi/rio.io/source-to-image/pkg/api"
)

// getContainerNetworkConfig determines whether the builder is running as a container
// by examining /proc/self/cgroup. This context is then passed to source-to-image.
// It returns a suitable argument for NetworkMode.  If the container platform is
// CRI-O, it also returns a path for /etc/resolv.conf, suitable for bindmounting.
func getContainerNetworkConfig() (string, string, error) {
	fmt.Println("+++++++++++++++++++getContainerNetworkConfig+++++++++++++++++++++++++++++++++++")
	file, err := os.Open("/proc/self/cgroup")
	fmt.Printf("--file-=> %v\n", file)
	if err != nil {
		fmt.Printf("--err-=> %v\n", err)
		return "", "", err
	}
	defer file.Close()

	if id, containerType := readNetClsCGroup(file); id != "" {
		fmt.Printf("--id-=> %v\n", id)
		fmt.Printf("--containerType-=> %v\n", containerType)
		glog.V(5).Infof("container type=%s", containerType)
		if containerType != "crio" {
			fmt.Printf("--containerType2-=> %v\n", s2iapi.DockerNetworkModeContainerPrefix+id)
			return s2iapi.DockerNetworkModeContainerPrefix + id, "", nil
		}
	}
	return "", "", nil
}

// GetCGroupLimits returns a struct populated with cgroup limit values gathered
// from the local /sys/fs/cgroup filesystem.  Overflow values are set to
// math.MaxInt64.
func GetCGroupLimits() (*s2iapi.CGroupLimits, error) {
	byteLimit, err := readInt64("/sys/fs/cgroup/memory/memory.limit_in_bytes")
	if err != nil {
		// for systems without cgroups builds should succeed
		if _, err := os.Stat("/sys/fs/cgroup"); os.IsNotExist(err) {
			return &s2iapi.CGroupLimits{}, nil
		}
		return nil, fmt.Errorf("cannot determine cgroup limits: %v", err)
	}
	// math.MaxInt64 seems to give cgroups trouble, this value is
	// still 92 terabytes, so it ought to be sufficiently large for
	// our purposes.
	if byteLimit > 92233720368547 {
		byteLimit = 92233720368547
	}

	parent, err := getCgroupParent()
	if err != nil {
		return nil, fmt.Errorf("read cgroup parent: %v", err)
	}

	return &s2iapi.CGroupLimits{
		// Though we are capped on memory and cpu at the cgroup parent level,
		// some build containers care what their memory limit is so they can
		// adapt, thus we need to set the memory limit at the container level
		// too, so that information is available to them.
		MemoryLimitBytes: byteLimit,
		// Set memoryswap==memorylimit, this ensures no swapping occurs.
		// see: https://docs.docker.com/engine/reference/run/#runtime-constraints-on-cpu-and-memory
		MemorySwap: byteLimit,
		Parent:     parent,
	}, nil
}

// getCgroupParent determines the parent cgroup for a container from
// within that container.
func getCgroupParent() (string, error) {
	cgMap, err := cgroups.ParseCgroupFile("/proc/self/cgroup")
	if err != nil {
		return "", err
	}
	glog.V(6).Infof("found cgroup values map: %v", cgMap)
	return extractParentFromCgroupMap(cgMap)
}
