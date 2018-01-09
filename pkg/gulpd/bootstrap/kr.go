package bootstrap

import (
  "fmt"
  "flag"
  "time"
  "gitlab.com/rioos/beedi/pkg/gulpd/kr"
  "github.com/urfave/cli"
  kryptco "github.com/kryptco/kr"
  "gitlab.com/rioos/beedi/pkg/alerts"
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
    krUpdates := make(chan kr.Encodings, 1)
    go func() {
      authorizedKey, err = kr.PairCommand(cli.NewContext(cli.NewApp(),flag.CommandLine, nil), krUpdates)
    }()

    boot.pair(krUpdates)

   if err != nil {
     ackMessage = fmt.Sprintf("Failed to pair server : %v",err)
   } else {
     ackMessage = "Paired successfully with identity\r\n" + authorizedKey + "\n"
   }
   if err = event.EventNotify(ackMessage); err == nil {
     fmt.Printf("\nMessage successfully sent to channel\n")
   }

  return err
}

func (boot *Bootstrap) pair(krUpdates chan kr.Encodings) {
  event := alerts.NewAlertEvent(boot.assemblyId, "Assembly")
  for {
    select {
    case qr := <-krUpdates:
        fmt.Printf("received message from kr ")
        if len(qr.PNG) > 0 {
          event.Data =  qr.PNG
          event.FileName = "qr-code"
          event.FileExtn = "png"
          event.FileDescription = "Scan this QR Code with the Kryptonite mobile app to connect it with this workstation. Maximize the window and/or lower your font size if the QR code does not fit."
          event.FileTitle = "Rio/OS security QR-Code"
          err := event.TriggerFile()
          fmt.Printf("error  send qr-code %s",err)
        }
    case _, ok := <-krUpdates:
      fmt.Printf("close message from kr ")
      if !ok {
        return
      }
    case <-time.After(1*time.Minute):
      return
    }
  }
}
