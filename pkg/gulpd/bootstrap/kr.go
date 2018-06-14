// +build !windows

package bootstrap

import (
	"flag"
	"fmt"
	"github.com/golang/glog"
	kryptco "github.com/kryptco/kr"
	"github.com/urfave/cli"
	"gitlab.com/rioos/beedi/pkg/alerts"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	"gitlab.com/rioos/beedi/pkg/gulpd/kr"
	"time"
)

func (boot *Bootstrap) kryptonitePair(email string) error {
	app := cli.NewApp()
	app.Name = "kr"
	app.Usage = "communicate with Kryptonite and krd - the Kryptonite daemon"
	app.Version = kryptco.CURRENT_VERSION.String()
	app.Flags = []cli.Flag{}
	var err error
	var authorizedKey, ackMessage string
	krcontext := cli.NewContext(cli.NewApp(), flag.CommandLine, nil)
	err = kr.RestartCommandOptions(krcontext, true)
	krUpdates := make(chan kr.Encodings, 1)
	go func() {
		authorizedKey, err = kr.PairCommand(krcontext, krUpdates)
	}()

	boot.pair(krUpdates, email)

	if err != nil {
		ackMessage = fmt.Sprintf("Failed to pair server : %v", err)
		glog.V(4).Infof(ackMessage)
	} else if authorizedKey != "" {
		ackMessage = "Paired successfully with identity\r\n" + authorizedKey + "\n"
	} else {
		ackMessage = "Pairing wait time exceeds"
	}
	fmt.Printf("\nEvent notify %s\n", ackMessage)

	return err
}

func (boot *Bootstrap) pair(krUpdates chan kr.Encodings, email string) {
	event := alerts.NewAlertEvent(boot.assemblyId, "Assembly")
	event.Email = email
	planName := boot.assembly.Metadata[v1.RioOSPlanName]
	for {
		select {
		case qr, ok := <-krUpdates:
			fmt.Printf("received message from kr ")
			if !ok {
				glog.V(4).Infof("channel closed by kr")
				return
			}
			if len(qr.PNG) > 0 {
				glog.V(4).Infof("received message from kr-code png")
				event.Data = qr.PNG
				if boot.assembly != nil {
					event.FileName = boot.assembly.Name + "_" + boot.assembly.Id
				} else {
					event.FileName = boot.assemblyId
				}
				event.FileExtn = "png"
				event.Metadata = map[string]string{constants.INSTANCE_TYPE: boot.assembly.ProvisionerType(planName),
					constants.IMAGE_NAME: boot.assembly.GetImageName(planName),
					constants.VERTNAME:   boot.assembly.Name}
				event.FileDescription = "Scan this QR Code with the *Rio/OS Kryptonite Mobile App*  to connect it with this workstation. Refer users guide for more information https://bit.ly/rioos_sh_userguide"
				event.FileTitle = "Rio/OS Kryptonite Mobile App - QR Code"
				err := event.TriggerFile()
				glog.V(4).Infof("error  send qr-code %s", err)
			}
		case <-time.After(2 * time.Minute):
			return
		}
	}
}
