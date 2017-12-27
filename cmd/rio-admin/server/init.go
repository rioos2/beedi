/*
Copyright 2017 The RioOS.Digital Authors.
*/

package server

import (
  // "io"
  "io/ioutil"
  "path/filepath"
  "fmt"
  // "gitlab.com/rioos/beedi/pkg/apis/core/v1"
  // metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
  rioadmconstants "gitlab.com/rioos/beedi/cmd/rio-admin/apis"
  rioadmapi "gitlab.com/rioos/beedi/cmd/rio-admin/apis"
  "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
  "gitlab.com/rioos/beedi/pkg/api/legacyscheme"
  	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
    "gitlab.com/rioos/beedi/cmd/rio-admin/discovery"
    certutil "gitlab.com/rioos/beedi/rio.io/client-go/util/cert"
  // clientcmdapi "gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd/api"
  rioconfigutil "gitlab.com/rioos/beedi/cmd/rio-admin/util/rioconfig"
  nodeutil "gitlab.com/rioos/beedi/pkg/util/node"
  // utilsexec "gitlab.com/rioos/beedi/pkg/util/exec"
)



// Join defines struct used by rioadm join command
type Join struct {
	cfg *rioadmapi.NodeConfiguration
}

// NewJoin instantiates Join struct with given arguments
func NewJoin(cfgPath string, args []string, cfg *rioadmapi.NodeConfiguration) (*Join, error) {
  //, ignorePreflightErrors sets.String, criSocket string

	if cfg.NodeName == "" {
		cfg.NodeName = nodeutil.GetHostname("")
	}

	if cfgPath != "" {
		b, err := ioutil.ReadFile(cfgPath)
		if err != nil {
			return nil, fmt.Errorf("unable to read config from %q [%v]", cfgPath, err)
		}
		if err := runtime.DecodeInto(legacyscheme.Codecs.UniversalDecoder(), b, cfg); err != nil {
			return nil, fmt.Errorf("unable to decode config from %q [%v]", cfgPath, err)
		}
	}

  if cfg.CurrentContext == "" {
    	 cfg.CurrentContext = rioadmconstants.SettingsMapDefaultCluster
  }
	// fmt.Println("[preflight] Running pre-flight checks.")

	// // Then continue with the others...
	// if err := preflight.RunJoinNodeChecks(utilsexec.New(), cfg, criSocket, ignorePreflightErrors); err != nil {
	// 	return nil, err
	// }

	// // Try to start the Nodelet service in case it's inactive
	// preflight.TryStartNodelet(ignorePreflightErrors)

	return &Join{cfg: cfg}, nil
}

// Run executes worker node provisioning and tries to join an existing cluster.
func (j *Join) LoadOrGenerateSettingsMap(bootstrapPath, rioconfigPath string) error {
  var rioconfigFile, clusterName string
	cfg, err := discovery.For(j.cfg)
	if err != nil {
		return err
	}

  if rioconfigPath == "" {
    rioconfigFile = filepath.Join(rioadmconstants.RioOSDir, rioadmconstants.NodeletBootstrapRioConfigFileName)
  } else {
    rioconfigFile = rioconfigPath
  }


	// Write the bootstrap Nodelet config file or the TLS-Boostrapped Nodelet config file down to disk
	if err := rioconfigutil.WriteToDisk(rioconfigFile, cfg); err != nil {
		return fmt.Errorf("couldn't save bootstrap-Nodelet.conf to disk: %v", err)
	}

	// Write the ca certificate to disk so Nodelet can use it for authentication
  if cfg.Contexts[cfg.CurrentContext] == nil {
     clusterName = j.cfg.CurrentContext
  } else {
    clusterName = cfg.Contexts[cfg.CurrentContext].Cluster
  }
  cluseInfo := cfg.Clusters[clusterName]
  if cluseInfo != nil && len(cluseInfo.CertificateAuthorityData) > 0 {
    err = certutil.WriteCert(j.cfg.CACertPath, cluseInfo.CertificateAuthorityData)
  	if err != nil {
  		return fmt.Errorf("couldn't save the CA certificate to disk: %v", err)
  	}
  } else {
    return fmt.Errorf("coludn't find the CA certificate form settingsmap ")
  }


	// // NOTE: flag "--dynamic-config-dir" should be specified in /etc/systemd/system/Nodelet.service.d/10-rioadm.conf
	// if features.Enabled(j.cfg.FeatureGates, features.DynamicNodeletConfig) {
	// 	if err := nodeletphase.ConsumeBaseNodeletConfiguration(j.cfg.NodeName); err != nil {
	// 		return fmt.Errorf("error consuming base Nodelet configuration: %v", err)
	// 	}
	// }

	// fmt.Fprintf(out, joinDoneMsgf)
	return nil
}
