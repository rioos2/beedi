/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	// "encoding/json"
	// "fmt"
	"io/ioutil"
	"os"
	"path/filepath"

	"github.com/golang/glog"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

const (
	flexvolumeSubdir   = "volumes/virtlet~flexvolume_driver"
	flexvolumeDataFile = "virtlet-flexvolume.json"
)

type FlexvolumeSource func(volumeName, configPath string, config *rioruntime.MachineConfig, owner VolumeOwner) (VMVolume, error)

var flexvolumeTypeMap = map[string]FlexvolumeSource{}

func AddFlexvolumeSource(fvType string, source FlexvolumeSource) {
	flexvolumeTypeMap[fvType] = source
}

func ScanFlexvolumes(config *rioruntime.MachineConfig, owner VolumeOwner) ([]VMVolume, error) {
	dir := filepath.Join(owner.NodeletRootDir(), config.Id, flexvolumeSubdir)
	dataFilePath := filepath.Join(dir, "<volDirItem.Name()>", flexvolumeDataFile)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		glog.V(2).Infof("No flexvolumes to process for %q with uuid %q", config.Name, config.DomainUUID)
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	glog.V(2).Info("Processing flexvolumes for flexvolume_driver %v", dataFilePath)
	volDirItems, err := ioutil.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	glog.V(2).Infof("Found flexvolumes definitions at %s:\n%#v", dir, volDirItems)
	var vols []VMVolume
	// for _, fi := range volDirItems {
	// 	if !fi.IsDir() {
	// 		continue
	// 	}
	// 	dataFilePath := filepath.Join(dir, fi.Name(), flexvolumeDataFile)
	// 	content, err := ioutil.ReadFile(dataFilePath)
	// 	if err != nil {
	// 		return nil, fmt.Errorf("error reading flexvolume config %q: %v", dataFilePath, err)
	// 	}
	// 	var msi map[string]interface{}
	// 	if err = json.Unmarshal(content, &msi); err != nil {
	// 		return nil, fmt.Errorf("error reading flexvolume config %q: %v", dataFilePath, err)
	// 	}
	// 	fvType, _ := msi["type"].(string)
	// 	if fvType == "" {
	// 		return nil, fmt.Errorf("flexvolume config %q: need to specify 'type' (a string)", dataFilePath)
	// 	}
	// 	fvType := "local_filesystem"
	// 	fvSource, found := flexvolumeTypeMap[fvType]
	// 	if !found {
	// 		return nil, fmt.Errorf("bad flexvolume config %q: bad type %q", dataFilePath, fvType)
	// 	}
	// 	vol, err := fvSource(fi.Name(), dataFilePath, config, owner)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	glog.V(3).Infof("Found flexvolume: %s", fvType)
	// 	vols = append(vols, vol)
	// }
	// fvType := "local_filesystem"
	// fvSource, found := flexvolumeTypeMap[fvType]
	// if !found {
	// 	return nil, fmt.Errorf("bad flexvolume config %q: bad type %q", dataFilePath, fvType)
	// }
	// vol, err := fvSource("fs", dataFilePath, config, owner)
	// if err != nil {
	// 	return nil, err
	// }
	// glog.V(3).Infof("Found flexvolume: %s", fvType)
	// vols = append(vols, vol)

	return vols, nil
}
