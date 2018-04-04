/* Copyright (c) 2018 Rio Advancement Inc. */

package communicator

/*
import (
  "io"
   "os"
   "bytes"
   "fmt"
    "gitlab.com/rioos/beedi/rio.io/megdc/handler"
    "gitlab.com/rioos/beedi/rio.io/libgo/cmd"
    wr "gitlab.com/rioos/beedi/rio.io/onboardcloud/server/writer"
    "testing"
    "errors"
  	"gopkg.in/check.v1"
)

func Test(t *testing.T) {
	check.TestingT(t)
}

var _ = check.Suite(&HostSuite{})

type HostSuite struct {
}


type Temp struct {
	All              bool        `json:"all"`
	LvmInstall       bool        `json:"lvminstall"`
	FormatPartitions bool        `json:"formatfartiontions"`
	DeletePartitions bool        `json:"deletepartitions"`
  HostInfo         bool        `json:"hostinfo"`
  NilavuInstall    bool  `json:"nilavuinstall"`
  GatewayInstall   bool  `json:"gatewayinstall"`
  MegamdInstall    bool  `json:"megamdinstall"`
	ParseExistLvm    bool        `json:"parseexistlvm"`
	RemoveLvm        bool        `json:"removelvm"`
	Host             string      `json:"ipaddress"`
	Disks            cmd.MapFlag `json:"osds"`
	Mount            cmd.MapFlag `json:"mount"`
	LvPaths          cmd.MapFlag `json:"lvpaths"`
	VgName           string      `json:"vgname"`
	PvName           string      `json:"pvname"`
	Username         string      `json:"username"`
	Password         string      `json:"password"`
	UserMail         string      `json:"email"`
}

func (s *HostSuite) TestSetConf(c *check.C) {


}

func runner(packages []string, i *handler.WrappedParms,b *Box) string{
  var outBuffer bytes.Buffer

 logWriter := wr.LogWriter{Box: b}
 inputs := map[string]string{"email":b.AccountId,"host_id": "123"}

 writer := io.MultiWriter(&outBuffer,&logWriter, os.Stdout)
  i.IfNoneAddPackages(packages)
  if h, err := handler.NewHandler(i); err != nil {
    return err.Error()
  } else if err := h.Run(writer,inputs); err != nil {
    return err.Error()
  }

  s := outBuffer.String()
  return s
}

func (s *HostSuite) TestRunners(c *check.C) {
//  var d cmd.MapFlag = map[string]string{"0":"sda1"}
  hi := HostInfos{}
  z := Temp{
    HostInfo: true,
    Host: "192.168.0.111:9022",
    Username: "asdf",
    Password: "asdf",
  }
  b := &Box{Name: "megambox", AccountId: "info@megam.io"}
  f := handler.NewWrap(&z)
  ss := runner([]string{"HostInfo","NilavuInstall","MegamdInstall"}, f,b)
   hi.ParserCommand(ss)

   err := errors.New("testing")
	c.Assert(err, check.IsNil)
}
// */
