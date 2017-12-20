

package disk

import (
  "os"
)


func DiskInfo() ([]v1.Disk, error) {
  sout, err := disk.DiskInfo()
  if err != nil {
    return nil, err
  }
  disks = setUsedSize(parselsblk(strings.Split(sout, "\n"))) []v1.Disk
  return disks, nil
}

func setUsedSize(disks []v1.Disk) []v1.Disk {
   for _, disk := range disks {
     str, _ := df(disk.Disk)

   }
}

func df(disk string) (string, error) {
  exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		sout, err := exe.Command("df -h "+disk+).CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary lsblk is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	case "darwin":
		sout, err := exe.Command("df -h "+disk).CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary lsblk is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	}
	return "", fmt.Errorf("unsupported distro system")

}

func diskInfo() (string, error) {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		sout, err := exe.Command("lsblk").CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary lsblk is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	case "darwin":
		sout, err := exe.Command("lsblk").CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary lsblk is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	}
	return "", fmt.Errorf("unsupported distro system")
}

func parselsblk(lines []string) []sv1.Disk {
	blk := []sv1.Disk{}
	reg, err := regexp.Compile("[^A-Za-z0-9]+")
	if err != nil {
		fmt.Println(err)
	}
	reg2, err := regexp.Compile("[^-A-Za-z0-9]+")
	if err != nil {
		fmt.Println(err)
	}
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) > 5 && chunks[0] != "NAME" {
			d := sv1.Disk{}
			switch len(chunks) {
			case 6:
				a := strings.TrimSpace(reg.ReplaceAllString(chunks[0], ""))
				d.Disk = a
				d.Size = chunks[3]
				d.Type = chunks[5]
				d.Point = ""
			case 7:
				if chunks[6] == "lvm" {
					a := strings.TrimSpace(reg2.ReplaceAllString(chunks[0], ""))
					d.Disk = a
					d.Size = chunks[4]
					d.Type = chunks[6]
					d.Point = ""
				} else {
					a := strings.TrimSpace(reg.ReplaceAllString(chunks[0], ""))
					d.Disk = a
					d.Size = chunks[3]
					d.Type = chunks[5]
					d.Point = chunks[6]
				}

			}
			d.Size = binSize(d.Size)
			blk = append(blk, d)
		}
	}
	return blk
}

func binSize(size string) string {
	bytes, err := bytefmt.ParseBytes(size)
	if err != nil {
		return size
	}
	return bytefmt.BinarySI(bytes, bytefmt.By)
}
