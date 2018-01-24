package bootstrap

import (
	"flag"
	"fmt"
	"github.com/golang/glog"
	kryptco "github.com/kryptco/kr"
	"github.com/urfave/cli"
	"gitlab.com/rioos/beedi/pkg/alerts"
	"gitlab.com/rioos/beedi/pkg/gulpd/kr"
	"time"
)

func (boot *Bootstrap) kryptonitePair() error {
	app := cli.NewApp()
	app.Name = "kr"
	app.Usage = "communicate with Kryptonite and krd - the Kryptonite daemon"
	app.Version = kryptco.CURRENT_VERSION.String()
	app.Flags = []cli.Flag{}
	var err error
	var authorizedKey, ackMessage string
	event := alerts.NewAlertEvent(boot.assemblyId, "Assembly")
	krcontext := cli.NewContext(cli.NewApp(), flag.CommandLine, nil)
	err = kr.RestartCommandOptions(krcontext, true)
	krUpdates := make(chan kr.Encodings, 1)
	go func() {
		authorizedKey, err = kr.PairCommand(krcontext, krUpdates)
	}()

	boot.pair(krUpdates)

	if err != nil {
		ackMessage = fmt.Sprintf("Failed to pair server : %v", err)
		glog.V(4).Infof(ackMessage)
	} else {
		ackMessage = "Paired successfully with identity\r\n" + authorizedKey + "\n"
	}

	if eventErr := event.EventNotify(ackMessage); eventErr == nil {
		fmt.Printf("\nEvent notify OK\n")
	}

	return err
}

func (boot *Bootstrap) pair(krUpdates chan kr.Encodings) {
	event := alerts.NewAlertEvent(boot.assemblyId, "Assembly")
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
				event.FileName = boot.assemblyId
				event.FileExtn = "png"
				event.FileDescription = "Scan this QR Code with the *Rio kryptonite mobile app*  to connect it with this workstation. Refer users guide for more information https://bit.ly/rioosuserdoc"
				event.FileTitle = "Rio/OS Kryptonite Mobile App - QR Code"
				err := event.TriggerFile()
				glog.V(4).Infof("error  send qr-code %s", err)
			}
		case <-time.After(1 * time.Minute):
			return
		}
	}
}
